package knowledge

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// DocumentUseCase 文档处理用例
type DocumentUseCase struct {
	docRepo       DocumentRepo
	sliceRepo     SliceRepo
	knowledgeRepo KnowledgeRepo
	minio         MinioClient
	parserMgr     ParserManager
	embedder      Embedder
	vectorStore   VectorStore
	log           *logger.Logger

	// 处理进度回调
	progressCallback func(progress *DocumentProgress)
	mu              sync.RWMutex
}

// NewDocumentUseCase 创建文档处理用例
func NewDocumentUseCase(
	docRepo DocumentRepo,
	sliceRepo SliceRepo,
	knowledgeRepo KnowledgeRepo,
	minio MinioClient,
	parserMgr ParserManager,
	embedder Embedder,
	vectorStore VectorStore,
	log *logger.Logger,
) *DocumentUseCase {
	return &DocumentUseCase{
		docRepo:      docRepo,
		sliceRepo:    sliceRepo,
		knowledgeRepo: knowledgeRepo,
		minio:        minio,
		parserMgr:    parserMgr,
		embedder:     embedder,
		vectorStore:  vectorStore,
		log:          log,
	}
}

// SetProgressCallback 设置进度回调
func (uc *DocumentUseCase) SetProgressCallback(callback func(progress *DocumentProgress)) {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	uc.progressCallback = callback
}

// SetProgressCallbackWithDocID 设置特定文档的进度回调
func (uc *DocumentUseCase) SetProgressCallbackWithDocID(documentID int64, callback func(progress *DocumentProgress)) {
	uc.SetProgressCallback(callback)
}

// ClearProgressCallback 清除进度回调
func (uc *DocumentUseCase) ClearProgressCallback() {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	uc.progressCallback = nil
}

