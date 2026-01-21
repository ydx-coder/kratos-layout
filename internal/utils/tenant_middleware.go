package utils

import (
	"context"

	ec "github.com/julibits/kratos-layout/internal/gen/errcodes"

	"github.com/go-kratos/kratos/v2/transport"
	trangrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
	meta "github.com/julibits/goutil/metautil"
)

const (
	TenantIDHeader = meta.TenantIDHeader
)

// checkTenantID 检查请求中是否包含 x-tenant-id
// 如果没有则返回 400 错误
func checkTenantID(ctx context.Context) error {
	tenantID := ""

	if tr, ok := transport.FromServerContext(ctx); ok {
		switch tpKind := tr.Kind(); tpKind {
		case transport.KindHTTP:
			tpHttp := tr.(*http.Transport)
			tenantID = tpHttp.RequestHeader().Get(TenantIDHeader)
		case transport.KindGRPC:
			tpGRPC := tr.(*trangrpc.Transport)
			tenantID = tpGRPC.RequestHeader().Get(TenantIDHeader)
		}
	}

	if tenantID == "" {
		return ec.ErrorBadRequestf("missing required header: %s", TenantIDHeader)
	}

	return nil
}
