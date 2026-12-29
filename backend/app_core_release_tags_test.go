package backend

import "testing"

func TestParseGitHubRepoFromChannelURL(t *testing.T) {
	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{"https://github.com/adryfish/fingerprint-chromium/releases", "adryfish/fingerprint-chromium", true},
		{"https://github.com/adryfish/fingerprint-chromium", "adryfish/fingerprint-chromium", true},
		{"adryfish/fingerprint-chromium", "adryfish/fingerprint-chromium", true},
		{"https://github.com/owner/repo.git/releases", "owner/repo", true},
		{"", "", false},
		{"https://gitlab.com/owner/repo/releases", "", false},
		{"https://github.com/onlyowner", "", false},
	}
	for _, tc := range cases {
		got, err := parseGitHubRepoFromChannelURL(tc.input)
		if tc.ok && (err != nil || got != tc.want) {
			t.Errorf("input %q: got %q err %v, want %q", tc.input, got, err, tc.want)
		}
		if !tc.ok && err == nil {
			t.Errorf("input %q: expected error, got %q", tc.input, got)
		}
	}
}

func TestCoreAssetMatchesTarget(t *testing.T) {
	winAsset := "ungoogled-chromium_148.0.7778.215-1.1_windows_x64.zip"
	if !coreAssetMatchesTarget(winAsset, "windows", "amd64") {
		t.Errorf("expected windows amd64 asset to match")
	}
	if coreAssetMatchesTarget(winAsset, "windows", "arm64") {
		t.Errorf("windows x64 asset should not match arm64")
	}
	if coreAssetMatchesTarget("ungoogled-chromium_148.0.7778.215-1.1_installer_x64.exe", "windows", "amd64") {
		t.Errorf("installer exe should not match (not an archive)")
	}
	if coreAssetMatchesTarget("ungoogled-chromium-148.0.7778.215-1-x86_64_linux.tar.xz", "windows", "amd64") {
		t.Errorf("linux asset should not match windows")
	}
	if !coreAssetMatchesTarget("ungoogled-chromium-148.0.7778.215-1-x86_64_linux.tar.xz", "linux", "amd64") {
		t.Errorf("expected linux amd64 asset to match")
	}
	assets := []coreReleaseAPIAsset{
		{Name: "ungoogled-chromium-148.0.7778.215-1-x86_64.AppImage", BrowserDownloadURL: "https://example/appimage"},
		{Name: "ungoogled-chromium_148.0.7778.215-1.1_windows_x64.zip", BrowserDownloadURL: "https://example/win.zip"},
	}
	picked := pickCoreReleaseAsset(assets, "windows", "amd64")
	if picked.Name != winAsset {
		t.Errorf("pickCoreReleaseAsset got %q, want %q", picked.Name, winAsset)
	}
}
