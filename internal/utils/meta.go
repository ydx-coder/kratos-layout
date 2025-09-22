package utils

import (
	"context"

	"github.com/go-kratos/kratos/v2/metadata"
	"github.com/spf13/cast"
	userutil "github.com/julibits/goutil/userutil"
)

const (
	TENANT_ID_HEADER = "tenant-id"
)

func GetUserIDFromMeta(ctx context.Context) string {
	return userutil.GetUserID(ctx)
}

func GetTenantIDFromMeta(ctx context.Context) string {
	md, ok := metadata.FromServerContext(ctx)
	if !ok {
		return ""
	}
	tenantID := md.Get(TENANT_ID_HEADER)
	return cast.ToString(tenantID)
}
