package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"jenken827.com/jenken827/homekeeper/globals"
	"jenken827.com/jenken827/homekeeper/internal/config"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/pfm"
)

// fakePfm 一个最小可用的 PFM 替身：只实现 SDK 用到的四个接口
type fakePfm struct {
	mu       sync.Mutex
	srv      *httptest.Server
	token    string
	failUp   bool // 上传返回 500（模拟 PFM 不可用）
	uploads  int
	content  []byte
	thumb    []byte
	fileID   string
	lastName string
	authOK   bool
}

func newFakePfm(t *testing.T, token string, content, thumb []byte) *fakePfm {
	t.Helper()
	f := &fakePfm{token: token, content: content, thumb: thumb, fileID: "pfm-file-1"}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/app/dir/ensure", func(w http.ResponseWriter, r *http.Request) {
		f.checkAuth(r)
		writeEnvelope(w, map[string]any{"@type": "type.googleapis.com/native.AppEnsureDirResp", "folderId": "pfm-dir-1"})
	})
	mux.HandleFunc("/api/app/upload/small", func(w http.ResponseWriter, r *http.Request) {
		f.checkAuth(r)
		var req struct {
			Name string `json:"name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		f.mu.Lock()
		f.lastName = req.Name
		if f.failUp {
			f.mu.Unlock()
			http.Error(w, `{"code":"INTERNAL","message":"boom"}`, http.StatusInternalServerError)
			return
		}
		f.uploads++
		f.mu.Unlock()
		writeEnvelope(w, map[string]any{"@type": "type.googleapis.com/native.AppUploadSmallResp", "fileId": f.fileID, "size": fmt.Sprintf("%d", len(content)), "exists": false})
	})
	mux.HandleFunc("/api/app/file/content", func(w http.ResponseWriter, r *http.Request) {
		f.checkAuth(r)
		if r.URL.Query().Get("thumb") != "" {
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write(f.thumb)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(f.content)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakePfm) checkAuth(r *http.Request) {
	if r.Header.Get("Authorization") == "Bearer "+f.token {
		f.authOK = true
	}
}

func (f *fakePfm) setFail(v bool) {
	f.mu.Lock()
	f.failUp = v
	f.mu.Unlock()
}

func (f *fakePfm) uploadCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.uploads
}

// writeEnvelope 按 PFM 的真实形态回包：BaseResp 信封 + proto3 Any
func writeEnvelope(w http.ResponseWriter, data map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"code": "SUCCESS", "message": "success", "data": data})
}

// setupPfmConfig 把 pfm 配置指向替身（用户名为测试用户的 u<id>）
func setupPfmConfig(t *testing.T, baseURL, mode string, users map[string]string) {
	t.Helper()
	var sb strings.Builder
	sb.WriteString("pfm:\n  enabled: true\n")
	fmt.Fprintf(&sb, "  base_url: %q\n", baseURL)
	fmt.Fprintf(&sb, "  mode: %q\n", mode)
	sb.WriteString("  path_prefix: homekeeper\n")
	sb.WriteString("  timeout_seconds: 5\n")
	if len(users) > 0 {
		sb.WriteString("  users:\n")
		for name, token := range users {
			fmt.Fprintf(&sb, "    %s: %q\n", name, token)
		}
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(sb.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	globals.ConfigPath = path
	config.Init()
	t.Cleanup(func() {
		// 清空绑定，别让后面的用例误走 PFM
		reset := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(reset, []byte("pfm:\n  enabled: false\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		globals.ConfigPath = reset
		config.Init()
	})
}

// TestAttachmentSaveStoresToPfm 配了凭据后：字节进 PFM，本地不落盘，读回走 PFM
func TestAttachmentSaveStoresToPfm(t *testing.T) {
	ctx := setupAttachmentTest(t)
	data := testPNG(t)
	fake := newFakePfm(t, "pfm_app_test", data, []byte("thumb-bytes"))
	setupPfmConfig(t, fake.srv.URL, "auto", map[string]string{"u1": "pfm_app_test"})

	id, e := AttachmentSave(ctx, testUser, data, "image/png", "chat")
	if e != nil {
		t.Fatalf("save: %v", e)
	}
	row, err := db.AttachmentGetById(id, testUser)
	if err != nil {
		t.Fatal(err)
	}
	if derefStr(row.PfmState) != pfm.StateStored {
		t.Fatalf("state = %q, want stored", derefStr(row.PfmState))
	}
	if derefStr(row.PfmFileId) != fake.fileID {
		t.Fatalf("file_id = %q, want %q", derefStr(row.PfmFileId), fake.fileID)
	}
	if derefStr(row.StoragePath) != "" {
		t.Fatalf("存 PFM 时不该再落本地：%q", derefStr(row.StoragePath))
	}
	if derefStr(row.PfmBlake3) == "" {
		t.Fatal("缺少 blake3 指纹")
	}
	if !fake.authOK {
		t.Fatal("PFM 请求没带 Authorization")
	}
	if got := fake.uploadCount(); got != 1 {
		t.Fatalf("uploads = %d, want 1", got)
	}
	// 名字应当由内容 hash 派生（重试幂等）
	if fake.lastName == "" || !strings.HasSuffix(fake.lastName, ".png") {
		t.Fatalf("PFM 文件名 = %q, want <hash>.png", fake.lastName)
	}

	loaded, mime, e := AttachmentLoad(ctx, testUser, id, false)
	if e != nil {
		t.Fatalf("load: %v", e)
	}
	if string(loaded) != string(data) || mime != "image/png" {
		t.Fatalf("原图读回不一致：mime=%s len=%d", mime, len(loaded))
	}
	thumb, mime, e := AttachmentLoad(ctx, testUser, id, true)
	if e != nil {
		t.Fatalf("load thumb: %v", e)
	}
	if string(thumb) != "thumb-bytes" || mime != "image/jpeg" {
		t.Fatalf("缩略图读回不一致：mime=%s", mime)
	}
}

// TestAttachmentSaveFallsBackToLocal PFM 挂了：auto 模式保住上传、标 pending，之后能自愈
func TestAttachmentSaveFallsBackToLocal(t *testing.T) {
	ctx := setupAttachmentTest(t)
	data := testPNG(t)
	fake := newFakePfm(t, "pfm_app_test", data, []byte("thumb-bytes"))
	setupPfmConfig(t, fake.srv.URL, "auto", map[string]string{"u1": "pfm_app_test"})
	fake.setFail(true)

	id, e := AttachmentSave(ctx, testUser, data, "image/png", "chat")
	if e != nil {
		t.Fatalf("auto 模式不该失败: %v", e)
	}
	row, err := db.AttachmentGetById(id, testUser)
	if err != nil {
		t.Fatal(err)
	}
	if derefStr(row.PfmState) != pfm.StatePending {
		t.Fatalf("state = %q, want pending", derefStr(row.PfmState))
	}
	rel := derefStr(row.StoragePath)
	if rel == "" {
		t.Fatal("pending 时必须有本地副本")
	}
	if _, err := os.Stat(filepath.Join(globals.DataDir, rel)); err != nil {
		t.Fatalf("本地副本不存在: %v", err)
	}
	// 本地仍然可读（PFM 不可用时不能让用户看到破图）
	if _, _, e := AttachmentLoad(ctx, testUser, id, false); e != nil {
		t.Fatalf("load pending: %v", e)
	}

	// PFM 恢复 → 补传回填指针
	fake.setFail(false)
	syncAttachmentToPfm(row)
	row, err = db.AttachmentGetById(id, testUser)
	if err != nil {
		t.Fatal(err)
	}
	if derefStr(row.PfmState) != pfm.StateStored || derefStr(row.PfmFileId) == "" {
		t.Fatalf("补传后 state=%q file_id=%q", derefStr(row.PfmState), derefStr(row.PfmFileId))
	}
}

// TestAttachmentSaveRequireModeFails require 模式不静默降级
func TestAttachmentSaveRequireModeFails(t *testing.T) {
	ctx := setupAttachmentTest(t)
	data := testPNG(t)
	fake := newFakePfm(t, "pfm_app_test", data, []byte("thumb-bytes"))
	setupPfmConfig(t, fake.srv.URL, "require", map[string]string{"u1": "pfm_app_test"})
	fake.setFail(true)

	if _, e := AttachmentSave(ctx, testUser, data, "image/png", "chat"); e == nil {
		t.Fatal("require 模式下上传失败必须报错")
	}
}

// TestAttachmentSaveLocalWhenDisabled 没配凭据的用户继续走本地（升级行为不变）
func TestAttachmentSaveLocalWhenDisabled(t *testing.T) {
	ctx := setupAttachmentTest(t)
	data := testPNG(t)
	setupPfmConfig(t, "http://127.0.0.1:1", "auto", nil)

	id, e := AttachmentSave(ctx, testUser, data, "image/png", "upload")
	if e != nil {
		t.Fatalf("save: %v", e)
	}
	row, err := db.AttachmentGetById(id, testUser)
	if err != nil {
		t.Fatal(err)
	}
	if derefStr(row.PfmState) != pfm.StateLocal {
		t.Fatalf("state = %q, want local", derefStr(row.PfmState))
	}
	if derefStr(row.StoragePath) == "" {
		t.Fatal("没配 PFM 时应当落本地")
	}
	if _, _, e := AttachmentLoad(ctx, testUser, id, false); e != nil {
		t.Fatalf("load: %v", e)
	}
}

// TestAttachmentMigrateToPfm 存量迁移：先落本地 → 迁到 PFM → 清本地副本 → 重跑幂等
func TestAttachmentMigrateToPfm(t *testing.T) {
	ctx := setupAttachmentTest(t)
	first := testPNG(t)
	second := makeTestPNG(t, 3, 3)
	id1, e := AttachmentSave(ctx, testUser, first, "image/png", "upload")
	if e != nil {
		t.Fatalf("save 1: %v", e)
	}
	id2, e := AttachmentSave(ctx, testUser, second, "image/png", "upload")
	if e != nil {
		t.Fatalf("save 2: %v", e)
	}

	fake := newFakePfm(t, "pfm_app_test", first, []byte("thumb"))
	setupPfmConfig(t, fake.srv.URL, "auto", map[string]string{"u1": "pfm_app_test"})

	// dry-run 只数不改
	stats, err := AttachmentMigrateToPfm(ctx, testUser, 0, true, true)
	if err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	if stats.Scanned != 2 || stats.Uploaded != 0 {
		t.Fatalf("dry-run stats = %+v", stats)
	}
	row, _ := db.AttachmentGetById(id1, testUser)
	if derefStr(row.PfmState) != pfm.StateLocal {
		t.Fatalf("dry-run 不该改数据：%q", derefStr(row.PfmState))
	}

	stats, err = AttachmentMigrateToPfm(ctx, testUser, 0, true, false)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if stats.Scanned != 2 || stats.Uploaded != 2 || stats.Purged != 2 || stats.Failed != 0 {
		t.Fatalf("migrate stats = %+v", stats)
	}
	for _, id := range []uint32{id1, id2} {
		row, err := db.AttachmentGetById(id, testUser)
		if err != nil {
			t.Fatal(err)
		}
		if derefStr(row.PfmState) != pfm.StateStored || derefStr(row.PfmFileId) == "" {
			t.Fatalf("id=%d 迁移后 state=%q file_id=%q", id, derefStr(row.PfmState), derefStr(row.PfmFileId))
		}
		if derefStr(row.StoragePath) != "" {
			t.Fatalf("id=%d 本地指针应当已清空：%q", id, derefStr(row.StoragePath))
		}
	}
	// 重跑：没有待迁移的行
	stats, err = AttachmentMigrateToPfm(ctx, testUser, 0, true, false)
	if err != nil {
		t.Fatalf("rerun: %v", err)
	}
	if stats.Scanned != 0 {
		t.Fatalf("重跑不该再扫到行：%+v", stats)
	}
}
