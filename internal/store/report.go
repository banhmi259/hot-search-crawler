package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/solarhell/hot-search-crawler/internal/crawl"
)

// Phân loại theo từ khóa trong tiêu đề. Nhóm đứng trước được ưu tiên.
var categories = []struct {
	name     string
	keywords []string
}{
	{"🎮 Game/Anime", []string{"王者", "原神", "鸣潮", "火影", "动画", "游戏", "赛季", "鬼灭", "PEL"}},
	{"⚽ Thể thao", []string{"勇士", "湖人", "NBA", "CBA", "国足", "世界杯", "冠军", "比赛", "运动员", "联赛", "C罗", "梅西"}},
	{"📰 Thời sự", []string{"通报", "警方", "法院", "被判", "外交部", "国务院", "政府", "经济", "政策", "美国", "俄", "日本", "普京", "特朗普", "战争", "军事", "事故", "地震", "火灾"}},
	{"💻 Công nghệ", []string{"AI", "芯片", "手机", "华为", "苹果", "小米", "机器人", "航天"}},
	{"🎬 Giải trí", []string{"演唱会", "春晚", "综艺", "电视剧", "电影", "剧集", "明星", "歌手", "演员"}},
}

func classify(title string) string {
	for _, c := range categories {
		for _, k := range c.keywords {
			if strings.Contains(title, k) {
				return c.name
			}
		}
	}
	return "🔥 Trend/Khác"
}

const reportHeader = "| # | Loại | Tin | Dịch | Độ hot |\n|---:|---|---|---|---:|\n"

func reportRow(b *strings.Builder, rank int, title, url, hot string) {
	name := escapeTable(title)
	if url != "" {
		name = "[" + name + "](" + escapeURL(url) + ")"
	}
	fmt.Fprintf(b, "| %d | %s | %s | %s | %s |\n",
		rank, classify(title), name, escapeTable(translations[title]), hot)
}

func renderReport(snapshot crawl.Snapshot, summary Summary, loc *time.Location) string {
	var b strings.Builder
	fmt.Fprintf(&b, "> Cập nhật: **%s** (giờ Bắc Kinh)\n\n",
		snapshot.GeneratedAt.In(loc).Format("2006-01-02 15:04"))

	b.WriteString("## Bảng lúc quét\n\n" + reportHeader)
	for _, board := range snapshot.Boards {
		if board.Platform != "douyin" {
			continue
		}
		for _, it := range board.Items {
			reportRow(&b, it.Rank, it.Title, it.URL, formatHot(it.Hot))
		}
	}

	b.WriteString("\n## Độ hot cao nhất trong ngày\n\n" + reportHeader)
	for _, board := range summary.Boards {
		if board.Platform != "douyin" {
			continue
		}
		for i, it := range board.Items {
			if i >= readmeTopN {
				break
			}
			reportRow(&b, i+1, it.Title, it.URL, formatHot(it.Hot))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// WriteReport lưu data/<ngày>/<giờ>.md và cập nhật README.
func (s *Store) WriteReport(readme string, snapshot crawl.Snapshot, summary Summary) error {
	var titles []string
	for _, board := range snapshot.Boards {
		if board.Platform == "douyin" {
			for _, it := range board.Items {
				titles = append(titles, it.Title)
			}
		}
	}
	for _, board := range summary.Boards {
		if board.Platform == "douyin" {
			for i, it := range board.Items {
				if i < readmeTopN {
					titles = append(titles, it.Title)
				}
			}
		}
	}
	// Dịch lỗi thì vẫn ghi báo cáo, chỉ để trống cột Dịch.
	var err error
	if translations, err = translate(titles); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	report := renderReport(snapshot, summary, s.Location)

	local := snapshot.GeneratedAt.In(s.Location)
	path := filepath.Join(s.DataDir, local.Format(time.DateOnly), local.Format("15")+".md")
	if err := writeFileAtomic(path, []byte(report+"\n"), 0o644); err != nil {
		return err
	}

	content, err := os.ReadFile(readme)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	text := string(content)
	section := beginMarker + "\n" + report + "\n" + endMarker
	begin, end := strings.Index(text, beginMarker), strings.Index(text, endMarker)
	if begin >= 0 && end > begin {
		text = text[:begin] + section + text[end+len(endMarker):]
	} else {
		text += "\n" + section + "\n"
	}
	return writeFileAtomic(readme, []byte(text), 0o644)
}
