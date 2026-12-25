package backend

import (
	"errors"
	"fmt"
	"testing"
)

func TestClassifySilentExtensionError(t *testing.T) {
	for _, text := range []string{
		"浏览器级 CDP 错误: 'Extensions.getExtensions' wasn't found",
		"浏览器级 CDP 错误: Method not available.",
	} {
		wrapped := fmt.Errorf("实例静默启动失败：%w", classifySilentExtensionError(errors.New(text)))
		if !errors.Is(wrapped, errSilentLaunchUnsupported) {
			t.Fatalf("%q should be classified as unsupported", text)
		}
	}
	if errors.Is(classifySilentExtensionError(errors.New("connection refused")), errSilentLaunchUnsupported) {
		t.Fatal("connection errors must not be classified as unsupported")
	}
	if classifySilentExtensionError(nil) != nil {
		t.Fatal("nil error should stay nil")
	}
}

func TestStartSilentOrVisibleFallsBackOnlyWhenUnsupported(t *testing.T) {
	other := errors.New("proxy failed")
	cases := []struct {
		name        string
		silentErr   error
		wantVisible bool
		wantErr     error
	}{
		{name: "silent ok"},
		{name: "unsupported", silentErr: fmt.Errorf("x: %w", errSilentLaunchUnsupported), wantVisible: true},
		{name: "other error", silentErr: other, wantErr: other},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			visibleCalled := false
			_, err := startSilentOrVisible("p1",
				func() (*BrowserProfile, error) { return &BrowserProfile{}, tc.silentErr },
				func() (*BrowserProfile, error) { visibleCalled = true; return &BrowserProfile{}, nil },
			)
			if visibleCalled != tc.wantVisible || !errors.Is(err, tc.wantErr) {
				t.Fatalf("visible=%v err=%v, want visible=%v err=%v", visibleCalled, err, tc.wantVisible, tc.wantErr)
			}
		})
	}
}
