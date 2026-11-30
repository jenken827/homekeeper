package server

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/services"
)

//go:embed web/index.html
var inventoryPage []byte

// webRoute 一个只读的库存页（App 还没有库存界面，先用它顶上）
func webRoute(mux *http.ServeMux) {
	mux.HandleFunc("/web", serveInventoryPage)
	mux.HandleFunc("/web/", serveInventoryPage)
	mux.HandleFunc("/web/api/inventory", serveInventoryAPI)
}

func serveInventoryPage(w http.ResponseWriter, r *http.Request) {
	// 只服务这一页；/web/ 下的其它路径不该继承页面
	if r.URL.Path != "/web" && r.URL.Path != "/web/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(inventoryPage)
}

// inventoryView 页面用的扁平结构（不复用 proto：这是展示层，不是业务契约）
type inventoryView struct {
	Name          string  `json:"name"`
	Qty           float64 `json:"qty"`
	Unit          string  `json:"unit"`
	Location      string  `json:"location"`
	Category      string  `json:"category"`
	ExpiresAt     string  `json:"expires_at"`
	ExpiresInDays int     `json:"expires_in"`
}

type inventoryResponse struct {
	Items           []inventoryView `json:"items"`
	Expiring        []inventoryView `json:"expiring"`
	KnownLocations  []string        `json:"known_locations"`
	KnownCategories []string        `json:"known_categories"`
	GeneratedAt     string          `json:"generated_at"`
}

func serveInventoryAPI(w http.ResponseWriter, r *http.Request) {
	token := bearerToken(r)
	if token == "" {
		writeJSONError(w, http.StatusUnauthorized, "缺少 Bearer 令牌")
		return
	}
	row, err := db.McpTokenGetByHash(db.HashMcpToken(token))
	if err != nil {
		writeJSONError(w, http.StatusUnauthorized, "令牌无效或已撤销")
		return
	}
	userId := strconv.FormatUint(uint64(row.UserId), 10)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	rows, e := services.InventorySearch(ctx, userId, "", "", true)
	if e != nil {
		writeJSONError(w, http.StatusInternalServerError, e.E.Error())
		return
	}
	expiring, e := services.InventoryExpiring(ctx, userId, 7)
	if e != nil {
		writeJSONError(w, http.StatusInternalServerError, e.E.Error())
		return
	}
	locations, categories, _ := services.InventoryVocabulary(ctx, userId)

	resp := inventoryResponse{
		Items:           make([]inventoryView, 0, len(rows)),
		Expiring:        make([]inventoryView, 0, len(expiring)),
		KnownLocations:  locations,
		KnownCategories: categories,
		GeneratedAt:     time.Now().Format(time.RFC3339),
	}
	for _, row := range rows {
		resp.Items = append(resp.Items, inventoryView{
			Name: row.Name, Qty: row.Qty, Unit: row.BaseUnit,
			Location: row.Location, Category: row.CategoryPath,
			ExpiresAt: row.SoonestExpiry, ExpiresInDays: row.ExpiresInDays,
		})
	}
	for _, row := range expiring {
		resp.Expiring = append(resp.Expiring, inventoryView{
			Name: row.Name, Qty: row.Qty, Unit: row.BaseUnit,
			Location: row.Location, Category: row.CategoryPath,
			ExpiresAt: row.SoonestExpiry, ExpiresInDays: row.ExpiresInDays,
		})
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(resp)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
