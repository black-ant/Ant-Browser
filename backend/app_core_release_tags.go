package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"sort"
	"strings"
	"time"

	"ant-chrome/backend/internal/browser"
)

// CoreDownloadChannel 内核下载渠道（GitHub Releases 源）。
type CoreDownloadChannel struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ReleasesURL string `json:"releasesUrl"`
	Repo        string `json:"repo"`
	IsDefault   bool   `json:"isDefault"`
}

// CoreReleaseTag 渠道下的一个版本及其匹配当前平台的下载地址。
type CoreReleaseTag struct {
	Tag             string `json:"tag"`
	Name            string `json:"name"`
	AssetName       string `json:"assetName"`
	DownloadURL     string `json:"downloadUrl"`
	ReleasesURL     string `json:"releasesUrl"`
	PublishedAt     string `json:"publishedAt"`
	Prerelease      bool   `json:"prerelease"`
	NamePlaceholder string `json:"namePlaceholder"`
}

// CoreReleaseTagsResult 扫描渠道 tag 的结果。
type CoreReleaseTagsResult struct {
	Channel     string           `json:"channel"`
	Repo        string           `json:"repo"`
	TargetLabel string           `json:"targetLabel"`
	Tags        []CoreReleaseTag `json:"tags"`
}

const defaultCoreDownloadChannelRepo = "adryfish/fingerprint-chromium"

// BrowserCoreDownloadChannels 返回预设的内核下载渠道；默认渠道为 adryfish/fingerprint-chromium。
func (a *App) BrowserCoreDownloadChannels() []CoreDownloadChannel {
	return []CoreDownloadChannel{
		{
			ID:          "fingerprint-chromium",
			Name:        "Fingerprint Chromium (adryfish)",
			ReleasesURL: "https://github.com/" + defaultCoreDownloadChannelRepo + "/releases",
			Repo:        defaultCoreDownloadChannelRepo,
			IsDefault:   true,
		},
	}
}

type coreReleaseAPIAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type coreReleaseAPIEntry struct {
	TagName     string                `json:"tag_name"`
	Name        string                `json:"name"`
	HTMLURL     string                `json:"html_url"`
	Prerelease  bool                  `json:"prerelease"`
	PublishedAt string                `json:"published_at"`
	Assets      []coreReleaseAPIAsset `json:"assets"`
}

// parseGitHubRepoFromChannelURL 从渠道地址解析出 owner/repo。
// 支持 https://github.com/owner/repo/releases、https://github.com/owner/repo、owner/repo。
func parseGitHubRepoFromChannelURL(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return "", fmt.Errorf("渠道地址不能为空")
	}
	if !strings.Contains(text, "://") {
		text = "https://github.com/" + text
	}
	parsed, err := url.Parse(text)
	if err != nil || parsed.Host == "" {
		return "", fmt.Errorf("渠道地址格式不正确: %s", raw)
	}
	host := strings.ToLower(parsed.Hostname())
	if host != "github.com" && host != "www.github.com" {
		return "", fmt.Errorf("仅支持 GitHub Releases 渠道，当前主机: %s", parsed.Host)
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) < 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return "", fmt.Errorf("无法从渠道地址解析 owner/repo: %s", raw)
	}
	owner := strings.TrimSpace(parts[0])
	repo := strings.TrimSpace(strings.TrimSuffix(parts[1], ".git"))
	if owner == "" || repo == "" {
		return "", fmt.Errorf("无法从渠道地址解析 owner/repo: %s", raw)
	}
	return owner + "/" + repo, nil
}

// coreReleaseDownloadHTTPClient 构造扫描 tag 用的 HTTP 客户端，遵循内核下载同一代理链路与连接栈规则。
func (a *App) coreReleaseDownloadHTTPClient(proxyConfig string) (*http.Client, string, error) {
	proxyConfig = strings.TrimSpace(proxyConfig)
	if proxyConfig == "__system__" {
		sysProxy, err := browser.SystemProxy()
		if err == nil && sysProxy != "" {
			if parsed, pErr := url.Parse(sysProxy); pErr == nil {
				return &http.Client{
					Timeout:   20 * time.Second,
					Transport: &http.Transport{Proxy: http.ProxyURL(parsed)},
				}, "系统代理", nil
			}
		}
		return &http.Client{
			Timeout:   20 * time.Second,
			Transport: &http.Transport{Proxy: http.ProxyFromEnvironment},
		}, "系统代理(环境变量)", nil
	}
	if proxyConfig == "" || proxyConfig == "__direct__" || strings.EqualFold(proxyConfig, "direct://") {
		return &http.Client{Timeout: 20 * time.Second, Transport: proxyCoreDirectTransport()}, "直连", nil
	}
	return a.unifiedProxyCoreHTTPClientForProxyID(20*time.Second, proxyConfig, "")
}

var coreArchiveSuffixes = []string{".zip", ".tar.xz", ".txz", ".tar.gz", ".tgz", ".tar.bz2", ".tbz2", ".tar"}

func coreTargetLabel() (string, string, string) {
	goos := runtime.GOOS
	goarch := runtime.GOARCH
	platformLabel := map[string]string{"windows": "Windows", "linux": "Linux", "darwin": "macOS"}[goos]
	if platformLabel == "" {
		platformLabel = goos
	}
	return goos, goarch, platformLabel + " / " + goarch
}

