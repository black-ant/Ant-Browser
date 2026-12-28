package mcpserver

import (
	"strings"
	"testing"

	"ant-chrome/backend/internal/launchcode"
)

func TestShortURL(t *testing.T) {
	long := strings.Repeat("a", 1500)
	tests := []struct{ name, raw, want string }{
		{"short stays", "https://example.com/a?b=1#c", "https://example.com/a?b=1#c"},
		{"long url with short params stays", "https://example.com/" + strings.Repeat("p/", 60) + "?a=1&b=2", "https://example.com/" + strings.Repeat("p/", 60) + "?a=1&b=2"},
		{"long query value", "https://example.com/authorize?client_id=x&state=" + long + "&scope=a%20b", "https://example.com/authorize?client_id=x&state=aaaaaaaaaaaaaaaa…(1500 chars)&scope=a%20b"},
		{"long fragment value", "https://example.com/cb#access_token=" + long + "&t=1", "https://example.com/cb#access_token=aaaaaaaaaaaaaaaa…(1500 chars)&t=1"},
		{"long value without key", "https://example.com/?" + long, "https://example.com/?aaaaaaaaaaaaaaaa…(1500 chars)"},
		{"data url", "data:text/html," + long, "data:text/html," + long[:485] + "…(1515 chars)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shortURL(tt.raw); got != tt.want {
				t.Errorf("shortURL = %q\nwant %q", got, tt.want)
			}
		})
	}
}

// 动作和快照里的地址截短，标签页列表给完整的。
func TestLongURLIsShortenedExceptInTabs(t *testing.T) {
	long := "https://example.com/cb?state=" + strings.Repeat("s", 900)
	call := func(tool, action string, args, result map[string]any) string {
		t.Helper()
		provider := &fakeProvider{pageResult: &launchcode.PageResult{
			ProfileID: "p1", OK: true,
			Steps: []launchcode.PageStepOutcome{{Action: action, OK: true, Result: result}},
		}}
		res := callPageTool(t, provider, tool, args)
		if res.IsError {
			t.Fatalf("%s failed: %v", tool, res.Content)
		}
		return renderContent(res)
	}

	click := call("ant_page_click", "click", map[string]any{"element": "#go"},
		map[string]any{"url": long})
	snapshot := call("ant_page_snapshot", "snapshot", map[string]any{}, map[string]any{"url": long, "elements": []any{}})
	for name, text := range map[string]string{"click": click, "snapshot": snapshot} {
		if strings.Contains(text, long) || !strings.Contains(text, "(900 chars)") {
			t.Errorf("%s should shorten the url, got %s", name, text)
		}
	}

	tabs := call("ant_page_tabs", "tabs", map[string]any{},
		map[string]any{"count": 1.0, "items": []any{map[string]any{"index": 0.0, "url": long}}})
	if !strings.Contains(tabs, long) {
		t.Errorf("tabs should keep the full url, got %s", tabs)
	}
}
