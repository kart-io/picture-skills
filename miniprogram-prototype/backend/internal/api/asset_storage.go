package api

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

type AssetStorage interface {
	Put(ctx context.Context, key, contentType string, body io.Reader) error
	Delete(ctx context.Context, key string) error
	URL(key, localURL string) string
}

func NewAssetStorage(cfg Config) (AssetStorage, error) {
	switch cfg.AssetStorage {
	case "", "local":
		directory := cfg.UploadDir
		if directory == "" {
			directory = "uploads"
		}
		return localAssetStorage{directory: directory}, nil
	case "auto":
		if cfg.OSSAccessKeyID == "" && cfg.OSSAccessKeySecret == "" {
			directory := cfg.UploadDir
			if directory == "" {
				directory = "uploads"
			}
			return localAssetStorage{directory: directory}, nil
		}
		if cfg.OSSAccessKeyID == "" || cfg.OSSAccessKeySecret == "" || cfg.OSSEndpoint == "" || cfg.OSSBucketName == "" {
			return nil, fmt.Errorf("incomplete OSS configuration; configure all OSS credentials or leave both access keys empty to use local storage")
		}
		return newOSSAssetStorage(cfg)
	case "oss":
		if cfg.OSSEndpoint == "" || cfg.OSSAccessKeyID == "" || cfg.OSSAccessKeySecret == "" || cfg.OSSBucketName == "" {
			return nil, fmt.Errorf("OSS_ENDPOINT, OSS_ACCESS_KEY_ID, OSS_ACCESS_KEY_SECRET and OSS_BUCKET_NAME are required")
		}
		return newOSSAssetStorage(cfg)
	default:
		return nil, fmt.Errorf("unsupported asset storage: %s", cfg.AssetStorage)
	}
}

type localAssetStorage struct{ directory string }

func (s localAssetStorage) Put(_ context.Context, key, _ string, body io.Reader) error {
	if err := os.MkdirAll(s.directory, 0750); err != nil {
		return err
	}
	path := filepath.Join(s.directory, filepath.Base(key))
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0640)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, body)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(path)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(path)
		return closeErr
	}
	return nil
}

func (s localAssetStorage) Delete(_ context.Context, key string) error {
	err := os.Remove(filepath.Join(s.directory, filepath.Base(key)))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (localAssetStorage) URL(_ string, localURL string) string { return localURL }

type ossAssetStorage struct {
	bucket  *oss.Bucket
	urlBase string
}

func newOSSAssetStorage(cfg Config) (AssetStorage, error) {
	endpoint := strings.TrimRight(cfg.OSSEndpoint, "/")
	if !strings.Contains(endpoint, "://") {
		endpoint = "https://" + endpoint
	}
	endpointURL, err := url.Parse(endpoint)
	if err != nil || (endpointURL.Scheme != "https" && endpointURL.Scheme != "http") || endpointURL.Host == "" {
		return nil, fmt.Errorf("invalid OSS_ENDPOINT")
	}
	client, err := oss.New(endpoint, cfg.OSSAccessKeyID, cfg.OSSAccessKeySecret, oss.Timeout(10, 60))
	if err != nil {
		return nil, fmt.Errorf("initialize OSS client: %w", err)
	}
	bucket, err := client.Bucket(cfg.OSSBucketName)
	if err != nil {
		return nil, fmt.Errorf("initialize OSS bucket: %w", err)
	}
	urlBase := strings.TrimRight(cfg.OSSCDNDomain, "/")
	if urlBase == "" {
		urlBase = endpointURL.Scheme + "://" + cfg.OSSBucketName + "." + endpointURL.Host
	}
	return &ossAssetStorage{bucket: bucket, urlBase: urlBase}, nil
}

func (s *ossAssetStorage) Put(ctx context.Context, key, contentType string, body io.Reader) error {
	return s.bucket.PutObject(key, body, oss.ContentType(contentType), oss.WithContext(ctx))
}

func (s *ossAssetStorage) Delete(ctx context.Context, key string) error {
	return s.bucket.DeleteObject(key, oss.WithContext(ctx))
}

func (s *ossAssetStorage) URL(key, _ string) string {
	return s.urlBase + "/" + url.PathEscape(key)
}
