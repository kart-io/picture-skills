package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
)

func assetKind(path, override string) (string, error) {
	if override != "" {
		return override, nil
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".webp":
		return "image", nil
	case ".mp3", ".aac":
		return "audio", nil
	}
	return "", fmt.Errorf("无法从扩展名判断素材类型: %s（用 --type image|audio 指定）", path)
}

// upload 上传一个文件到 /admin/assets，返回素材对象。
func (a *app) upload(path, kindOverride string) (map[string]any, error) {
	kind, err := assetKind(path, kindOverride)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("type", kind)
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filepath.Base(path)))
	part, _ := w.CreatePart(h)
	_, _ = part.Write(content)
	_ = w.Close()
	res, err := a.c.Do("POST", "/admin/assets", nil, buf.Bytes(), w.FormDataContentType(), nil)
	if err != nil {
		return nil, fmt.Errorf("上传 %s: %w", path, err)
	}
	var out map[string]any
	if err := json.Unmarshal(res.Data, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (a *app) uploadAssets(files []string) error {
	if len(files) == 0 {
		return fmt.Errorf("用法: pbcli assets upload 文件... [--type image|audio]")
	}
	var all []map[string]any
	for _, f := range files {
		asset, err := a.upload(f, a.p.get("type"))
		if err != nil {
			return err
		}
		all = append(all, asset)
	}
	b, _ := json.Marshal(all)
	a.print(b)
	return nil
}
