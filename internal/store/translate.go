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

var translateURL = "https://api.deepseek.com/chat/completions"

var translations map[string]string

// translate dịch mọi tiêu đề bằng DeepSeek trong một request.
func translate(titles []string) (map[string]string, error) {
	key := os.Getenv("DEEPSEEK_API_KEY")
	if key == "" {
		return nil, errors.New("dịch lỗi: chưa có DEEPSEEK_API_KEY")
	}

	input, err := json.Marshal(titles)
	if err != nil {
		return nil, err
	}
	prompt := "Dịch từng tiêu đề tin hot Douyin trong mảng JSON sang tiếng Việt tự nhiên, ngắn gọn. " +
		"Với biệt danh người nổi tiếng hoặc tiếng lóng, dịch theo nghĩa thật, " +
		"ví dụ 浓眉 trong tin bóng rổ là Anthony Davis. " +
		`Trả về JSON dạng {"t": [...]}, cùng số phần tử và cùng thứ tự.`
	body, err := json.Marshal(map[string]any{
		"model": "deepseek-flash",
		"messages": []any{
			map[string]any{"role": "system", "content": prompt},
			map[string]any{"role": "user", "content": string(input)},
		},
		"response_format": map[string]any{"type": "json_object"},
		"thinking":        map[string]any{"type": "disabled"},
		"max_tokens":      8000,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, translateURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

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
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if len(data.Choices) == 0 {
		return nil, errors.New("dịch lỗi: phản hồi rỗng")
	}

	var out struct {
		T []string `json:"t"`
	}
	if err := json.Unmarshal([]byte(data.Choices[0].Message.Content), &out); err != nil {
		return nil, fmt.Errorf("dịch lỗi: %w", err)
	}
	lines := out.T
	if len(lines) != len(titles) {
		return nil, fmt.Errorf("dịch lỗi: %d dòng, cần %d", len(lines), len(titles))
	}
	result := make(map[string]string, len(titles))
	for i, t := range titles {
		result[t] = strings.TrimSpace(lines[i])
	}
	return result, nil
}
