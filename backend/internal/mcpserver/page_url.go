package mcpserver

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// 返回给模型的页面地址。
//
// OAuth 之类的页面，state 等参数动辄上千字符，每次操作都原样带回只会挤占上下文。
// 这里只截短过长的参数值，其余原样保留；完整地址由 ant_page_tabs 给出。

const (
	urlValueLimit = 80  // 单个参数值超过这个长度就截短
	urlValueKeep  = 16  // 截短后保留的开头
	urlTotalLimit = 500 // 截短参数后整条地址的上限（例如 data: 地址）
)

func shortURL(raw string) string {
	if len(raw) <= urlValueLimit {
		return raw
	}
	rest, fragment, hasFragment := strings.Cut(raw, "#")
	path, query, hasQuery := strings.Cut(rest, "?")

	out := path
	if hasQuery {
		out += "?" + shortURLParams(query)
	}
	if hasFragment {
		out += "#" + shortURLParams(fragment)
	}
	return clipURLPart(out, urlTotalLimit, urlTotalLimit)
}

func shortURLParams(text string) string {
	parts := strings.Split(text, "&")
	for i, part := range parts {
		if key, value, ok := strings.Cut(part, "="); ok {
			parts[i] = key + "=" + clipURLPart(value, urlValueLimit, urlValueKeep)
		} else {
			parts[i] = clipURLPart(part, urlValueLimit, urlValueKeep)
		}
	}
	return strings.Join(parts, "&")
}

// clipURLPart 把超过 limit 个字符的文本截成开头 keep 个，并注明原来的长度。
func clipURLPart(text string, limit, keep int) string {
	count := utf8.RuneCountInString(text)
	if count <= limit {
		return text
	}
	return fmt.Sprintf("%s…(%d chars)", string([]rune(text)[:keep]), count)
}

func shortURLs(items []string) []string {
	for i, item := range items {
		items[i] = shortURL(item)
	}
	return items
}
