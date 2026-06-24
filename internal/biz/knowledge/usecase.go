package knowledge

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"strings"
	"sync"

	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// KnowledgeUseCase 知识库用例
type KnowledgeUseCase struct {
	repo        KnowledgeRepo
	docRepo     DocumentRepo
	sliceRepo   SliceRepo
	minio       MinioClient
	parserMgr   ParserManager
	embedder    Embedder
	vectorStore VectorStore
	log         *logger.Logger

	// 文档处理用例
	documentUseCase *DocumentUseCase

	// 进度回调 - 每个文档可以有独立的回调
	progressCallbacks map[int64]func(progress *DocumentProgress)
	progressMu         sync.RWMutex
}

// NewKnowledgeUseCase 创建知识库用例
func NewKnowledgeUseCase(
	repo KnowledgeRepo,
	docRepo DocumentRepo,
	sliceRepo SliceRepo,
	minio MinioClient,
	parserMgr ParserManager,
	embedder Embedder,
	vectorStore VectorStore,
	log *logger.Logger,
) *KnowledgeUseCase {
	return &KnowledgeUseCase{
		repo:              repo,
		docRepo:           docRepo,
		sliceRepo:         sliceRepo,
		minio:             minio,
		parserMgr:         parserMgr,
		embedder:          embedder,
		vectorStore:       vectorStore,
		log:               log,
		progressCallbacks: make(map[int64]func(progress *DocumentProgress)),
	}
}

// SetProgressCallback 设置文档处理进度回调
func (uc *KnowledgeUseCase) SetProgressCallback(documentID int64, callback func(progress *DocumentProgress)) {
	uc.progressMu.Lock()
	defer uc.progressMu.Unlock()
	uc.progressCallbacks[documentID] = callback
}

// RemoveProgressCallback 移除进度回调
func (uc *KnowledgeUseCase) RemoveProgressCallback(documentID int64) {
	uc.progressMu.Lock()
	defer uc.progressMu.Unlock()
	delete(uc.progressCallbacks, documentID)
}

// triggerProgress 触发进度回调
func (uc *KnowledgeUseCase) triggerProgress(documentID int64, progress *DocumentProgress) {
	uc.progressMu.RLock()
	defer uc.progressMu.RUnlock()
	if callback, ok := uc.progressCallbacks[documentID]; ok {
		callback(progress)
	}
}

// SetDocumentUseCase 设置文档处理用例
func (uc *KnowledgeUseCase) SetDocumentUseCase(docUC *DocumentUseCase) {
	uc.documentUseCase = docUC
}

// GetDocumentUseCase 获取文档处理用例
func (uc *KnowledgeUseCase) GetDocumentUseCase() *DocumentUseCase {
	return uc.documentUseCase
}

// CreateKnowledge 创建知识库
func (uc *KnowledgeUseCase) CreateKnowledge(ctx context.Context, req *CreateKnowledgeRequest) (*model.Knowledge, error) {
	knowledge := &model.Knowledge{
		Name:        req.Name,
		Description: req.Description,
		CreatorID:   req.CreatorID,
		SpaceID:     req.SpaceID,
		Status:      model.KnowledgeStatusDraft,
		FormatType:  req.FormatType,
		IconURI:     req.IconURI,
	}

	if req.Config != nil {
		configJSON, err := json.Marshal(req.Config)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal config: %w", err)
		}
		knowledge.Config = string(configJSON)
	}

	if err := uc.repo.Create(ctx, knowledge); err != nil {
		return nil, fmt.Errorf("failed to create knowledge: %w", err)
	}

	return knowledge, nil
}

// UpdateKnowledge 更新知识库
func (uc *KnowledgeUseCase) UpdateKnowledge(ctx context.Context, req *UpdateKnowledgeRequest) (*model.Knowledge, error) {
	knowledge, err := uc.repo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("knowledge not found: %w", err)
	}

	if req.Name != "" {
		knowledge.Name = req.Name
	}
	if req.Description != "" {
		knowledge.Description = req.Description
	}
	if req.Status > 0 {
		knowledge.Status = req.Status
	}
	if req.IconURI != "" {
		knowledge.IconURI = req.IconURI
	}
	if req.Config != nil {
		configJSON, err := json.Marshal(req.Config)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal config: %w", err)
		}
		knowledge.Config = string(configJSON)
	}

	if err := uc.repo.Update(ctx, knowledge); err != nil {
		return nil, fmt.Errorf("failed to update knowledge: %w", err)
	}

	return knowledge, nil
}

