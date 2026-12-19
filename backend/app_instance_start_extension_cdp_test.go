package backend

import (
	"reflect"
	"testing"
)

func TestParseCDPBrowserTargets(t *testing.T) {
	result := map[string]any{
		"targetInfos": []any{
			map[string]any{"targetId": " t-1 ", "type": "page", "url": "https://example.com"},
			map[string]any{"targetId": "", "type": "page", "url": "https://ignored"},
			"not-a-map",
			map[string]any{"targetId": "t-2", "type": "service_worker", "url": "chrome-extension://abc/background.js"},
		},
	}

	targets := parseCDPBrowserTargets(result)
	want := []cdpBrowserTarget{
		{TargetID: "t-1", Type: "page", URL: "https://example.com"},
		{TargetID: "t-2", Type: "service_worker", URL: "chrome-extension://abc/background.js"},
	}
	if !reflect.DeepEqual(targets, want) {
		t.Fatalf("parseCDPBrowserTargets() = %#v, want %#v", targets, want)
	}
}

func TestOnboardingExtensionPageTargets(t *testing.T) {
	targets := []cdpBrowserTarget{
		{TargetID: "preexisting", Type: "page", URL: "chrome-extension://aaa/options.html"},
		{TargetID: "new-options", Type: "page", URL: "chrome-extension://aaa/options.html"},
		{TargetID: "new-onboarding", Type: "page", URL: "chrome-extension://bbb/welcome.html"},
		{TargetID: "new-upper", Type: "page", URL: "Chrome-Extension://AAA/setup.html"},
		{TargetID: "other-extension", Type: "page", URL: "chrome-extension://ccc/options.html"},
		{TargetID: "prefix-trap", Type: "page", URL: "chrome-extension://aaab/options.html"},
		{TargetID: "worker", Type: "service_worker", URL: "chrome-extension://aaa/background.js"},
		{TargetID: "handled", Type: "page", URL: "chrome-extension://aaa/options.html"},
	}

	got := onboardingExtensionPageTargets(
		targets,
		[]string{"aaa", "bbb"},
		map[string]bool{"preexisting": true},
		map[string]bool{"handled": true},
	)
	want := []string{"new-options", "new-onboarding", "new-upper"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("onboardingExtensionPageTargets() = %#v, want %#v", got, want)
	}
}

func TestOnboardingExtensionPageTargetsIgnoresEmptyIDs(t *testing.T) {
	targets := []cdpBrowserTarget{
		{TargetID: "new-options", Type: "page", URL: "chrome-extension://aaa/options.html"},
	}
	got := onboardingExtensionPageTargets(targets, []string{"", "  "}, nil, nil)
	if len(got) != 0 {
		t.Fatalf("onboardingExtensionPageTargets() = %#v, want empty", got)
	}
}