// ProcessDocument 处理文档（解析+分块+索引）
func (uc *DocumentUseCase) ProcessDocument(ctx context.Context, documentID int64) error {
	// 获取文档
	doc, err := uc.docRepo.GetByID(ctx, documentID)
	if err != nil {
		return fmt.Errorf("document not found: %w", err)
	}

	// 更新状态：解析中
	uc.updateProgress(ctx, documentID, model.DocumentStatusParsing, 5, "开始解析文档")

	// 1. 下载文件内容
	var content []byte
	if doc.RawContent != "" {
		content = []byte(doc.RawContent)
	} else if doc.URI != "" {
		content, err = uc.minio.Download(ctx, doc.URI)
		if err != nil {
			uc.updateProgress(ctx, documentID, model.DocumentStatusFailed, 0, "下载文件失败: "+err.Error())
			return fmt.Errorf("failed to download file: %w", err)
		}
	} else {
		uc.updateProgress(ctx, documentID, model.DocumentStatusFailed, 0, "文件不存在")
		return fmt.Errorf("file not found")
	}

	// 更新状态：解析中
	uc.updateProgress(ctx, documentID, model.DocumentStatusParsing, 10, "正在解析文档内容")

	// 2. 解析文档
	parsedContent, err := uc.parserMgr.Parse(ctx, doc.Name, content)
	if err != nil {
		uc.updateProgress(ctx, documentID, model.DocumentStatusFailed, 0, "解析文档失败: "+err.Error())
		return fmt.Errorf("failed to parse document: %w", err)
	}

	// 保存解析内容
	doc.RawContent = parsedContent.Text
	doc.CharCount = int64(len(parsedContent.Text))
	if parsedContent.TableInfo != nil {
		tableJSON, _ := json.Marshal(parsedContent.TableInfo)
		doc.TableInfo = string(tableJSON)
	}

	uc.updateProgress(ctx, documentID, model.DocumentStatusParsing, 30, "文档解析完成")

	// 更新状态：分块中
	uc.updateProgress(ctx, documentID, model.DocumentStatusChunking, 35, "开始分块")

	// 3. 解析分块策略
	var chunkStrategy model.ChunkingStrategy
	if doc.ChunkingStrategy != "" {
		if err := json.Unmarshal([]byte(doc.ChunkingStrategy), &chunkStrategy); err != nil {
			chunkStrategy = model.ChunkingStrategy{Type: "default", ChunkSize: 500, ChunkOverlap: 50}
		}
	}

	// 4. 分块
	chunks, err := uc.parserMgr.Chunk(ctx, parsedContent.Text, &chunkStrategy)
	if err != nil {
		uc.updateProgress(ctx, documentID, model.DocumentStatusFailed, 0, "分块失败: "+err.Error())
		return fmt.Errorf("failed to chunk: %w", err)
	}

	uc.updateProgress(ctx, documentID, model.DocumentStatusChunking, 50, fmt.Sprintf("分块完成，共%d个切片", len(chunks)))

	// 5. 删除旧切片
	if err := uc.sliceRepo.DeleteByDocumentID(ctx, documentID); err != nil {
		uc.log.Warnf("failed to delete old slices: %v", err)
	}

	// 6. 创建新切片并向量化
	totalSlices := len(chunks)
	var processedSlices int

	for i, chunk := range chunks {
		slice := &model.Slice{
			DocumentID:  documentID,
			KnowledgeID: doc.KnowledgeID,
			Content:     chunk.Content,
			IndexNum:    i,
			CharCount:   len(chunk.Content),
			Position:     chunk.Position,
			Status:      model.SliceStatusActive,
		}

		if err := uc.sliceRepo.Create(ctx, slice); err != nil {
			uc.log.Errorf("failed to create slice %d: %v", i, err)
			continue
		}

		// 生成向量
		vector, err := uc.embedder.EmbedOne(ctx, chunk.Content)
		if err != nil {
			uc.log.Errorf("failed to embed slice %d: %v", i, err)
			continue
		}

		// 存储向量
		if err := uc.vectorStore.Insert(ctx, &VectorInsertRequest{
			KnowledgeID: doc.KnowledgeID,
			DocumentID:  documentID,
			SliceID:     slice.ID,
			Content:     chunk.Content,
			Vector:      vector,
		}); err != nil {
			uc.log.Errorf("failed to insert vector for slice %d: %v", i, err)
		}

		processedSlices++

		// 更新进度 (50% - 90%)
		progress := 50 + int(float64(processedSlices)/float64(totalSlices)*40)
		if i%10 == 0 || i == totalSlices-1 {
			uc.updateProgress(ctx, documentID, model.DocumentStatusChunking, progress,
				fmt.Sprintf("已处理 %d/%d 个切片", processedSlices, totalSlices))
		}
	}

	// 7. 更新文档状态
	doc.SliceCount = int64(processedSlices)
	doc.Status = model.DocumentStatusIndexed
	doc.Progress = 100
	if err := uc.docRepo.Update(ctx, doc); err != nil {
		uc.log.Errorf("failed to update document: %v", err)
	}

	// 8. 更新知识库的切片数量
	delta := int64(processedSlices)
	uc.knowledgeRepo.IncrementSliceCount(ctx, doc.KnowledgeID, int(delta))

	uc.updateProgress(ctx, documentID, model.DocumentStatusIndexed, 100, "处理完成")

	return nil
}

// ResegmentDocument 重新分块文档
func (uc *DocumentUseCase) ResegmentDocument(ctx context.Context, documentID int64, strategy *model.ChunkingStrategy) error {
	// 获取文档
	doc, err := uc.docRepo.GetByID(ctx, documentID)
	if err != nil {
		return fmt.Errorf("document not found: %w", err)
	}

	// 更新分块策略
	if strategy != nil {
		chunkJSON, _ := json.Marshal(strategy)
		doc.ChunkingStrategy = string(chunkJSON)
	}

	// 重新处理
	return uc.ProcessDocument(ctx, documentID)
}

