package knowledge

import (
	"bytes"
	"context"
	"encoding/base64"
	"strings"

	"github.com/lengyue1084/gin-kit/internal/data/document/parser"
	"github.com/lengyue1084/gin-kit/internal/data/document/parser/types"
	"github.com/lengyue1084/gin-kit/internal/data/model"
)

// parserAdapter 解析器适配器 - 将 parser.Manager 适配为 biz.ParserManager
type parserAdapter struct {
	manager parser.Manager
}

// NewParserAdapter 创建解析器适配器
func NewParserAdapter(manager parser.Manager) ParserManager {
	return &parserAdapter{manager: manager}
}

// Parse 解析文档
func (p *parserAdapter) Parse(ctx context.Context, filename string, content []byte) (*ParseResult, error) {
	// 从文件名获取扩展名
	ext := getFileExtension(filename)

	// 获取对应的解析器
	parser, err := p.manager.GetParser(ext)
	if err != nil {
		return nil, err
	}

	// 解析文档
	result, err := parser.Parse(ctx, bytes.NewReader(content), nil)
	if err != nil {
		return nil, err
	}

	// 转换为 biz.ParseResult
	bizResult := &ParseResult{
		Text: result.Content,
	}
	if len(result.Tables) > 0 {
		table := result.Tables[0]
		bizResult.TableInfo = &model.TableInfo{
			Headers: table.Headers,
			Rows:    len(table.Rows),
		}
	}
	for _, img := range result.Images {
		var base64Data string
		if len(img.Data) > 0 {
			base64Data = base64.StdEncoding.EncodeToString(img.Data)
		}
		bizResult.Images = append(bizResult.Images, ImageInfo{
			Index:    img.Index,
			Base64:   base64Data,
			PageNum:  0,
			Position: img.MimeType,
		})
	}

	return bizResult, nil
}

// Chunk 分块
func (p *parserAdapter) Chunk(ctx context.Context, text string, strategy *model.ChunkingStrategy) ([]Chunk, error) {
	// 直接返回文本作为一个块
	// TODO: 实现真正的分块逻辑
	return []Chunk{
		{
			Content:  text,
			Index:    0,
			Position: "",
			Metadata: nil,
		},
	}, nil
}

// getFileExtension 获取文件扩展名
func getFileExtension(filename string) types.FileExtension {
	idx := strings.LastIndex(filename, ".")
	if idx == -1 {
		return ""
	}
	return types.FileExtension(strings.ToLower(filename[idx:]))
}
