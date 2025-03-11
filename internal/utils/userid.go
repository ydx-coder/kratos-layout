package utils

import (
	"context"

	userutil "repo.sweet7.com/backend/goutil.git/userutil"
)

func GetUserID(ctx context.Context) string {
	return userutil.GetUserID(ctx)
}

func SetUserID(ctx context.Context, userID string) context.Context {
	return userutil.SetUserID(ctx, userID)
}

func GetTenantID(ctx context.Context) uint64 {
	// return userutil.GetUserID(ctx)
	// todo:
	return 1
}
