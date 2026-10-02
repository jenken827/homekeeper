package middleware

import (
	"context"
	"errors"
	"strings"

	"connectrpc.com/connect"
	"jenken827.com/jenken827/money-tracker/globals"
	"jenken827.com/jenken827/money-tracker/internal/auth"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/llog"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"jenken827.com/jenken827/money-tracker/server/response"
	"gorm.io/gorm"
)

const tokenHeader = "Authorization"

// publicProcedures 无需登录即可访问的 RPC
var publicProcedures = map[string]struct{}{
	"/native.UserService/UserLogin": {},
}

// AuthInterceptor 鉴权中间件：校验自签 JWT 并把用户信息写入 context
func AuthInterceptor() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(
			ctx context.Context,
			req connect.AnyRequest,
		) (connect.AnyResponse, error) {

			if _, ok := publicProcedures[req.Spec().Procedure]; ok {
				return next(ctx, req)
			}

			accessToken := req.Header().Get(tokenHeader)
			if accessToken == "" {
				llog.L().Errorf("no token provided")
				return response.ErrResp(&models.Err{
					E: errors.New("no token provided"), C: native.RespCode_TOKEN_INVALID})

			}
			at, _ := strings.CutPrefix(accessToken, "Bearer ")
			claims, err := auth.ParseToken(at)
			if err != nil {
				llog.L().Errorf("token parse failed, err: %v", err)
				return response.ErrResp(&models.Err{
					E: errors.New("token parse failed"), C: native.RespCode_TOKEN_INVALID})
			}
			// 比对 token_version：改密码/重置密码后旧 token 立即失效
			version, verr := db.UserTokenVersion(claims.UserID)
			if verr != nil {
				if errors.Is(verr, gorm.ErrRecordNotFound) {
					llog.L().Errorf("token user not found: %d", claims.UserID)
					return response.ErrResp(&models.Err{
						E: errors.New("user not found"), C: native.RespCode_TOKEN_INVALID})
				}
				llog.L().Errorf("load token version failed: %v", verr)
				return response.ErrResp(&models.Err{
					E: errors.New("internal error"), C: native.RespCode_INTERNAL_ERROR})
			}
			if version != claims.Ver {
				llog.L().Errorf("token version mismatch, user: %d, token: %d, current: %d",
					claims.UserID, claims.Ver, version)
				return response.ErrResp(&models.Err{
					E: errors.New("token expired"), C: native.RespCode_TOKEN_INVALID})
			}

			llog.L().Infof("user info claims: user id: %d, user name: %s", claims.UserID, claims.Username)

			// Set user info to context
			ctx = context.WithValue(ctx, globals.ContextUserKey, claims)
			return next(ctx, req)
		}
	}
}
