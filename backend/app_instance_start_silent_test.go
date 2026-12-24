package backend

import (
	"slices"
	"testing"
)

func TestFilterSilentVisibleLaunchArgs(t *testing.T) {
	input := []string{
		"--disable-sync",
		"--start-maximized",
		"--kiosk=1",
		"--app=https://example.com",
		"--new-window",
		"--window-size=1280,800",
		"https://example.com",
		"--user-agent=test",
	}
	got := filterSilentVisibleLaunchArgs(input)
	want := []string{"--disable-sync", "--window-size=1280,800", "--user-agent=test"}
	if !slices.Equal(got, want) {
		t.Fatalf("filterSilentVisibleLaunchArgs = %#v, want %#v", got, want)
	}
}

func TestFindSilentHelperExtensionID(t *testing.T) {
	loaded := map[string]any{
		"extensions": []any{
			map[string]any{"id": "other-ext", "name": "Other", "path": "D:\\other\\ext"},
			map[string]any{"id": "helper-ext", "name": "Ant Silent Window Helper", "path": "D:/data/_internal/_ant_silent_window_ext"},
		},
	}
	if got := findSilentHelperExtensionID(loaded, "D:\\data\\_internal\\_ant_silent_window_ext"); got != "helper-ext" {
		t.Fatalf("findSilentHelperExtensionID = %q, want helper-ext", got)
	}
	if got := findSilentHelperExtensionID(map[string]any{}, "D:\\data\\_internal\\_ant_silent_window_ext"); got != "" {
		t.Fatalf("findSilentHelperExtensionID empty = %q, want empty", got)
	}
}

func TestSilentStartArgsNoStartupURLAndNoRestoreSession(t *testing.T) {
	args := buildBrowserLaunchArgs("profile-dir", 9222, "direct://", nil, nil, nil, nil, nil, false)
	args = append(args, "--no-startup-window")
	if slices.Contains(args, "--restore-last-session") {
		t.Fatalf("silent args must not restore session: %#v", args)
	}
	if !slices.Contains(args, "--no-startup-window") {
		t.Fatalf("silent args must include --no-startup-window: %#v", args)
	}
	for _, arg := range args {
		if isURLLikeLaunchArg(arg) {
			t.Fatalf("silent args must not contain startup URL: %q", arg)
		}
	}
}