// DeleteKnowledge 删除知识库
func (uc *KnowledgeUseCase) DeleteKnowledge(ctx context.Context, id int64) error {
	// 删除向量存储中的数据
	if err := uc.vectorStore.DeleteByKnowledgeID(ctx, id); err != nil {
		uc.log.Warnf("failed to delete vectors for knowledge %d: %v", id, err)
	}

	// 删除对象存储中的文件
	if err := uc.minio.DeleteWithPrefix(ctx, fmt.Sprintf("knowledge_%d/", id)); err != nil {
		uc.log.Warnf("failed to delete files for knowledge %d: %v", id, err)
	}

	return uc.repo.Delete(ctx, id)
}

// GetKnowledge 获取知识库详情
func (uc *KnowledgeUseCase) GetKnowledge(ctx context.Context, id int64) (*model.Knowledge, error) {
	return uc.repo.GetByID(ctx, id)
}

// ListKnowledge 列出知识库
func (uc *KnowledgeUseCase) ListKnowledge(ctx context.Context, query *ListKnowledgeQuery) ([]*model.Knowledge, int64, error) {
	// 转换为查询类型
	listQuery := &ListQuery{
		CreatorID: query.CreatorID,
		SpaceID:   query.SpaceID,
		Status:    query.Status,
		Keyword:   query.Keyword,
		Page:      query.Page,
		PageSize:  query.PageSize,
	}

	return uc.repo.List(ctx, listQuery)
}

// CreateDocument 创建文档
func (uc *KnowledgeUseCase) CreateDocument(ctx context.Context, req *CreateDocumentRequest) (*model.Document, error) {
	knowledge, err := uc.repo.GetByID(ctx, req.KnowledgeID)
	if err != nil {
		return nil, fmt.Errorf("knowledge not found: %w", err)
	}

	// 生成存储路径
	objectName := uc.minio.GenerateObjectName(req.KnowledgeID, 0, req.Filename)
	contentType := getContentType(req.Filename)

	// 上传到对象存储
	if err := uc.minio.UploadFromBytes(ctx, objectName, req.Content, contentType); err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	// 创建文档记录
	doc := &model.Document{
		KnowledgeID:   req.KnowledgeID,
		Name:          req.Filename,
		Type:          model.DocumentTypeFile,
		URI:           objectName,
		FileExtension: req.FileExtension,
		Status:        model.DocumentStatusPending,
		CreatorID:     req.CreatorID,
		CharCount:     int64(len(req.Content)),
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
		// 清理已上传的文件
		uc.minio.Delete(ctx, objectName)
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	// 更新知识库文档数量
	uc.repo.IncrementDocCount(ctx, knowledge.ID, 1)

	// 更新存储路径中的文档ID
	newObjectName := uc.minio.GenerateObjectName(req.KnowledgeID, doc.ID, req.Filename)
	uc.minio.Copy(ctx, objectName, newObjectName)
	uc.minio.Delete(ctx, objectName)

	doc.URI = newObjectName
	uc.docRepo.Update(ctx, doc)

	return doc, nil
}

// DeleteDocument 删除文档
func (uc *KnowledgeUseCase) DeleteDocument(ctx context.Context, id int64) error {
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
	if err := uc.minio.Delete(ctx, doc.URI); err != nil {
		uc.log.Warnf("failed to delete file for document %d: %v", id, err)
	}

	// 更新知识库文档数量
	uc.repo.IncrementDocCount(ctx, doc.KnowledgeID, -1)

	return uc.docRepo.Delete(ctx, id)
}

// UpdateDocument 更新文档
func (uc *KnowledgeUseCase) UpdateDocument(ctx context.Context, req *UpdateDocumentRequest) (*model.Document, error) {
	doc, err := uc.docRepo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	// 更新文档名称
	if req.Name != "" {
		doc.Name = req.Name
	}

	// 更新表结构列
	if len(req.TableHeaders) > 0 {
		// 创建新的TableInfo并序列化为JSON存储
		tableInfo := &model.TableInfo{
			Headers: req.TableHeaders,
			Rows:    0,
		}
		infoJSON, _ := json.Marshal(tableInfo)
		doc.TableInfo = string(infoJSON)
	}

	if err := uc.docRepo.Update(ctx, doc); err != nil {
		return nil, fmt.Errorf("failed to update document: %w", err)
	}

	return doc, nil
}

// GetDocument 获取文档详情
func (uc *KnowledgeUseCase) GetDocument(ctx context.Context, id int64) (*model.Document, error) {
	return uc.docRepo.GetByID(ctx, id)
}

// ListDocument 列出文档
func (uc *KnowledgeUseCase) ListDocument(ctx context.Context, query *ListDocumentQuery) ([]*model.Document, int64, error) {
	listQuery := &DocumentListQuery{
		KnowledgeID: query.KnowledgeID,
		Status:      query.Status,
		Keyword:     query.Keyword,
		Page:        query.Page,
		PageSize:    query.PageSize,
	}

	return uc.docRepo.List(ctx, listQuery)
}

// ListSlice 列出切片
func (uc *KnowledgeUseCase) ListSlice(ctx context.Context, query *ListSliceQuery) ([]*model.Slice, int64, error) {
	listQuery := &SliceListQuery{
		DocumentID:  query.DocumentID,
		KnowledgeID: query.KnowledgeID,
		Status:      query.Status,
		Page:        query.Page,
		PageSize:    query.PageSize,
	}

	return uc.sliceRepo.List(ctx, listQuery)
}

// UpdateSlice 更新切片
func (uc *KnowledgeUseCase) UpdateSlice(ctx context.Context, req *UpdateSliceRequest) (*model.Slice, error) {
	slice, err := uc.sliceRepo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("slice not found: %w", err)
	}

	if req.Content != "" {
		slice.Content = req.Content
		slice.CharCount = len(req.Content)
	}
	if req.Status > 0 {
		slice.Status = req.Status
	}

	if err := uc.sliceRepo.Update(ctx, slice); err != nil {
		return nil, fmt.Errorf("failed to update slice: %w", err)
	}

	return slice, nil
}

