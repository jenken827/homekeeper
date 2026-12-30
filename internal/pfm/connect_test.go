package pfm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"jenken827.com/jenken827/homekeeper/globals"
	"jenken827.com/jenken827/homekeeper/internal/db"
)

func TestStartConnectAndPoll(t *testing.T) {
	if _, err := db.NewTestDB("pfm_connect_" + strings.ReplaceAll(t.Name(), "/", "_")); err != nil {
		t.Fatal(err)
	}
	globals.DataDir = t.TempDir()

	var mu sync.Mutex
	var requestID, pollSecret, prefix string
	approved := false
	mux := http.NewServeMux()
	mux.HandleFunc("/api/app-connect/request", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ClientID   string `json:"client_id"`
			RequestID  string `json:"request_id"`
			PollSecret string `json:"poll_secret"`
			Prefix     string `json:"prefix"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		requestID, pollSecret, prefix = req.RequestID, req.PollSecret, req.Prefix
		mu.Unlock()
		if req.ClientID != "homekeeper" {
			http.Error(w, `{"error":"bad client"}`, http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/app-connect/status", func(w http.ResponseWriter, r *http.Request) {
		var poll struct {
			RequestID  string `json:"request_id"`
			PollSecret string `json:"poll_secret"`
		}
		if err := json.NewDecoder(r.Body).Decode(&poll); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if poll.RequestID != requestID || poll.PollSecret != pollSecret {
			_, _ = w.Write([]byte(`{"status":"not_found"}`))
			return
		}
		if !approved {
			_, _ = w.Write([]byte(`{"status":"pending"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "approved", "token": "pfm_app_test", "credential_id": 7,
			"prefix": prefix, "pfm_user_id": "pfm-user-1", "pfm_username": "alice",
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	connectURL, err := StartConnect(1, srv.URL+"/", " homekeeper/test ")
	if err != nil {
		t.Fatalf("StartConnect: %v", err)
	}
	if !strings.Contains(connectURL, "/connect/homekeeper?request_id=") {
		t.Fatalf("connect URL = %q", connectURL)
	}
	b, err := db.PfmBindingGetByUser(1)
	if err != nil || b.Status != BindingPending || b.PendingPathPrefix != "homekeeper/test" {
		t.Fatalf("binding after start = %+v err=%v", b, err)
	}
	done, err := PollOnce(1)
	if err != nil || done {
		t.Fatalf("pending poll: done=%v err=%v", done, err)
	}
	mu.Lock()
	approved = true
	mu.Unlock()
	done, err = PollOnce(1)
	if err != nil || !done {
		t.Fatalf("approved poll: done=%v err=%v", done, err)
	}
	b, err = db.PfmBindingGetByUser(1)
	if err != nil {
		t.Fatal(err)
	}
	if b.Status != BindingConnected || b.BaseUrl != srv.URL || b.PathPrefix != "homekeeper/test" {
		t.Fatalf("binding after approve = %+v", b)
	}
	token, err := Open(b.CredentialCipher)
	if err != nil || token != "pfm_app_test" {
		t.Fatalf("stored credential = %q err=%v", token, err)
	}
	if b.ConnectRequestId != "" || b.ConnectSecretCipher != "" {
		t.Fatalf("pending fields not cleared: %+v", b)
	}
	if !EnabledFor("1") {
		t.Fatal("binding should be enabled after approval")
	}
	if got := BindingStatus(1); !got.Connected || got.Pending || got.PfmUsername != "alice" {
		t.Fatalf("status = %+v", got)
	}
}
