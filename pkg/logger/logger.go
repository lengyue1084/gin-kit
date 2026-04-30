package logger

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/google/wire"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	logger2 "gorm.io/gorm/logger"

	"github.com/lengyue1084/gin-kit/internal/conf"
	_const "github.com/lengyue1084/gin-kit/pkg/const"
	"github.com/lengyue1084/gin-kit/pkg/tool"
)

var ProviderSet = wire.NewSet(NewLogger, NewGormLogger)

// LoggerInterface is the application logger contract.
type LoggerInterface interface {
	Debug(args ...interface{})
	Info(args ...interface{})
	Warn(args ...interface{})
	Error(args ...interface{})
	Fatal(args ...interface{})
	Panic(args ...interface{})

	DebugF(template string, args ...interface{})
	InfoF(template string, args ...interface{})
	WarnF(template string, args ...interface{})
	ErrorF(template string, args ...interface{})
	FatalF(template string, args ...interface{})
	PanicF(template string, args ...interface{})

	DebugWithContext(ctx context.Context, template string, args ...interface{})
	InfoWithContext(ctx context.Context, template string, args ...interface{})
	WarnWithContext(ctx context.Context, template string, args ...interface{})
	ErrorWithContext(ctx context.Context, template string, args ...interface{})
	FatalWithContext(ctx context.Context, template string, args ...interface{})
	PanicWithContext(ctx context.Context, template string, args ...interface{})

	With(args ...interface{}) *zap.SugaredLogger
	WithContext(ctx context.Context) *Logger
	WithError(err error) *Logger
	WithFields(fields map[string]interface{}) *Logger
	WithField(key string, value interface{}) *Logger
}

var _ LoggerInterface = (*Logger)(nil)

type Logger struct {
	*zap.SugaredLogger
}

// WithContext returns a new Logger with trace/span fields from ctx.
func (l *Logger) WithContext(ctx context.Context) *Logger {
	var fields []interface{}
	if traceIdValue := ctx.Value(_const.TraceId); traceIdValue != nil {
		if traceId, ok := traceIdValue.(string); ok && traceId != "" {
			fields = append(fields, _const.TraceId, traceId)
		}
	}
	if spanIdValue := ctx.Value(_const.SpanId); spanIdValue != nil {
		if spanId, ok := spanIdValue.(string); ok && spanId != "" {
			fields = append(fields, _const.SpanId, spanId)
		}
	}

	if len(fields) == 0 {
		return l
	}

	return &Logger{
		SugaredLogger: l.SugaredLogger.With(fields...),
	}
}

// NewLogger builds a production-style zap logger from config.
func NewLogger(conf *conf.Conf) *Logger {
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	logPath := conf.Conf.GetString("log.path")
	if logPath == "" {
		logPath = "./logs/log.log"
	}

	maxSize := conf.Conf.GetInt("log.max_size")
	if maxSize == 0 {
		maxSize = 100
	}

	maxBackups := conf.Conf.GetInt("log.max_backups")
	if maxBackups == 0 {
		maxBackups = 30
	}

	maxAge := conf.Conf.GetInt("log.max_age")
	if maxAge == 0 {
		maxAge = 30
	}

	fileWriter := zapcore.AddSync(&lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    maxSize,
		MaxBackups: maxBackups,
		MaxAge:     maxAge,
		Compress:   conf.Conf.GetBool("log.compress"),
		LocalTime:  conf.Conf.GetBool("server.dev"),
	})

	var writers []zapcore.WriteSyncer
	writers = append(writers, fileWriter)

	if conf.Conf.GetBool("server.dev") {
		writers = append(writers, zapcore.AddSync(os.Stdout))
	}

	logLevel := zap.InfoLevel
	levelStr := conf.Conf.GetString("log.level")
	if level, err := zapcore.ParseLevel(levelStr); err == nil {
		logLevel = level
	}

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.NewMultiWriteSyncer(writers...),
		logLevel,
	)

	core = zapcore.NewSamplerWithOptions(
		core,
		time.Second,
		5000,
		100,
	)

	zl := zap.New(core,
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
		zap.AddCallerSkip(1),
		zap.Fields(zap.String("server", conf.Conf.GetString("server.name"))),
	)

	return &Logger{
		SugaredLogger: zl.Sugar(),
	}
}