// DeleteSlice 删除切片
func (uc *KnowledgeUseCase) DeleteSlice(ctx context.Context, id int64) error {
	slice, err := uc.sliceRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("slice not found: %w", err)
	}

	// 删除向量
	if err := uc.vectorStore.DeleteBySliceID(ctx, id); err != nil {
		uc.log.Warnf("failed to delete vector for slice %d: %v", id, err)
	}

	// 更新知识库切片数量
	uc.repo.IncrementSliceCount(ctx, slice.KnowledgeID, -1)

	return uc.sliceRepo.Delete(ctx, id)
}

// UpdateConfig 更新知识库配置
func (uc *KnowledgeUseCase) UpdateConfig(ctx context.Context, req *UpdateKnowledgeConfigRequest) error {
	knowledge, err := uc.repo.GetByID(ctx, req.ID)
	if err != nil {
		return fmt.Errorf("knowledge not found: %w", err)
	}

	if req.Config != nil {
		configJSON, err := json.Marshal(req.Config)
		if err != nil {
			return fmt.Errorf("failed to marshal config: %w", err)
		}
		knowledge.Config = string(configJSON)
	}

	return uc.repo.Update(ctx, knowledge)
}

// ResegmentDocument 重新分块文档
func (uc *KnowledgeUseCase) ResegmentDocument(ctx context.Context, documentID int64, strategy *model.ChunkingStrategy) error {
	doc, err := uc.docRepo.GetByID(ctx, documentID)
	if err != nil {
		return fmt.Errorf("document not found: %w", err)
	}

	// 更新分块策略
	if strategy != nil {
		chunkJSON, _ := json.Marshal(strategy)
		doc.ChunkingStrategy = string(chunkJSON)
		uc.docRepo.Update(ctx, doc)
	}

	// 调用文档处理用例进行重新分块
	docUC := NewDocumentUseCase(
		uc.docRepo,
		uc.sliceRepo,
		uc.repo,
		uc.minio,
		uc.parserMgr,
		uc.embedder,
		uc.vectorStore,
		uc.log,
	)
	return docUC.ProcessDocument(ctx, documentID)
}

// getContentType 根据文件扩展名获取 Content-Type
func getContentType(filename string) string {
	ext := strings.ToLower(filename)
	if idx := strings.LastIndex(ext, "."); idx != -1 {
		ext = ext[idx:]
	}

	switch model.FileExtension(ext) {
	case model.ExtPDF:
		return "application/pdf"
	case model.ExtDOC:
		return "application/msword"
	case model.ExtDOCX:
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case model.ExtXLSX:
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case model.ExtCSV:
		return "text/csv"
	case model.ExtTXT:
		return "text/plain"
	case model.ExtMD:
		return "text/markdown"
	case model.ExtJSON:
		return "application/json"
	case model.ExtJSONL:
		return "application/jsonl"
	case model.ExtJPG, model.ExtJPEG:
		return "image/jpeg"
	case model.ExtPNG:
		return "image/png"
	default:
		return mime.TypeByExtension(ext)
	}
}

// ============ 审核相关方法 ============

