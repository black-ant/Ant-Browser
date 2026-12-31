package backend

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"ant-chrome/backend/internal/browser"
	"ant-chrome/backend/internal/config"
)

func TestPortableProfileSessionRoundTrip(t *testing.T) {
	cookies := []CookieInfo{
		{
			Name:         "session",
			Value:        "sensitive-cookie-value",
			Domain:       ".example.com",
			Path:         "/",
			Expires:      1_800_000_000,
			HttpOnly:     true,
			Secure:       true,
			SameSite:     "Lax",
			Priority:     "High",
			SourceScheme: "Secure",
			SourcePort:   443,
			PartitionKey: json.RawMessage(`{"topLevelSite":"https://example.com"}`),
		},
	}

	encrypted, err := encryptPortableProfileSession("profile-1", cookies, "portable-password")
	if err != nil {
		t.Fatalf("encryptPortableProfileSession returned error: %v", err)
	}
	if bytes.Contains(encrypted, []byte("sensitive-cookie-value")) {
		t.Fatal("encrypted portable session contains the plaintext cookie value")
	}

	decoded, err := decryptPortableProfileSession("profile-1", encrypted, "portable-password")
	if err != nil {
		t.Fatalf("decryptPortableProfileSession returned error: %v", err)
	}
	if !reflect.DeepEqual(decoded, cookies) {
		t.Fatalf("decoded cookies = %#v, want %#v", decoded, cookies)
	}

	if _, err := decryptPortableProfileSession("profile-1", encrypted, "wrong-password"); err == nil {
		t.Fatal("wrong password should fail to decrypt portable session")
	}
}

func TestPortableProfileSessionPlainRoundTrip(t *testing.T) {
	cookies := []CookieInfo{
		{
			Name:         "session",
			Value:        "plaintext-cookie-value",
			Domain:       ".example.com",
			Path:         "/",
			Expires:      1_800_000_000,
			HttpOnly:     true,
			Secure:       true,
			SameSite:     "Lax",
			Priority:     "High",
			SourceScheme: "Secure",
			SourcePort:   443,
		},
	}

	encoded, err := encodePortableProfileSessionPlain("profile-1", cookies)
	if err != nil {
		t.Fatalf("encodePortableProfileSessionPlain returned error: %v", err)
	}
	var envelope portableSessionEnvelope
	if err := json.Unmarshal(encoded, &envelope); err != nil {
		t.Fatalf("unmarshal plain envelope failed: %v", err)
	}
	if envelope.KDF != portableSessionKDFNone {
		t.Fatalf("plain envelope KDF = %q, want %q", envelope.KDF, portableSessionKDFNone)
	}
	plainBytes, err := base64.RawStdEncoding.DecodeString(envelope.Plain)
	if err != nil {
		t.Fatalf("decode plain payload failed: %v", err)
	}
	if !bytes.Contains(plainBytes, []byte("plaintext-cookie-value")) {
		t.Fatal("plain portable session should contain the plaintext cookie value")
	}

	decoded, err := decryptPortableProfileSession("profile-1", encoded, "")
	if err != nil {
		t.Fatalf("decryptPortableProfileSession (plain) returned error: %v", err)
	}
	if !reflect.DeepEqual(decoded, cookies) {
		t.Fatalf("decoded cookies = %#v, want %#v", decoded, cookies)
	}
	if _, err := decryptPortableProfileSession("other-profile", encoded, ""); err == nil {
		t.Fatal("plain portable session with mismatched profile ID should fail")
	}
}

