package api

import (
	"time"
)

// SliceCreateReq 创建切片请求
type SliceCreateReq struct {
	DocumentID int64  `json:"document_id" binding:"required"`
	KnowledgeID int64 `json:"knowledge_id" binding:"required"`
	Content    string `json:"content" binding:"required"`
	Index      int    `json:"index"`
}

// SliceCreateResp 创建切片响应
type SliceCreateResp struct {
	ID         int64     `json:"id"`
	DocumentID int64     `json:"document_id"`
	Content    string    `json:"content"`
	Index      int       `json:"index"`
	CreatedAt  time.Time `json:"created_at"`
}

// SliceUpdateReq 更新切片请求
type SliceUpdateReq struct {
	ID      int64  `json:"id" binding:"required"`
	Content string `json:"content" binding:"required"`
}

// SliceDeleteReq 删除切片请求
type SliceDeleteReq struct {
	ID int64 `json:"id" binding:"required"`
}

// SliceGetReq 获取切片请求
type SliceGetReq struct {
	ID int64 `json:"id" binding:"required"`
}

// SliceGetResp 获取切片响应
type SliceGetResp struct {
	ID          int64     `json:"id"`
	DocumentID   int64     `json:"document_id"`
	KnowledgeID int64     `json:"knowledge_id"`
	Content     string    `json:"content"`
	Index       int       `json:"index"`
	Status      int       `json:"status"`
	CharCount   int64     `json:"char_count"`
	ExtraInfo   string    `json:"extra_info,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SliceListReq 切片列表请求
type SliceListReq struct {
	DocumentID  int64 `form:"document_id" binding:"required"`
	KnowledgeID int64 `form:"knowledge_id" binding:"required"`
	Page        int   `form:"page"`
	PageSize    int   `form:"page_size"`
	Status      int   `form:"status"`
	Keyword     string `form:"keyword"`
}

// SliceListResp 切片列表响应
type SliceListResp struct {
	Total int64        `json:"total"`
	List  []*SliceItem `json:"list"`
}

// SliceItem 切片列表项
type SliceItem struct {
	ID          int64     `json:"id"`
	DocumentID  int64     `json:"document_id"`
	KnowledgeID int64     `json:"knowledge_id"`
	Content     string    `json:"content"`
	Index       int       `json:"index"`
	Status      int       `json:"status"`
	CharCount   int64     `json:"char_count"`
	Title       string    `json:"title,omitempty"`
	PageNum     int       `json:"page_num,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// ReviewSubmitReq 提交审核请求
type ReviewSubmitReq struct {
	DocumentID int64   `json:"document_id" binding:"required"`
	SliceIDs   []int64 `json:"slice_ids" binding:"required"`
}

// ReviewSubmitResp 提交审核响应
type ReviewSubmitResp struct {
	ReviewID int64 `json:"review_id"`
	Count    int   `json:"count"`
}

// ReviewApproveReq 审核通过请求
type ReviewApproveReq struct {
	ReviewID int64  `json:"review_id" binding:"required"`
	Reason   string `json:"reason"`
}

// ReviewRejectReq 审核拒绝请求
type ReviewRejectReq struct {
	ReviewID int64  `json:"review_id" binding:"required"`
	Reason   string `json:"reason" binding:"required"`
}

// ReviewListReq 审核列表请求
type ReviewListReq struct {
	KnowledgeID int64 `form:"knowledge_id" binding:"required"`
	DocumentID  int64 `form:"document_id"`
	Status     int   `form:"status"`
	Page       int   `form:"page"`
	PageSize   int   `form:"page_size"`
}

// ReviewListResp 审核列表响应
type ReviewListResp struct {
	Total int64         `json:"total"`
	List  []*ReviewItem `json:"list"`
}

// ReviewItem 审核项
type ReviewItem struct {
	ID          int64     `json:"id"`
	SliceID     int64     `json:"slice_id"`
	DocumentID  int64     `json:"document_id"`
	KnowledgeID int64     `json:"knowledge_id"`
	Status      int       `json:"status"`
	Content     string    `json:"content"`
	Reason      string    `json:"reason,omitempty"`
	ReviewerID  int64     `json:"reviewer_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// ReviewBatchReq 批量审核请求
type ReviewBatchReq struct {
	ReviewIDs []int64 `json:"review_ids" binding:"required"`
	Action    string  `json:"action" binding:"required"` // approve, reject
	Reason    string  `json:"reason"`
}
