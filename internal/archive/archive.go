// Package archive 把全部 AI 对话落库，并按会话分片导出 Markdown 到 WebDAV。
//
// WebDAV 负责「像文件系统一样存」，MCP 负责「给 AI 读/写单个文件」，两者不是一层：
// 自动同步走 WebDAV 更稳定，也不需要为批量写实现 MCP 会话。
package archive

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/config"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/llog"
	"jenken827.com/jenken827/money-tracker/internal/models"
)

const (
	manifestName    = "_sync.json"
	defaultChunk    = 50
	maxFetchPerSync = 1000
)

type manifest struct {
	Version   int                        `json:"version"`
	UpdatedAt string                     `json:"updated_at"`
	Sessions  map[string]sessionProgress `json:"sessions"`
}

type sessionProgress struct {
	LastID      uint64 `json:"last_id"`
	Part        int    `json:"part"`
	PartStartID uint64 `json:"part_start_id"`
}

var (
	notifyCh = make(chan string, 32)
	once     sync.Once
)

// Start 启动后台归档 worker。配置关闭时仍落库，只是不上传。
func Start() {
	cfg := currentConfig()
	if !cfg.Enabled || strings.TrimSpace(cfg.WebDAVURL) == "" {
		llog.L().Info("chat archive: webdav disabled, messages still stored in database")
		return
	}
	once.Do(func() {
		go worker()
		go func() {
			users, err := db.AiChatUserIDs()
			if err != nil {
				llog.L().WithError(err).Warn("chat archive: list users failed")
				return
			}
			for _, userID := range users {
				Notify(userID)
			}
		}()
	})
}

// Notify 标记某用户有新消息；重复通知会合并。
func Notify(userID string) {
	cfg := currentConfig()
	if !cfg.Enabled || strings.TrimSpace(cfg.WebDAVURL) == "" || userID == "" {
		return
	}
	select {
	case notifyCh <- userID:
	default:
		// worker 已经在忙，丢掉通知也能由下一轮/启动补传。
	}
}

// RecordUser 记录用户消息（图片只记数量，不落原图）。
func RecordUser(userID, sessionID, text string, imageCount int) {
	if userID == "" || sessionID == "" {
		return
	}
	content := text
	if imageCount > 0 {
		if strings.TrimSpace(content) != "" {
			content += "\n\n"
		}
		content += fmt.Sprintf("（含 %d 张图片，原图未归档）", imageCount)
	}
	if _, err := db.AiChatAppend(userID, sessionID, "user", content, "", "", false); err != nil {
		llog.L().WithError(err).Warn("chat archive: append user message failed")
	}
}

// RecordAssistant 记录模型回复或错误。
func RecordAssistant(userID, sessionID, text, stepsJSON, routeJSON string, isError bool) {
	if userID == "" || sessionID == "" {
		return
	}
	if _, err := db.AiChatAppend(userID, sessionID, "assistant", text, stepsJSON, routeJSON, isError); err != nil {
		llog.L().WithError(err).Warn("chat archive: append assistant message failed")
	}
}

func worker() {
	for userID := range notifyCh {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		if err := SyncUser(ctx, userID); err != nil {
			llog.L().WithError(err).WithField("user_id", userID).Warn("chat archive: sync failed")
		}
		cancel()
	}
}

// SyncUser 把某用户尚未归档的消息写入 WebDAV；可安全重复调用。
func SyncUser(ctx context.Context, userID string) error {
	return syncUser(ctx, userID, currentConfig())
}

// currentConfig 测试环境没有 config.Init 时返回零值，不能让归档失败拖垮对话。
func currentConfig() models.ChatArchive {
	c := config.GetConfig()
	if c == nil {
		return models.ChatArchive{}
	}
	return c.ChatArchive
}

func syncUser(ctx context.Context, userID string, cfg models.ChatArchive) error {
	if !cfg.Enabled || strings.TrimSpace(cfg.WebDAVURL) == "" {
		return nil
	}
	client := newWebDAVClient(cfg)
	userDir := joinPath(cfg.Folder, "u"+userID)

	m, err := loadManifest(ctx, client, userDir)
	if err != nil {
		return err
	}
	if m.Sessions == nil {
		m.Sessions = map[string]sessionProgress{}
	}

	sessions, err := db.AiChatSessions(userID)
	if err != nil {
		return err
	}
	changed := false
	for _, sessionID := range sessions {
		progress := m.Sessions[sessionID]
		if progress.Part <= 0 {
			progress.Part = 1
		}
		fromID := progress.PartStartID
		if fromID == 0 {
			fromID = progress.LastID + 1
		}
		rows, err := db.AiChatSessionMessages(userID, sessionID, fromID, maxFetchPerSync)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			continue
		}
		for len(rows) > 0 {
			take := cfg.ChunkMessages
			if take <= 0 {
				take = defaultChunk
			}
			if take > len(rows) {
				take = len(rows)
			}
			partRows := rows[:take]
			content := renderMarkdown(sessionID, progress.Part, partRows)
			filePath := joinPath(userDir, "session-"+safeName(sessionID),
				fmt.Sprintf("part-%03d.md", progress.Part))
			if err := client.put(ctx, filePath, []byte(content)); err != nil {
				return err
			}
			progress.LastID = partRows[len(partRows)-1].ID
			if take == cfgChunk(cfg) {
				progress.Part++
				progress.PartStartID = 0
				rows = rows[take:]
			} else {
				progress.PartStartID = partRows[0].ID
				rows = nil
			}
			changed = true
		}
		m.Sessions[sessionID] = progress
	}
	if !changed {
		return nil
	}
	m.Version = 1
	m.UpdatedAt = time.Now().Format(time.RFC3339)
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := client.put(ctx, joinPath(userDir, manifestName), raw); err != nil {
		return err
	}
	llog.L().WithField("user_id", userID).Info("chat archive: synced to webdav")
	return nil
}

func cfgChunk(cfg models.ChatArchive) int {
	if cfg.ChunkMessages > 0 {
		return cfg.ChunkMessages
	}
	return defaultChunk
}

func loadManifest(ctx context.Context, client *webdavClient, dir string) (*manifest, error) {
	raw, err := client.get(ctx, joinPath(dir, manifestName))
	if err != nil {
		return nil, err
	}
	m := &manifest{Sessions: map[string]sessionProgress{}}
	if len(raw) == 0 {
		return m, nil
	}
	if err := json.Unmarshal(raw, m); err != nil {
		// 损坏的进度文件不能阻止继续归档；从空进度重建会重复写，但不会丢数据。
		llog.L().WithError(err).Warn("chat archive: parse manifest failed, rebuilding")
		return &manifest{Sessions: map[string]sessionProgress{}}, nil
	}
	if m.Sessions == nil {
		m.Sessions = map[string]sessionProgress{}
	}
	return m, nil
}

// safeName 把 session ID 变成可读目录名；只保留字母数字与 -_。
func safeName(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return "default"
	}
	var b strings.Builder
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if out == "" {
		out = "default"
	}
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}

func joinPath(parts ...string) string {
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.Trim(part, "/")
		if part != "" {
			cleaned = append(cleaned, part)
		}
	}
	return strings.Join(cleaned, "/")
}