// CreateDocument 创建文档记录（不包含文件上传，由 service 层处理）
func (uc *DocumentUseCase) CreateDocument(ctx context.Context, req *CreateDocumentRequest) (*model.Document, error) {
	// 确定文件扩展名
	ext := req.FileExtension
	if ext == "" {
		ext = model.FileExtension(getExt(req.Filename))
	}

	// 确定文档类型
	docType := model.DocumentTypeFile
	if ext == model.ExtTXT || ext == model.ExtMD {
		docType = model.DocumentTypeText
	}

	doc := &model.Document{
		KnowledgeID:   req.KnowledgeID,
		Name:          req.Filename,
		Type:          docType,
		URI:           "",
		FileExtension: ext,
		Status:        model.DocumentStatusPending,
		CharCount:    int64(len(req.Content)),
		Progress:      0,
		CreatorID:     req.CreatorID,
	}

	// 保存分块策略
	if req.ChunkingStrategy != nil {
		chunkJSON, _ := json.Marshal(req.ChunkingStrategy)
		doc.ChunkingStrategy = string(chunkJSON)
	}

	// 保存解析策略
	if req.ParsingStrategy != nil {
		parseJSON, _ := json.Marshal(req.ParsingStrategy)
		doc.ParsingStrategy = string(parseJSON)
	}

	if err := uc.docRepo.Create(ctx, doc); err != nil {
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	return doc, nil
}

// DeleteDocument 删除文档
func (uc *DocumentUseCase) DeleteDocument(ctx context.Context, id int64) error {
	doc, err := uc.docRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("document not found: %w", err)
	}

	// 删除向量数据
	if err := uc.vectorStore.DeleteByDocumentID(ctx, id); err != nil {
		uc.log.Warnf("failed to delete vectors for document %d: %v", id, err)
	}

	// 删除切片
	if err := uc.sliceRepo.DeleteByDocumentID(ctx, id); err != nil {
		uc.log.Warnf("failed to delete slices for document %d: %v", id, err)
	}

	// 删除对象存储中的文件
	if doc.URI != "" {
		if err := uc.minio.Delete(ctx, doc.URI); err != nil {
			uc.log.Warnf("failed to delete file for document %d: %v", id, err)
		}
	}

	// 更新知识库文档数量
	uc.knowledgeRepo.IncrementDocCount(ctx, doc.KnowledgeID, -1)

	return uc.docRepo.Delete(ctx, id)
}

// ListDocument 列出文档
func (uc *DocumentUseCase) ListDocument(ctx context.Context, query *ListDocumentQuery) ([]*model.Document, int64, error) {
	docQuery := &DocumentListQuery{
		KnowledgeID: query.KnowledgeID,
		Status:      query.Status,
		Keyword:     query.Keyword,
		Page:        query.Page,
		PageSize:    query.PageSize,
	}

	return uc.docRepo.List(ctx, docQuery)
}

// GetDocument 获取文档
func (uc *DocumentUseCase) GetDocument(ctx context.Context, id int64) (*model.Document, error) {
	return uc.docRepo.GetByID(ctx, id)
}

// GetDocumentProgress 获取文档处理进度
func (uc *DocumentUseCase) GetDocumentProgress(ctx context.Context, documentID int64) (*DocumentProgress, error) {
	doc, err := uc.docRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}

	return &DocumentProgress{
		DocumentID: doc.ID,
		Status:     getStatusString(doc.Status),
		Progress:   doc.Progress,
		Message:    "",
		SliceCount: int(doc.SliceCount),
	}, nil
}

// getExt 提取文件扩展名
func getExt(filename string) string {
	for i := len(filename) - 1; i >= 0; i-- {
		if filename[i] == '.' {
			return filename[i:]
		}
	}
	return ""
}

// updateProgress 更新进度
func (uc *DocumentUseCase) updateProgress(ctx context.Context, documentID int64, status model.DocumentStatus, progress int, message string) {
	// 回调通知
	if uc.progressCallback != nil {
		uc.progressCallback(&DocumentProgress{
			DocumentID: documentID,
			Status:     getStatusString(status),
			Progress:   progress,
			Message:    message,
		})
	}
}

// getStatusString 状态值转字符串
func getStatusString(status model.DocumentStatus) string {
	switch status {
	case model.DocumentStatusUploading:
		return "uploading"
	case model.DocumentStatusPending:
		return "pending"
	case model.DocumentStatusParsing:
		return "parsing"
	case model.DocumentStatusChunking:
		return "chunking"
	case model.DocumentStatusIndexed:
		return "indexed"
	case model.DocumentStatusFailed:
		return "failed"
	case model.DocumentStatusPaused:
		return "paused"
	default:
		return "unknown"
	}
}
