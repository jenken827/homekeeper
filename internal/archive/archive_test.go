package archive

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/models"
)

type fakeWebDAV struct {
	mu    sync.Mutex
	files map[string][]byte
}

func (f *fakeWebDAV) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		path := strings.TrimPrefix(r.URL.Path, "/dav")
		switch r.Method {
		case "MKCOL":
			w.WriteHeader(http.StatusCreated)
		case http.MethodPut:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read body: %v", err)
				return
			}
			f.files[path] = body
			w.WriteHeader(http.StatusCreated)
		case http.MethodGet:
			body, ok := f.files[path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write(body)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}
}

func TestSyncUserChunksAndTracksProgress(t *testing.T) {
	if _, err := db.NewTestDB(fmt.Sprintf("archive_%s", t.Name())); err != nil {
		t.Fatalf("new test db: %v", err)
	}
	fake := &fakeWebDAV{files: map[string][]byte{}}
	server := httptest.NewServer(fake.handler(t))
	defer server.Close()

	cfg := models.ChatArchive{
		Enabled:       true,
		WebDAVURL:     server.URL + "/dav",
		Folder:        "chat",
		ChunkMessages: 2,
	}
	for i := 1; i <= 3; i++ {
		if _, err := db.AiChatAppend("1", "session-1", "user", fmt.Sprintf("消息%d", i), "", "", false); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	if err := syncUser(context.Background(), "1", cfg); err != nil {
		t.Fatalf("sync: %v", err)
	}

	part1 := string(fake.files["/chat/u1/session-session-1/part-001.md"])
	if !strings.Contains(part1, "消息1") || !strings.Contains(part1, "消息2") {
		t.Fatalf("part1 missing messages: %q", part1)
	}
	part2 := string(fake.files["/chat/u1/session-session-1/part-002.md"])
	if !strings.Contains(part2, "消息3") {
		t.Fatalf("part2 missing message 3: %q", part2)
	}

	var m manifest
	if err := json.Unmarshal(fake.files["/chat/u1/_sync.json"], &m); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	prog := m.Sessions["session-1"]
	if prog.LastID != 3 || prog.Part != 2 || prog.PartStartID != 3 {
		t.Fatalf("progress = %+v", prog)
	}

	if _, err := db.AiChatAppend("1", "session-1", "assistant", "消息4", "", "", false); err != nil {
		t.Fatalf("append 4: %v", err)
	}
	if err := syncUser(context.Background(), "1", cfg); err != nil {
		t.Fatalf("sync 2: %v", err)
	}
	part2 = string(fake.files["/chat/u1/session-session-1/part-002.md"])
	if !strings.Contains(part2, "消息3") || !strings.Contains(part2, "消息4") {
		t.Fatalf("part2 not rewritten: %q", part2)
	}
	if err := json.Unmarshal(fake.files["/chat/u1/_sync.json"], &m); err != nil {
		t.Fatalf("manifest 2: %v", err)
	}
	prog = m.Sessions["session-1"]
	if prog.LastID != 4 || prog.Part != 3 || prog.PartStartID != 0 {
		t.Fatalf("progress 2 = %+v", prog)
	}
}