func TestPortableSessionFileRequiresPassword(t *testing.T) {
	encrypted, err := encryptPortableProfileSession("profile-1", nil, "portable-password")
	if err != nil {
		t.Fatalf("encrypt returned error: %v", err)
	}
	plain, err := encodePortableProfileSessionPlain("profile-1", nil)
	if err != nil {
		t.Fatalf("encode plain returned error: %v", err)
	}

	check := func(data []byte, want bool) {
		t.Helper()
		root := t.TempDir()
		zipPath := filepath.Join(root, "pkg.zip")
		f, err := os.Create(zipPath)
		if err != nil {
			t.Fatalf("create zip failed: %v", err)
		}
		w := zip.NewWriter(f)
		entry, err := w.Create(portableSessionArchivePath("profile-1"))
		if err != nil {
			t.Fatalf("create entry failed: %v", err)
		}
		if _, err := entry.Write(data); err != nil {
			t.Fatalf("write entry failed: %v", err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("close zip failed: %v", err)
		}
		if err := f.Close(); err != nil {
			t.Fatalf("close file failed: %v", err)
		}
		r, err := zip.OpenReader(zipPath)
		if err != nil {
			t.Fatalf("open zip failed: %v", err)
		}
		defer r.Close()
		got, err := portableSessionFileRequiresPassword(r.File[0])
		if err != nil {
			t.Fatalf("portableSessionFileRequiresPassword returned error: %v", err)
		}
		if got != want {
			t.Fatalf("requiresPassword = %v, want %v", got, want)
		}
	}
	check(encrypted, true)
	check(plain, false)
}

func TestPortableProfileSessionPasswordValidation(t *testing.T) {
	if err := validatePortableSessionPassword("1234567"); err == nil {
		t.Fatal("short migration password should be rejected")
	}
	if err := validatePortableSessionPassword("12345678"); err != nil {
		t.Fatalf("valid migration password returned error: %v", err)
	}
}

func TestPortableSessionStartRejectsExistingRuntime(t *testing.T) {
	root := t.TempDir()
	app := NewApp(root)
	app.config = config.DefaultConfig()
	app.browserMgr = browser.NewManager(app.config, root)
	profile := &browser.Profile{ProfileId: "profile-1", ProfileName: "运行中实例", Running: true, Pid: os.Getpid()}
	app.browserMgr.Profiles[profile.ProfileId] = profile

	input := newBrowserStartInput(profile.ProfileId, nil, []string{"about:blank"}, true, false, true, "", "")
	input.RejectExistingRuntime = true
	_, handled, err := app.resolveBrowserStartProfile(input)
	if handled {
		t.Fatal("portable session start treated an existing runtime as handled")
	}
	if !errors.Is(err, errBrowserStartRejectedExistingRuntime) {
		t.Fatalf("portable session start error = %v, want existing-runtime rejection", err)
	}
}

func TestOpenProfilePackageContentsDetectsPortableSession(t *testing.T) {
	root := t.TempDir()
	zipPath := filepath.Join(root, "portable-profile.zip")
	encrypted, err := encryptPortableProfileSession("profile-1", nil, "portable-password")
	if err != nil {
		t.Fatalf("encryptPortableProfileSession returned error: %v", err)
	}

	file, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip failed: %v", err)
	}
	writer := zip.NewWriter(file)
	writeJSONToZip(t, writer, "manifest.json", ProfilePackageManifest{
		Format:       profilePackageFormat,
		Version:      1,
		ProfileCount: 1,
	})
	writeJSONToZip(t, writer, "profiles.json", []browser.Profile{{
		ProfileId:   "profile-1",
		ProfileName: "可迁移实例",
	}})
	entry, err := writer.Create(portableSessionArchivePath("profile-1"))
	if err != nil {
		t.Fatalf("create portable session entry failed: %v", err)
	}
	if _, err := entry.Write(encrypted); err != nil {
		t.Fatalf("write portable session entry failed: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close zip writer failed: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close zip file failed: %v", err)
	}

	contents, err := openProfilePackageContents(zipPath)
	if err != nil {
		t.Fatalf("openProfilePackageContents returned error: %v", err)
	}
	defer contents.Reader.Close()
	if len(contents.PortableSessionEntries) != 1 {
		t.Fatalf("portable session entries = %d, want 1", len(contents.PortableSessionEntries))
	}
	if _, ok := contents.PortableSessionEntries["profile-1"]; !ok {
		t.Fatalf("portable session entry keys = %v", contents.PortableSessionEntries)
	}

	previewApp := NewApp(root)
	previewApp.config = config.DefaultConfig()
	previewApp.browserMgr = browser.NewManager(previewApp.config, root)
	preview, err := previewApp.prepareProfilePackageImportFromPath(zipPath)
	if err != nil {
		t.Fatalf("prepareProfilePackageImportFromPath returned error: %v", err)
	}
	if !preview.PortableSessionAvailable || preview.PortableSessionProfileCount != 1 {
		t.Fatalf("portable session preview = %#v", preview)
	}
}
