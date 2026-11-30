package server

import (
	"errors"
	"net/http"
	"strings"

	"gorm.io/gorm"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/llog"
	"jenken827.com/jenken827/money-tracker/internal/mcp"
)

// mcpRoute 注册 MCP 端点（在 vanguard 兜底路由之前，按最长前缀优先匹配）
func mcpRoute(mux *http.ServeMux) {
	srv := mcp.NewServer(mcp.LoadSettings())
	path := mcp.EndpointPath()
	handler := mcpAuth(srv)

	mux.Handle(path, handler)
	// 兼容带尾斜杠的客户端
	mux.Handle(path+"/", handler)
	llog.L().Infof("mcp endpoint registered at %s (write=%v)", path, srv.Settings().AllowWrite)
}

// mcpAuth MCP 的 Bearer 令牌校验。
//
// 不复用 ConnectRPC 的 AuthInterceptor：那条链只对注册过的 RPC 生效，
// 且 JWT 与 MCP 令牌是两套凭据（令牌可单独撤销、可限制读写域）。
func mcpAuth(srv *mcp.Server) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		plain := bearerToken(r)
		if plain == "" {
			mcp.WriteHTTPError(w, http.StatusUnauthorized, "缺少 Bearer 令牌")
			return
		}
		row, err := db.McpTokenGetByHash(db.HashMcpToken(plain))
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				llog.L().Errorf("mcp token lookup failed: %v", err)
			}
			mcp.WriteHTTPError(w, http.StatusUnauthorized, "令牌无效或已撤销")
			return
		}

		principal := &mcp.Principal{
			TokenID:    row.Id,
			UserID:     row.UserId,
			TokenName:  row.Name,
			AllowRead:  row.AllowRead,
			AllowWrite: row.AllowWrite,
		}
		db.McpTokenTouch(row.Id)
		srv.ServeHTTP(w, r.WithContext(mcp.WithPrincipal(r.Context(), principal)))
	})
}

// bearerToken 取 Authorization: Bearer <token>
func bearerToken(r *http.Request) string {
	value := strings.TrimSpace(r.Header.Get("Authorization"))
	if value == "" {
		return ""
	}
	token, ok := strings.CutPrefix(value, "Bearer ")
	if !ok {
		return ""
	}
	return strings.TrimSpace(token)
}