func (l *Logger) With(args ...interface{}) *zap.SugaredLogger {
	return l.SugaredLogger.With(args...)
}

func (l *Logger) WithZapFields(args ...zap.Field) *zap.SugaredLogger {
	return l.SugaredLogger.With(tool.ToInterfaceSlice(args)...)
}

func (l *Logger) Error(args ...interface{}) {
	l.SugaredLogger.Error(args...)
}

func (l *Logger) Info(args ...interface{}) {
	l.SugaredLogger.Info(args...)
}

func (l *Logger) Warn(args ...interface{}) {
	l.SugaredLogger.Warn(args...)
}

func (l *Logger) Debug(args ...interface{}) {
	l.SugaredLogger.Debug(args...)
}

func (l *Logger) Fatal(args ...interface{}) {
	l.SugaredLogger.Fatal(args...)
}

func (l *Logger) Panic(args ...interface{}) {
	l.SugaredLogger.Panic(args...)
}

func (l *Logger) WithError(err error) *Logger {
	return &Logger{
		SugaredLogger: l.SugaredLogger.With("error", err),
	}
}

func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	return &Logger{
		SugaredLogger: l.SugaredLogger.With(fields),
	}
}

func (l *Logger) WithField(key string, value interface{}) *Logger {
	return &Logger{
		SugaredLogger: l.SugaredLogger.With(key, value),
	}
}

func (l *Logger) InfoF(template string, args ...interface{}) {
	l.SugaredLogger.Infof(template, args...)
}

func (l *Logger) InfoWithContext(ctx context.Context, template string, args ...interface{}) {
	l.WithContext(ctx).SugaredLogger.Infof(template, args...)
}

func (l *Logger) ErrorF(template string, args ...interface{}) {
	l.SugaredLogger.Errorf(template, args...)
}

func (l *Logger) ErrorWithContext(ctx context.Context, template string, args ...interface{}) {
	l.WithContext(ctx).SugaredLogger.Errorf(template, args...)
}

func (l *Logger) WarnF(template string, args ...interface{}) {
	l.SugaredLogger.Warnf(template, args...)
}

func (l *Logger) WarnWithContext(ctx context.Context, template string, args ...interface{}) {
	l.WithContext(ctx).SugaredLogger.Warnf(template, args...)
}

func (l *Logger) DebugF(template string, args ...interface{}) {
	l.SugaredLogger.Debugf(template, args...)
}

func (l *Logger) DebugWithContext(ctx context.Context, template string, args ...interface{}) {
	l.WithContext(ctx).SugaredLogger.Debugf(template, args...)
}

func (l *Logger) FatalF(template string, args ...interface{}) {
	l.SugaredLogger.Fatalf(template, args...)
}

func (l *Logger) FatalWithContext(ctx context.Context, template string, args ...interface{}) {
	l.WithContext(ctx).SugaredLogger.Fatalf(template, args...)
}

func (l *Logger) PanicF(template string, args ...interface{}) {
	l.SugaredLogger.Panicf(template, args...)
}

func (l *Logger) PanicWithContext(ctx context.Context, template string, args ...interface{}) {
	l.WithContext(ctx).SugaredLogger.Panicf(template, args...)
}

var _ logger2.Interface = (*GormLogger)(nil)

type GormLogger struct {
	log *Logger
}

func NewGormLogger(log *Logger) *GormLogger {
	return &GormLogger{log: log}
}

func (g *GormLogger) LogMode(level logger2.LogLevel) logger2.Interface {
	return g
}

func (g *GormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	g.log.WithContext(ctx).InfoF(msg, data...)
}

func (g *GormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	g.log.WithContext(ctx).WarnF(msg, data...)
}

func (g *GormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	msg = strings.ToValidUTF8(msg, "")
	g.log.WithContext(ctx).ErrorF(msg, data...)
}

func (g *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	log := g.log.WithContext(ctx)
	log.With(
		zap.String("sql", sql),
		zap.Duration("elapsed", elapsed),
		zap.Int64("rows", rows),
	).Info("SQL executed")
}
