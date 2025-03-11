package utils

import (
	"context"
	"crypto/rand"
	"fmt"

	"ariga.io/sqlcomment"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/transport"
	trangrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
	"go.opencensus.io/trace"
)

const (
	IstioTraceId = "x-b3-traceid" // istio trace id
	IstioSpanId  = "x-b3-spanid"  // istio span id
)

const (
	IstioPrefix = "x-" // istio header prefix
)

// TraceID returns a traceid valuer.
func TraceID() log.Valuer {
	return func(ctx context.Context) interface{} {
		tp, _ := transport.FromServerContext(ctx)
		traceId := ""
		if tp == nil {
			return getTraceIDFromContext(ctx)
		}
		switch tpKind := tp.Kind(); tpKind {
		case transport.KindHTTP:
			tpHttp := tp.(*http.Transport)
			traceId = tpHttp.RequestHeader().Get(IstioTraceId)
		case transport.KindGRPC:
			tpGrpc := tp.(*trangrpc.Transport)
			traceId = tpGrpc.RequestHeader().Get(IstioTraceId)
		}
		return traceId
	}
}

// SpanID returns a spanid valuer.
func SpanID() log.Valuer {
	return func(ctx context.Context) interface{} {
		tp, _ := transport.FromServerContext(ctx)
		if tp == nil {
			return ""
		}
		spanId := ""
		switch tpKind := tp.Kind(); tpKind {
		case transport.KindHTTP:
			tpHttp := tp.(*http.Transport)
			spanId = tpHttp.RequestHeader().Get(IstioSpanId)
		case transport.KindGRPC:
			tpGrpc := tp.(*trangrpc.Transport)
			spanId = tpGrpc.RequestHeader().Get(IstioSpanId)
		}
		return spanId
	}
}

// trace middleware: 将traceId添加到返回头里
func TraceServer() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			if tr, ok := transport.FromServerContext(ctx); ok {
				// 断言成HTTP的Transport可以拿到特殊信息
				if ht, ok := tr.(*http.Transport); ok {
					traceId := ht.RequestHeader().Get(IstioTraceId)
					if len(traceId) == 0 {
						traceId = generateTraceID().String()
						tr.RequestHeader().Set(IstioTraceId, traceId)
					}
					tr.ReplyHeader().Set("trace-id", traceId)
				}
			}

			return handler(ctx, req)
		}
	}
}

// meta middleware: 设置metadata 默认前缀
func MetaServer() middleware.Middleware {
	return metadata.Server(metadata.WithPropagatedPrefix(IstioPrefix))
}

// sql 注解里添加trace_id
type TraceIDCommenter struct{}

func (tr TraceIDCommenter) Tag(ctx context.Context) sqlcomment.Tags {
	fn := TraceID()
	traceId := fn(ctx)
	return sqlcomment.Tags{
		"trace_id": fmt.Sprintf("%+v", traceId),
	}
}

// UserID returns a userid valuer.
func UserID() log.Valuer {
	return func(ctx context.Context) interface{} {
		return GetUserID(ctx)
	}
}

// TenantID returns a tenantid valuer.
func TenantID() log.Valuer {
	return func(ctx context.Context) interface{} {
		return GetTenantID(ctx)
	}
}

// generateTraceID 生成一个随机的 TraceID
func generateTraceID() trace.TraceID {
	var traceID trace.TraceID
	_, err := rand.Read(traceID[:]) // 使用 crypto/rand 生成随机字节
	if err != nil {
		panic(fmt.Sprintf("Failed to generate TraceID: %v", err))
	}
	return traceID
}

// 生成带有trace_id的context
func NewTraceIDContext(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	traceID := generateTraceID()
	return context.WithValue(ctx, IstioTraceId, traceID.String())
}

func getTraceIDFromContext(ctx context.Context) string {
	traceID := ctx.Value(IstioTraceId)
	if traceID == nil {
		return ""
	}
	return traceID.(string)
}
