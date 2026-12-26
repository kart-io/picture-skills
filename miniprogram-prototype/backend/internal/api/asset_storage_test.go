package api

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalAssetStoragePutURLAndDelete(t *testing.T) {
	directory := t.TempDir()
	storage, err := NewAssetStorage(Config{AssetStorage: "local", UploadDir: directory})
	if err != nil {
		t.Fatal(err)
	}
	key := "test-image.png"
	contents := []byte("image contents")
	if err := storage.Put(context.Background(), key, "image/png", bytes.NewReader(contents)); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(directory, key))
	if err != nil || !bytes.Equal(got, contents) {
		t.Fatalf("stored contents mismatch: %q, %v", got, err)
	}
	if gotURL := storage.URL(key, "https://api.example.test/uploads/"+key); gotURL != "https://api.example.test/uploads/"+key {
		t.Fatalf("unexpected local asset URL: %s", gotURL)
	}
	if err := storage.Delete(context.Background(), key); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(directory, key)); !os.IsNotExist(err) {
		t.Fatalf("expected local object to be removed, stat error: %v", err)
	}
}

func TestOSSAssetStorageRequiresCredentials(t *testing.T) {
	if _, err := NewAssetStorage(Config{AssetStorage: "oss"}); err == nil {
		t.Fatal("expected missing OSS configuration to fail")
	}
}

func TestAutoStorageFallsBackToLocalWithoutOSSKeys(t *testing.T) {
	storage, err := NewAssetStorage(Config{AssetStorage: "auto", UploadDir: t.TempDir(), OSSEndpoint: "oss-cn-hangzhou.aliyuncs.com", OSSBucketName: "picturebook"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := storage.(localAssetStorage); !ok {
		t.Fatalf("expected local fallback without access keys, got %T", storage)
	}
}

func TestAutoStorageRejectsPartialOSSKeys(t *testing.T) {
	_, err := NewAssetStorage(Config{AssetStorage: "auto", OSSAccessKeyID: "test-access-key"})
	if err == nil {
		t.Fatal("expected incomplete OSS credentials to fail")
	}
}

func TestConfigDefaultsToAutoStorageWithoutRequiringOSS(t *testing.T) {
	t.Setenv("ASSET_STORAGE", "")
	t.Setenv("OSS_ENDPOINT", "")
	t.Setenv("OSS_ACCESS_KEY_ID", "")
	t.Setenv("OSS_ACCESS_KEY_SECRET", "")
	t.Setenv("OSS_BUCKET_NAME", "")
	t.Setenv("OSS_CDN_DOMAIN", "")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")

	cfg, err := ConfigFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AssetStorage != "auto" {
		t.Fatalf("expected automatic storage mode by default, got %q", cfg.AssetStorage)
	}
	storage, err := NewAssetStorage(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := storage.(localAssetStorage); !ok {
		t.Fatalf("expected local fallback without OSS credentials, got %T", storage)
	}
}

func TestOSSAssetURLUsesCDNWhenConfigured(t *testing.T) {
	storage, err := NewAssetStorage(Config{AssetStorage: "auto",
		OSSEndpoint:        "oss-cn-hangzhou.aliyuncs.com",
		OSSAccessKeyID:     "test-access-key",
		OSSAccessKeySecret: "test-access-secret",
		OSSBucketName:      "picturebook-test",
		OSSCDNDomain:       "https://cdn.example.test/",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := storage.URL("abc123.png", ""); got != "https://cdn.example.test/abc123.png" {
		t.Fatalf("unexpected CDN URL: %s", got)
	}
}
