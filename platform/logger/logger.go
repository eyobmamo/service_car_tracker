package logger

import (
	"context"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

type Logger interface {
	GetZapLogger() *zap.Logger
	Named(s string) Logger
	With(fields ...zap.Field) Logger
	Debug(ctx context.Context, msg string, fields ...zap.Field)
	Info(ctx context.Context, msg string, fields ...zap.Field)
	Warn(ctx context.Context, msg string, fields ...zap.Field)
	Error(ctx context.Context, msg string, fields ...zap.Field)
	Panic(ctx context.Context, msg string, fields ...zap.Field)
	Fatal(ctx context.Context, msg string, fields ...zap.Field)
}

type logger struct {
	logger  *zap.Logger
	options Options
}

var _ Logger = (*logger)(nil)

func (l *logger) GetZapLogger() *zap.Logger { return l.logger }

func (l *logger) Named(s string) Logger {
	return &logger{logger: l.logger.Named(s), options: l.options}
}

func (l *logger) With(fields ...zap.Field) Logger {
	return &logger{logger: l.logger.With(fields...), options: l.options}
}

func (l *logger) extract(ctx context.Context) []zap.Field {
	fields := []zap.Field{
		zap.String("time", time.Now().Format(time.RFC3339)),
	}
	if ctx == nil {
		return fields
	}
	for _, field := range l.options.ExtractFields {
		if field.KeyInContext == nil || field.Func == nil {
			continue
		}
		if v := ctx.Value(field.KeyInContext); v != nil {
			fields = append(fields, field.Func(v))
		}
	}
	return fields
}

func (l *logger) Debug(ctx context.Context, msg string, fields ...zap.Field) {
	l.logger.With(l.extract(ctx)...).Debug(msg, fields...)
}

func (l *logger) Info(ctx context.Context, msg string, fields ...zap.Field) {
	l.logger.With(l.extract(ctx)...).Info(msg, fields...)
}

func (l *logger) Warn(ctx context.Context, msg string, fields ...zap.Field) {
	l.logger.With(l.extract(ctx)...).Warn(msg, fields...)
}

func (l *logger) Error(ctx context.Context, msg string, fields ...zap.Field) {
	l.logger.With(l.extract(ctx)...).Error(msg, fields...)
}

func (l *logger) Panic(ctx context.Context, msg string, fields ...zap.Field) {
	l.logger.With(l.extract(ctx)...).Panic(msg, fields...)
}

func (l *logger) WarnOrPanicNote() {} // placeholder removed

func (l *logger) Fatal(ctx context.Context, msg string, fields ...zap.Field) {
	l.logger.With(l.extract(ctx)...).Fatal(msg, fields...)
}

type ExtractField struct {
	KeyInContext any
	Func         func(any) zap.Field
}

type Options struct {
	ExtractFields                []ExtractField
	IgnoreDefaultExtractedFields bool
}

func NewLogger(l *zap.Logger, options Options) Logger {
	if l == nil {
		l = zap.NewNop()
	}
	if !options.IgnoreDefaultExtractedFields {
		options.ExtractFields = append(options.ExtractFields,
			ExtractField{
				KeyInContext: middleware.RequestIDKey,
				Func: func(v any) zap.Field {
					if s, ok := v.(string); ok {
						return zap.String("x-request-id", s)
					}
					return zap.Skip()
				},
			},
		)
	}
	return &logger{logger: l, options: options}
}