package api

import (
	"context"
	"strconv"

	"jenken827.com/jenken827/money-tracker/globals"
	"jenken827.com/jenken827/money-tracker/internal/auth"
)

// getUserId 从 context 中获取用户ID（十进制字符串，与各表 user_id 列保持一致）
func getUserId(ctx context.Context) string {
	claims, ok := ctx.Value(globals.ContextUserKey).(*auth.Claims)
	if !ok || claims == nil || claims.UserID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(claims.UserID), 10)
}
