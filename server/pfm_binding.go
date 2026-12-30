package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/internal/auth"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/pfm"
)

func pfmBindingRoute(mux *http.ServeMux) {
	mux.HandleFunc("/api/pfm/binding/status", handlePfmBindingStatus)
	mux.HandleFunc("/api/pfm/binding/connect", handlePfmBindingConnect)
	mux.HandleFunc("/api/pfm/binding/disconnect", handlePfmBindingDisconnect)
}

// apiClaims 校验 API 请求的本地 JWT（Bearer），或回退到内置 Web Cookie。
func apiClaims(r *http.Request) (*auth.Claims, bool) {
	if h := strings.TrimSpace(r.Header.Get("Authorization")); h != "" {
		token, ok := strings.CutPrefix(h, "Bearer ")
		if !ok {
			return nil, false
		}
		claims, err := auth.ParseToken(token)
		if err != nil || claims.UserID == 0 {
			return nil, false
		}
		version, err := db.UserTokenVersion(claims.UserID)
		if err != nil || version != claims.Ver {
			return nil, false
		}
		return claims, true
	}
	return webClaims(r)
}

func handlePfmBindingStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := apiClaims(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	pfm.EnsurePolling(claims.UserID)
	writeJSON(w, pfm.BindingStatus(claims.UserID))
}

func handlePfmBindingConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "只接受 POST")
		return
	}
	claims, ok := apiClaims(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	var req struct {
		BaseURL string `json:"base_url"`
		Prefix  string `json:"prefix"`
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<10))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "请求体读取失败")
		return
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "请求体格式不对")
		return
	}
	connectURL, err := pfm.StartConnect(claims.UserID, req.BaseURL, req.Prefix)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, map[string]any{
		"connect_url": connectURL,
		"binding":     pfm.BindingStatus(claims.UserID),
	})
}

func handlePfmBindingDisconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "只接受 POST")
		return
	}
	claims, ok := apiClaims(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	if err := pfm.Disconnect(claims.UserID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 没有绑定也视为已断开，便于前端重复点击
			writeJSON(w, pfm.BindingStatus(claims.UserID))
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "断开 PFM 绑定失败")
		return
	}
	writeJSON(w, pfm.BindingStatus(claims.UserID))
}
