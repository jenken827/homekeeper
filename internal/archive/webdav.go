package archive

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/models"
)

type webdavClient struct {
	base     string
	username string
	password string
	http     *http.Client
}

func newWebDAVClient(cfg models.ChatArchive) *webdavClient {
	return &webdavClient{
		base:     strings.TrimRight(strings.TrimSpace(cfg.WebDAVURL), "/"),
		username: cfg.Username,
		password: cfg.Password,
		http:     &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *webdavClient) endpoint(path string) string {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	escaped := make([]string, 0, len(segments))
	for _, segment := range segments {
		if segment == "" {
			continue
		}
		escaped = append(escaped, url.PathEscape(segment))
	}
	return c.base + "/" + strings.Join(escaped, "/")
}

func (c *webdavClient) request(ctx context.Context, method, path string, body []byte, contentType string) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint(path), reader)
	if err != nil {
		return nil, err
	}
	if c.username != "" || c.password != "" {
		req.SetBasicAuth(c.username, c.password)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("User-Agent", "money-tracker/1.0")
	return c.http.Do(req)
}

func (c *webdavClient) ensureDirs(ctx context.Context, path string) error {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	// 最后一段是文件名，不建目录
	if len(parts) <= 1 {
		return nil
	}
	for i := 1; i < len(parts); i++ {
		dir := strings.Join(parts[:i], "/")
		resp, err := c.request(ctx, "MKCOL", dir, nil, "")
		if err != nil {
			return err
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusCreated &&
			resp.StatusCode != http.StatusMethodNotAllowed &&
			resp.StatusCode != http.StatusOK {
			return fmt.Errorf("webdav MKCOL %s: %s", dir, resp.Status)
		}
	}
	return nil
}

func (c *webdavClient) put(ctx context.Context, path string, body []byte) error {
	if err := c.ensureDirs(ctx, path); err != nil {
		return err
	}
	resp, err := c.request(ctx, http.MethodPut, path, body, "text/markdown; charset=utf-8")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated &&
		resp.StatusCode != http.StatusNoContent &&
		resp.StatusCode != http.StatusOK {
		payload, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("webdav PUT %s: %s %s", path, resp.Status, strings.TrimSpace(string(payload)))
	}
	return nil
}

func (c *webdavClient) get(ctx context.Context, path string) ([]byte, error) {
	resp, err := c.request(ctx, http.MethodGet, path, nil, "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("webdav GET %s: %s", path, resp.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	return raw, nil
}
