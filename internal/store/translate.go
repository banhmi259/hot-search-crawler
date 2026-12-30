package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

var translateURL = "https://generativelanguage.googleapis.com/v1beta/models/gemini-3.5-flash-lite:generateContent"

var translations map[string]string

// translate dịch mọi tiêu đề bằng Gemini trong một request.
func translate(titles []string) (map[string]string, error) {
	key := os.Getenv("GEMINI_API_KEY")
	if key == "" {
		return nil, errors.New("dịch lỗi: chưa có GEMINI_API_KEY")
	}

	input, err := json.Marshal(titles)
	if err != nil {
		return nil, err
	}
	prompt := "Dịch từng tiêu đề tin hot Douyin trong mảng JSON sau sang tiếng Việt tự nhiên, ngắn gọn. " +
		"Trả về đúng một mảng JSON các chuỗi, cùng số phần tử và cùng thứ tự.\n" + string(input)
	body, err := json.Marshal(map[string]any{
		"contents":         []any{map[string]any{"parts": []any{map[string]any{"text": prompt}}}},
		"generationConfig": map[string]any{"responseMimeType": "application/json"},
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, translateURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", key)

	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var e map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&e)
		return nil, fmt.Errorf("dịch lỗi: HTTP %d: %v", resp.StatusCode, e["error"])
	}

	var data struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if len(data.Candidates) == 0 {
		return nil, errors.New("dịch lỗi: phản hồi rỗng")
	}
	var text strings.Builder
	for _, p := range data.Candidates[0].Content.Parts {
		text.WriteString(p.Text)
	}

	var lines []string
	if err := json.Unmarshal([]byte(text.String()), &lines); err != nil {
		return nil, fmt.Errorf("dịch lỗi: %w", err)
	}
	if len(lines) != len(titles) {
		return nil, fmt.Errorf("dịch lỗi: %d dòng, cần %d", len(lines), len(titles))
	}
	result := make(map[string]string, len(titles))
	for i, t := range titles {
		result[t] = strings.TrimSpace(lines[i])
	}
	return result, nil
}