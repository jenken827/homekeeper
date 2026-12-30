package server

import (
	"html"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"jenken827.com/jenken827/homekeeper/internal/auth"
	"jenken827.com/jenken827/homekeeper/internal/config"
	"jenken827.com/jenken827/homekeeper/internal/oidcflow"
	"jenken827.com/jenken827/homekeeper/internal/services"
)

var (
	oidcFlowOnce sync.Once
	oidcFlowInst *oidcflow.Flow
)

func getOIDCFlow() *oidcflow.Flow {
	oidcFlowOnce.Do(func() {
		cfg := config.GetConfig().Auth.OIDC
		if !cfg.Enabled {
			return
		}
		oidcFlowInst = oidcflow.New(oidcflow.Config{
			Issuer:       cfg.Issuer,
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       cfg.Scopes,
		})
	})
	return oidcFlowInst
}

func oidcRoute(mux *http.ServeMux) {
	// API 客户端（Flutter Web/移动端）使用的路径。
	mux.HandleFunc("/api/auth/oidc/start", handleOIDCStart)
	mux.HandleFunc("/api/auth/oidc/poll", handleOIDCPoll)
	// 保留旧路径，兼容已发布客户端与直接调用。
	mux.HandleFunc("/auth/oidc/start", handleOIDCStart)
	mux.HandleFunc("/auth/oidc/callback", handleOIDCCallback)
	mux.HandleFunc("/auth/oidc/poll", handleOIDCPoll)
	mux.HandleFunc("/auth/oidc/browser", handleOIDCBrowserStart)
	mux.HandleFunc("/api/auth/config", handleAuthConfig)
	mux.HandleFunc("/web/api/oidc/login", handleWebOIDCLogin)
}

func handleAuthConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"oidc_enabled":        auth.OIDCEnabled(),
		"local_login_enabled": auth.LocalLoginEnabled(),
	})
}

func handleOIDCStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "只接受 GET/POST")
		return
	}
	flow := getOIDCFlow()
	if flow == nil {
		writeJSONError(w, http.StatusNotFound, "未启用 Authentik 登录")
		return
	}
	loginID, authURL, err := flow.Start(r.Context(), "")
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, map[string]any{
		"login_id": loginID,
		"auth_url": authURL,
	})
}

func handleOIDCPoll(w http.ResponseWriter, r *http.Request) {
	flow := getOIDCFlow()
	if flow == nil {
		writeJSONError(w, http.StatusNotFound, "未启用 Authentik 登录")
		return
	}
	loginID := strings.TrimSpace(r.URL.Query().Get("login_id"))
	if loginID == "" {
		writeJSONError(w, http.StatusBadRequest, "缺少 login_id")
		return
	}
	writeJSON(w, flow.Poll(loginID))
}

func handleOIDCBrowserStart(w http.ResponseWriter, r *http.Request) {
	flow := getOIDCFlow()
	if flow == nil {
		http.Error(w, "未启用 Authentik 登录", http.StatusNotFound)
		return
	}
	next := r.URL.Query().Get("next")
	_, authURL, err := flow.Start(r.Context(), next)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	http.Redirect(w, r, authURL, http.StatusFound)
}

func handleWebOIDCLogin(w http.ResponseWriter, r *http.Request) {
	if !auth.OIDCEnabled() {
		http.Error(w, "未启用 Authentik 登录", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, "/auth/oidc/browser?next="+url.QueryEscape("/web/"), http.StatusFound)
}

func handleOIDCCallback(w http.ResponseWriter, r *http.Request) {
	flow := getOIDCFlow()
	if flow == nil {
		renderOIDCPage(w, http.StatusNotFound, "未启用 Authentik 登录", false)
		return
	}
	if r.Method != http.MethodGet {
		renderOIDCPage(w, http.StatusMethodNotAllowed, "回调只接受 GET", false)
		return
	}
	if e := r.URL.Query().Get("error"); e != "" {
		desc := r.URL.Query().Get("error_description")
		if desc != "" {
			e += ": " + desc
		}
		if state := strings.TrimSpace(r.URL.Query().Get("state")); state != "" {
			flow.FailState(state, "Authentik 登录失败: "+e)
		}
		renderOIDCPage(w, http.StatusBadRequest, "Authentik 登录失败", false)
		return
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	if code == "" || state == "" {
		renderOIDCPage(w, http.StatusBadRequest, "回调参数不完整", false)
		return
	}
	claims, loginID, next, err := flow.Callback(r.Context(), code, state)
	if err != nil {
		renderOIDCPage(w, http.StatusUnauthorized, err.Error(), false)
		return
	}
	token, expiresAt, user, me := services.OIDCLogin(r.Context(), claims)
	if me != nil {
		flow.Fail(loginID, me.E.Error())
		renderOIDCPage(w, http.StatusForbidden, me.E.Error(), false)
		return
	}
	if next != "" {
		setWebSessionCookie(w, r, token, expiresAt)
		flow.Cancel(loginID)
		http.Redirect(w, r, next, http.StatusFound)
		return
	}
	flow.Complete(loginID, token, expiresAt, strconv.FormatUint(uint64(*user.Id), 10), *user.Username)
	renderOIDCPage(w, http.StatusOK, "登录成功，请返回应用；如已打开应用，可关闭此页面。", true)
}

// renderOIDCPage 极简回调结果页，不输出任何 token。
func renderOIDCPage(w http.ResponseWriter, status int, message string, ok bool) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	title := "登录失败"
	color := "#c62828"
	if ok {
		title = "登录成功"
		color = "#2e7d32"
	}
	_, _ = w.Write([]byte(`<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>` +
		html.EscapeString(title) + `</title></head><body style="font-family:system-ui,sans-serif;padding:32px;text-align:center">` +
		`<h2 style="color:` + color + `">` + html.EscapeString(title) + `</h2><p>` + html.EscapeString(message) + `</p></body></html>`))
}