func coreAssetMatchesTarget(name string, goos string, goarch string) bool {
	lower := strings.ToLower(name)
	if lower == "" {
		return false
	}
	matchedSuffix := false
	for _, suffix := range coreArchiveSuffixes {
		if strings.HasSuffix(lower, suffix) {
			matchedSuffix = true
			break
		}
	}
	if !matchedSuffix {
		return false
	}
	hasArch := func(tokens ...string) bool {
		for _, t := range tokens {
			if strings.Contains(lower, t) {
				return true
			}
		}
		return false
	}
	switch goos {
	case "windows":
		if !strings.Contains(lower, "windows") {
			return false
		}
		if goarch == "amd64" {
			return hasArch("amd64", "x64", "x86_64")
		}
		if goarch == "arm64" {
			return hasArch("arm64", "aarch64")
		}
		return false
	case "linux":
		if !strings.Contains(lower, "linux") {
			return false
		}
		if goarch == "amd64" {
			return hasArch("amd64", "x64", "x86_64")
		}
		if goarch == "arm64" {
			return hasArch("arm64", "aarch64")
		}
		return false
	case "darwin":
		if !hasArch("macos", "darwin", "mac") {
			return false
		}
		if goarch == "amd64" && hasArch("arm64", "aarch64") {
			return false
		}
		if goarch == "arm64" && hasArch("amd64", "x64", "x86_64") {
			return false
		}
		return true
	default:
		return false
	}
}

func pickCoreReleaseAsset(assets []coreReleaseAPIAsset, goos string, goarch string) coreReleaseAPIAsset {
	bestScore := -1
	var best coreReleaseAPIAsset
	for _, asset := range assets {
		if !coreAssetMatchesTarget(asset.Name, goos, goarch) || strings.TrimSpace(asset.BrowserDownloadURL) == "" {
			continue
		}
		lower := strings.ToLower(asset.Name)
		score := 100
		if goos == "windows" && strings.HasSuffix(lower, ".zip") {
			score += 20
		}
		if goos == "linux" && strings.HasSuffix(lower, ".tar.xz") {
			score += 20
		}
		if score > bestScore || (score == bestScore && asset.Name < best.Name) {
			bestScore = score
			best = asset
		}
	}
	return best
}

// BrowserCoreReleaseTags 扫描指定渠道的 GitHub Releases tag，并匹配当前平台/架构的下载地址。
func (a *App) BrowserCoreReleaseTags(channelURL string, proxyConfig string) (CoreReleaseTagsResult, error) {
	repo, err := parseGitHubRepoFromChannelURL(channelURL)
	if err != nil {
		return CoreReleaseTagsResult{}, err
	}
	client, _, err := a.coreReleaseDownloadHTTPClient(proxyConfig)
	if err != nil {
		return CoreReleaseTagsResult{}, fmt.Errorf("创建扫描代理客户端失败: %w", err)
	}

	apiURL := "https://api.github.com/repos/" + repo + "/releases?per_page=100"
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return CoreReleaseTagsResult{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "Ant-Browser")

	resp, err := client.Do(req)
	if err != nil {
		return CoreReleaseTagsResult{}, fmt.Errorf("扫描渠道 tag 失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return CoreReleaseTagsResult{}, fmt.Errorf("GitHub Releases 请求失败: HTTP %d", resp.StatusCode)
	}
	var entries []coreReleaseAPIEntry
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&entries); err != nil {
		return CoreReleaseTagsResult{}, fmt.Errorf("解析 Release 列表失败: %w", err)
	}

	goos, goarch, targetLabel := coreTargetLabel()
	releasesURL := "https://github.com/" + repo + "/releases"
	tags := make([]CoreReleaseTag, 0, len(entries))
	for _, entry := range entries {
		tag := strings.TrimSpace(entry.TagName)
		if tag == "" {
			continue
		}
		asset := pickCoreReleaseAsset(entry.Assets, goos, goarch)
		if strings.TrimSpace(asset.BrowserDownloadURL) == "" {
			continue
		}
		majorVersion := strings.Split(tag, ".")[0]
		namePlaceholder := "例如: chrome-latest"
		if majorVersion != "" {
			namePlaceholder = "例如: chrome-" + majorVersion
		}
		tags = append(tags, CoreReleaseTag{
			Tag:             tag,
			Name:            strings.TrimSpace(entry.Name),
			AssetName:       asset.Name,
			DownloadURL:     asset.BrowserDownloadURL,
			ReleasesURL:     strings.TrimSpace(entry.HTMLURL),
			PublishedAt:     strings.TrimSpace(entry.PublishedAt),
			Prerelease:      entry.Prerelease,
			NamePlaceholder: namePlaceholder,
		})
	}
	sort.SliceStable(tags, func(left, right int) bool {
		comparison, cmpErr := compareUpdateVersions(tags[left].Tag, tags[right].Tag)
		if cmpErr == nil {
			return comparison > 0
		}
		return tags[left].PublishedAt > tags[right].PublishedAt
	})

	return CoreReleaseTagsResult{
		Channel:     releasesURL,
		Repo:        repo,
		TargetLabel: targetLabel,
		Tags:        tags,
	}, nil
}
