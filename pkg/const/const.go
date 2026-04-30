package _const

const (
	TraceId = "traceId"
	SpanId  = "spanId"
)

type contextKey string

const (
	TxKey                 contextKey = "tx"
	CommonRetryTimes                 = 5
	CommonContextTimeout             = 5
)

const (
	RefreshTickerTime = 10 * 60
)

const (
	CtxKeyResponseSummary = "response_summary"
)

const DefaultESIndex = "app_logs"
