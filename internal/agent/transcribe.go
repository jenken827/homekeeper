package agent

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/providers"
)

// Transcribe 把语音转成文字。
//
// OpenAI 兼容服务走 /audio/transcriptions（whisper / SenseVoice / qwen-asr 等）；
// Gemini 直接把音频内联给聊天模型转写；Anthropic 目前不支持音频。
func Transcribe(ctx context.Context, cfg Config, audio []byte, mimeType, language string) (string, error) {
	cfg = cfg.normalized()
	if len(audio) == 0 {
		return "", fmt.Errorf("音频为空")
	}
	if mimeType == "" {
		mimeType = "audio/wav"
	}
	if language == "" {
		language = "zh"
	}

	httpClient := &http.Client{Timeout: 120 * time.Second}
	switch cfg.Protocol {
	case providers.ProtocolAnthropic:
		return "", fmt.Errorf("Anthropic 不支持语音转写，请换用 OpenAI 兼容或 Gemini 的模型")
	case providers.ProtocolGemini:
		return transcribeGemini(ctx, httpClient, cfg, audio, mimeType)
	default:
		return transcribeOpenAI(ctx, httpClient, cfg, audio, mimeType, language)
	}
}

// transcribeOpenAI OpenAI 兼容 /audio/transcriptions（multipart）
func transcribeOpenAI(ctx context.Context, httpClient *http.Client, cfg Config, audio []byte, mimeType, language string) (string, error) {
	model := strings.TrimSpace(cfg.ASRModel)
	if model == "" {
		model = "whisper-1"
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", audioFileName(mimeType))
	if err != nil {
		return "", err
	}
	if _, err := part.Write(audio); err != nil {
		return "", err
	}
	_ = writer.WriteField("model", model)
	_ = writer.WriteField("language", language)
	_ = writer.WriteField("response_format", "json")
	if err := writer.Close(); err != nil {
		return "", err
	}

	endpoint := strings.TrimRight(cfg.BaseURL, "/") + "/audio/transcriptions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	applyRequestHeaders(req, cfg)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用语音识别失败: %w", err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("语音识别返回 %d: %s", resp.StatusCode, truncate(string(payload), 300))
	}

	var parsed struct {
		Text  string `json:"text"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return "", fmt.Errorf("解析语音识别结果失败: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("语音识别报错: %s", parsed.Error.Message)
	}
	return strings.TrimSpace(parsed.Text), nil
}

// transcribeGemini 把音频内联给 Gemini 转写（复用聊天模型或 ASRModel）
func transcribeGemini(ctx context.Context, httpClient *http.Client, cfg Config, audio []byte, mimeType string) (string, error) {
	model := strings.TrimSpace(cfg.ASRModel)
	if model == "" {
		model = cfg.Model
	}
	body := map[string]any{
		"contents": []any{map[string]any{
			"role": "user",
			"parts": []any{
				map[string]any{"text": "请把这段音频逐字转写为文字，只输出转写结果，不要添加解释。"},
				map[string]any{"inlineData": map[string]any{
					"mimeType": mimeType,
					"data":     base64.StdEncoding.EncodeToString(audio),
				}},
			},
		}},
		"generationConfig": map[string]any{"temperature": 0},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	endpoint := strings.TrimRight(cfg.BaseURL, "/") + "/models/" + model + ":generateContent"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("x-goog-api-key", cfg.APIKey)
	}
	applyRequestHeaders(req, cfg)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用语音识别失败: %w", err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("语音识别返回 %d: %s", resp.StatusCode, truncate(string(payload), 300))
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return "", fmt.Errorf("解析语音识别结果失败: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("语音识别报错: %s", parsed.Error.Message)
	}
	if len(parsed.Candidates) == 0 {
		return "", fmt.Errorf("语音识别没有返回内容")
	}
	var parts []string
	for _, part := range parsed.Candidates[0].Content.Parts {
		if strings.TrimSpace(part.Text) != "" {
			parts = append(parts, strings.TrimSpace(part.Text))
		}
	}
	return strings.Join(parts, "\n"), nil
}

// audioFileName 按 MIME 猜一个文件名（部分服务按扩展名判断格式）
func audioFileName(mimeType string) string {
	switch {
	case strings.Contains(mimeType, "webm"):
		return "audio.webm"
	case strings.Contains(mimeType, "ogg"), strings.Contains(mimeType, "opus"):
		return "audio.ogg"
	case strings.Contains(mimeType, "m4a"), strings.Contains(mimeType, "mp4"), strings.Contains(mimeType, "aac"):
		return "audio.m4a"
	case strings.Contains(mimeType, "mpeg"), strings.Contains(mimeType, "mp3"):
		return "audio.mp3"
	default:
		return "audio.wav"
	}
}
