package api

import (
	"context"

	"github.com/casdoor/casdoor-go-sdk/casdoorsdk"
	"jenken827.com/jenken827/money-tracker/globals"
)

// getUserId 从 context 中获取用户ID
func getUserId(ctx context.Context) string {
	claims, ok := ctx.Value(globals.ContextUserKey).(*casdoorsdk.Claims)
	if !ok || claims == nil {
		return ""
	}
	return claims.User.Id
}
