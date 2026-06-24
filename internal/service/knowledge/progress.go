package knowledge

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lengyue1084/gin-kit/internal/biz/knowledge"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// SSEProgressManager SSE 进度管理器
type SSEProgressManager struct {
	clients    map[int64]chan *knowledge.DocumentProgress
	mu         sync.RWMutex
	log        *logger.Logger
}

var progressManager *SSEProgressManager
var managerOnce sync.Once

// GetProgressManager 获取全局进度管理器
func GetProgressManager(log *logger.Logger) *SSEProgressManager {
	managerOnce.Do(func() {
		progressManager = &SSEProgressManager{
			clients: make(map[int64]chan *knowledge.DocumentProgress),
			log:     log,
		}
	})
	return progressManager
}

// Subscribe 订阅文档进度
func (m *SSEProgressManager) Subscribe(documentID int64) (<-chan *knowledge.DocumentProgress, func()) {
	m.mu.Lock()
	defer m.mu.Unlock()

	ch := make(chan *knowledge.DocumentProgress, 100)
	m.clients[documentID] = ch

	// 返回取消函数
	cancel := func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if ch, ok := m.clients[documentID]; ok {
			close(ch)
			delete(m.clients, documentID)
		}
	}

	return ch, cancel
}

// Publish 发布进度更新
func (m *SSEProgressManager) Publish(documentID int64, progress *knowledge.DocumentProgress) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if ch, ok := m.clients[documentID]; ok {
		select {
		case ch <- progress:
		default:
			// channel 已满，跳过
		}
	}
}

// ProgressService 进度服务
type ProgressService struct {
	manager *SSEProgressManager
	uc      *knowledge.KnowledgeUseCase
	log     *logger.Logger
}

// NewProgressService 创建进度服务
func NewProgressService(uc *knowledge.KnowledgeUseCase, log *logger.Logger) *ProgressService {
	pm := GetProgressManager(log)
	return &ProgressService{
		manager: pm,
		uc:      uc,
		log:     log,
	}
}

// StreamProgress SSE 流式推送文档处理进度
// GET /api/knowledge/document/progress/stream?document_id=xxx
func (s *ProgressService) StreamProgress(c *gin.Context) {
	documentIDStr := c.Query("document_id")
	if documentIDStr == "" {
		c.JSON(400, gin.H{"code": 400, "message": "document_id is required"})
		return
	}

	var documentID int64
	if _, err := fmt.Sscanf(documentIDStr, "%d", &documentID); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "invalid document_id"})
		return
	}

	// 设置 SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("X-Accel-Buffering", "no")

	// 订阅进度
	progressCh, cancel := s.manager.Subscribe(documentID)
	defer cancel()

	// 发送初始心跳
	s.sendSSEMessage(c, "connected", map[string]interface{}{
		"document_id": documentID,
		"message":     "connected to progress stream",
	})

	// 定期心跳 ticker
	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	// 客户端断开检测
	clientGone := c.Request.Context().Done()

	for {
		select {
		case <-clientGone:
			s.log.Infof("client disconnected for document %d", documentID)
			return

		case <-heartbeat.C:
			// 发送心跳保持连接
			s.sendSSEMessage(c, "heartbeat", map[string]interface{}{
				"timestamp": time.Now().Unix(),
			})

		case progress, ok := <-progressCh:
			if !ok {
				// channel 已关闭
				s.sendSSEMessage(c, "closed", map[string]interface{}{
					"message": "progress stream closed",
				})
				return
			}
			s.sendSSEMessage(c, "progress", progress)
		}
	}
}

// ProcessDocumentWithSSE 处理文档并通过 SSE 推送进度
// POST /api/knowledge/document/process
func (s *ProgressService) ProcessDocumentWithSSE(c *gin.Context) {
	var req struct {
		DocumentID int64 `json:"document_id" form:"document_id"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	if req.DocumentID == 0 {
		c.JSON(400, gin.H{"code": 400, "message": "document_id is required"})
		return
	}

	// 获取文档信息
	doc, err := s.uc.GetDocument(c.Request.Context(), req.DocumentID)
	if err != nil {
		c.JSON(404, gin.H{"code": 404, "message": "document not found"})
		return
	}

	// 异步处理
	go func() {
		// 创建文档处理用例并设置进度回调
		docUC := s.uc.GetDocumentUseCase()
		if docUC != nil {
			callback := func(progress *knowledge.DocumentProgress) {
				s.manager.Publish(req.DocumentID, progress)
			}
			docUC.SetProgressCallback(callback)

			if err := docUC.ProcessDocument(c.Request.Context(), req.DocumentID); err != nil {
				s.log.Errorf("process document %d failed: %v", req.DocumentID, err)
				s.manager.Publish(req.DocumentID, &knowledge.DocumentProgress{
					DocumentID: req.DocumentID,
					Status:     "failed",
					Progress:   0,
					Message:    err.Error(),
				})
			} else {
				s.manager.Publish(req.DocumentID, &knowledge.DocumentProgress{
					DocumentID: req.DocumentID,
					Status:     "completed",
					Progress:   100,
					Message:    "processing completed",
				})
			}
		}
	}()

	c.JSON(200, gin.H{
		"code":    0,
		"message": "processing started, subscribe to progress stream",
		"data": gin.H{
			"document_id":   req.DocumentID,
			"document_name": doc.Name,
			"progress_url":  fmt.Sprintf("/api/knowledge/document/progress/stream?document_id=%d", req.DocumentID),
		},
	})
}

// sendSSEMessage 发送 SSE 消息
func (s *ProgressService) sendSSEMessage(c *gin.Context, event string, data interface{}) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return
	}

	// 发送 SSE 格式数据
	io.WriteString(c.Writer, fmt.Sprintf("event: %s\n", event))
	io.WriteString(c.Writer, fmt.Sprintf("data: %s\n\n", jsonData))

	// 刷新缓冲区
	if f, ok := c.Writer.(http.Flusher); ok {
		f.Flush()
	}
}