// CreateReview 创建审核记录
func (uc *KnowledgeUseCase) CreateReview(ctx context.Context, req *CreateReviewRequest) (*model.DocumentReview, error) {
	review := &model.DocumentReview{
		DocumentID: req.DocumentID,
		KnowledgeID: req.KnowledgeID,
		ReviewerID: req.ReviewerID,
		Type:     req.ReviewType,
		Content:  req.Content,
	}

	if err := uc.CreateReviewRecord(ctx, review); err != nil {
		return nil, fmt.Errorf("failed to create review: %w", err)
	}

	return review, nil
}

// MGetReview 批量获取审核记录
func (uc *KnowledgeUseCase) MGetReview(ctx context.Context, req *MGetReviewRequest) ([]*model.DocumentReview, error) {
	if len(req.DocumentIDs) == 0 {
		return []*model.DocumentReview{}, nil
	}

	return uc.GetReviewByDocumentIDs(ctx, req.DocumentIDs)
}

// SaveReview 保存审核结果
func (uc *KnowledgeUseCase) SaveReview(ctx context.Context, req *SaveReviewRequest) error {
	review, err := uc.GetReviewByID(ctx, req.ID)
	if err != nil {
		return fmt.Errorf("review not found: %w", err)
	}

	review.Content = req.Content
	if req.Approved {
		review.Type = model.ReviewTypeApproved
	}

	return uc.UpdateReviewRecord(ctx, review)
}

// ListReview 列出审核记录
func (uc *KnowledgeUseCase) ListReview(ctx context.Context, query *ListReviewQuery) ([]*model.DocumentReview, int64, error) {
	reviewQuery := &ListReviewQueryInternal{
		DocumentID: query.DocumentID,
		KnowledgeID: query.KnowledgeID,
		ReviewerID: query.ReviewerID,
		ReviewType: query.ReviewType,
		Page:       query.Page,
		PageSize:   query.PageSize,
	}
	return uc.ListReviewRecords(ctx, reviewQuery)
}

// ApproveReview 审核通过
func (uc *KnowledgeUseCase) ApproveReview(ctx context.Context, id int64, note string) error {
	review, err := uc.GetReviewByID(ctx, id)
	if err != nil {
		return fmt.Errorf("review not found: %w", err)
	}

	review.Type = model.ReviewTypeApproved
	review.Content = note

	return uc.UpdateReviewRecord(ctx, review)
}

// RejectReview 审核拒绝
func (uc *KnowledgeUseCase) RejectReview(ctx context.Context, id int64, note string) error {
	review, err := uc.GetReviewByID(ctx, id)
	if err != nil {
		return fmt.Errorf("review not found: %w", err)
	}

	review.Type = model.ReviewTypeRejected
	review.Content = note

	return uc.UpdateReviewRecord(ctx, review)
}

// Placeholder methods for review repo operations (need to be injected or called via interface)
func (uc *KnowledgeUseCase) CreateReviewRecord(ctx context.Context, review *model.DocumentReview) error {
	// TODO: Implement via injected review repo or call to document use case
	uc.log.Infof("CreateReviewRecord called for document %d", review.DocumentID)
	return nil
}

func (uc *KnowledgeUseCase) GetReviewByDocumentIDs(ctx context.Context, docIDs []int64) ([]*model.DocumentReview, error) {
	// TODO: Implement via injected review repo
	uc.log.Infof("GetReviewByDocumentIDs called for %d documents", len(docIDs))
	return []*model.DocumentReview{}, nil
}

func (uc *KnowledgeUseCase) GetReviewByID(ctx context.Context, id int64) (*model.DocumentReview, error) {
	// TODO: Implement via injected review repo
	return &model.DocumentReview{ID: id}, nil
}

func (uc *KnowledgeUseCase) UpdateReviewRecord(ctx context.Context, review *model.DocumentReview) error {
	// TODO: Implement via injected review repo
	uc.log.Infof("UpdateReviewRecord called for review %d", review.ID)
	return nil
}

// ListReviewQueryInternal 内部审核列表查询
type ListReviewQueryInternal struct {
	DocumentID  int64
	KnowledgeID int64
	ReviewerID int64
	ReviewType *model.ReviewType
	Page        int
	PageSize    int
}

func (uc *KnowledgeUseCase) ListReviewRecords(ctx context.Context, query *ListReviewQueryInternal) ([]*model.DocumentReview, int64, error) {
	// TODO: Implement via injected review repo
	uc.log.Infof("ListReviewRecords called")
	return []*model.DocumentReview{}, 0, nil
}
