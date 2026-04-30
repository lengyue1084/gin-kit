package middleware

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/timeout"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/google/wire"
	"go.uber.org/zap"

	_const "github.com/lengyue1084/gin-kit/pkg/const"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

var ProviderSet = wire.NewSet(NewMiddleware)

type middleware interface {
	CorsMiddleware() gin.HandlerFunc
	LoggerMiddleware() gin.HandlerFunc
	RecoveryMiddleware() gin.HandlerFunc
	TraceIdMiddleware() gin.HandlerFunc
	TimeoutMiddleware(s time.Duration) gin.HandlerFunc
}

type Middleware struct {
	log *logger.Logger
}

var _ middleware = (*Middleware)(nil)

func NewMiddleware(log *logger.Logger) *Middleware {
	return &Middleware{
		log: log,
	}
}

func (m *Middleware) CorsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		origin := c.Request.Header.Get("Origin")
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Headers", "Content-Type,AccessToken,X-CSRF-Token, Authorization, Token,X-Token,X-User-Id")
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS,DELETE,PUT")
		c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Content-Type")
		c.Header("Access-Control-Allow-Credentials", "true")
		if method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
		}
		c.Next()
	}
}

func (m *Middleware) timeoutResponse(c *gin.Context) {
	m.log.WithContext(c).Error("Request Timeout")
	c.String(http.StatusRequestTimeout, "timeout")
	c.Abort()
}

func (m *Middleware) TimeoutMiddleware(timeoutDuration time.Duration) gin.HandlerFunc {
	return timeout.New(
		timeout.WithTimeout(timeoutDuration),
		timeout.WithResponse(m.timeoutResponse),
	)
}

func (m *Middleware) RecoveryMiddleware() gin.HandlerFunc {
	return gin.Recovery()
}

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (r responseBodyWriter) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

func (m *Middleware) LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		logBody := shouldLogBody(path)

		var requestBody string
		if logBody && c.Request.Method != "GET" && c.Request.Body != nil {
			bodyBytes, _ := io.ReadAll(c.Request.Body)
			requestBody = string(bodyBytes)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		baseFields := []zap.Field{
			zap.String(_const.TraceId, c.GetString(_const.TraceId)),
			zap.String(_const.SpanId, c.GetString(_const.SpanId)),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),
			zap.Any("headers", c.Request.Header),
			zap.String("requestBody", requestBody),
		}

		var responseBody bytes.Buffer
		if logBody {
			c.Writer = &responseBodyWriter{c.Writer, &responseBody}
		}

		c.Next()

		end := time.Now()
		latency := end.Sub(start)
		status := c.Writer.Status()

		respBodyStr := "[skipped]"
		if logBody {
			respBodyStr = responseBody.String()
		} else if summary, exists := c.Get(_const.CtxKeyResponseSummary); exists {
			respBodyStr, _ = summary.(string)
		}

		responseFields := []zap.Field{
			zap.Int("status", status),
			zap.Duration("latency", latency),
			zap.Int("bodySize", c.Writer.Size()),
			zap.String("responseBody", respBodyStr),
		}

		baseFields = append(baseFields, responseFields...)

		logMsg := "request completed"
		switch {
		case status >= 500:
			logMsg = "server error"
			m.log.WithZapFields(baseFields...).Error(logMsg)
		case status >= 400:
			logMsg = "client error"
			m.log.WithZapFields(baseFields...).Warn(logMsg)
		default:
			m.log.WithZapFields(baseFields...).Info(logMsg)
		}
	}
}

func shouldLogBody(path string) bool {
	return !strings.HasPrefix(path, "/debug/pprof")
}

func (m *Middleware) TraceIdMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceId := c.Request.Header.Get("traceId")
		spanId := uuid.New().String()
		if traceId == "" {
			traceId = spanId
		}
		c.Set(_const.TraceId, traceId)
		c.Set(_const.SpanId, spanId)

		ctx := context.WithValue(c.Request.Context(), _const.TraceId, traceId)
		ctx = context.WithValue(ctx, _const.SpanId, spanId)
		c.Request = c.Request.WithContext(ctx)

		c.Writer.Header().Set("X-Request-Id", traceId)
		c.Next()
	}
}
