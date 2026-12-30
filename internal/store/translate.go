package store

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Endpoint miễn phí, không chính thức của Google Translate.
var translateURL = "https://translate.googleapis.com/translate_a/single"

var translations map[string]string

// translate dịch mọi tiêu đề trong một request, mỗi tiêu đề một dòng.
func translate(titles []string) (map[string]string, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.PostForm(translateURL+"?client=gtx&sl=zh-CN&tl=vi&dt=t",
		url.Values{"q": {strings.Join(titles, "\n")}})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("dịch lỗi: HTTP %d", resp.StatusCode)
	}

	var data []any
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("dịch lỗi: phản hồi rỗng")
	}
	parts, _ := data[0].([]any)
	var out strings.Builder
	for _, p := range parts {
		if seg, ok := p.([]any); ok && len(seg) > 0 {
			s, _ := seg[0].(string)
			out.WriteString(s)
		}
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != len(titles) {
		return nil, fmt.Errorf("dịch lỗi: %d dòng, cần %d", len(lines), len(titles))
	}
	result := make(map[string]string, len(titles))
	for i, t := range titles {
		result[t] = strings.TrimSpace(lines[i])
	}
	return result, nil
}
