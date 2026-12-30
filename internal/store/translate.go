package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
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

	// Đánh số tiêu đề (bỏ trùng) để thiếu một dòng cũng không lệch các dòng khác.
	numbered := map[string]string{}
	seen := map[string]bool{}
	for _, t := range titles {
		if !seen[t] {
			seen[t] = true
			numbered[strconv.Itoa(len(numbered)+1)] = t
		}
	}
	input, err := json.Marshal(numbered)
	if err != nil {
		return nil, err
	}
	prompt := "Dịch từng tiêu đề tin hot Douyin trong đối tượng JSON sang tiếng Việt tự nhiên, ngắn gọn. " +
		"Với biệt danh người nổi tiếng hoặc tiếng lóng, dịch theo nghĩa thật, " +
		"ví dụ 浓眉 trong tin bóng rổ là Anthony Davis. " +
		"Trả về một đối tượng JSON giữ nguyên các khóa, mỗi giá trị là bản dịch."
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

	var out map[string]string
	if err := json.Unmarshal([]byte(data.Choices[0].Message.Content), &out); err != nil {
		return nil, fmt.Errorf("dịch lỗi: %w", err)
	}
	result := make(map[string]string, len(numbered))
	for id, t := range numbered {
		result[t] = strings.TrimSpace(out[id])
	}
	return result, nil
}
