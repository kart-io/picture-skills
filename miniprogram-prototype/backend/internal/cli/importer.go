package cli

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type importSpec struct {
	Story   map[string]any   `json:"story"`
	Pages   []map[string]any `json:"pages"`
	Publish bool             `json:"publish"`
}

// resolveAssets 把键以 Asset 结尾、值为路径的字段上传，并替换为 …AssetId。
func (a *app) resolveAssets(obj map[string]any, dir string) error {
	for k, v := range obj {
		path, ok := v.(string)
		if !ok || !strings.HasSuffix(k, "Asset") {
			continue
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		asset, err := a.upload(path, "")
		if err != nil {
			return err
		}
		delete(obj, k)
		obj[k+"Id"] = asset["id"]
	}
	return nil
}

func (a *app) importStory(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("用法: pbcli stories import 文件.json [--force]")
	}
	raw, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	var spec importSpec
	if err := json.Unmarshal(raw, &spec); err != nil || spec.Story == nil {
		return fmt.Errorf("导入文件必须是 {\"story\":{…},\"pages\":[…],\"publish\":bool}: %v", err)
	}
	dir := filepath.Dir(args[0])
	title, _ := spec.Story["titleZh"].(string)
	if title != "" && a.p.get("force") == "" {
		res, err := a.c.Do("GET", "/admin/stories", url.Values{"q": {title}}, nil, "", nil)
		if err != nil {
			return err
		}
		var found []struct {
			ID      string `json:"id"`
			TitleZh string `json:"titleZh"`
		}
		_ = json.Unmarshal(res.Data, &found)
		for _, f := range found {
			if f.TitleZh == title {
				return fmt.Errorf("绘本《%s》已存在（id=%s），如需重复创建请加 --force", title, f.ID)
			}
		}
	}
	if err := a.resolveAssets(spec.Story, dir); err != nil {
		return err
	}
	res, err := a.c.Do("POST", "/admin/stories", nil, mustJSON(spec.Story), "", nil)
	if err != nil {
		return fmt.Errorf("创建绘本: %w", err)
	}
	var st struct {
		ID       string `json:"id"`
		Revision int    `json:"revision"`
	}
	_ = json.Unmarshal(res.Data, &st)
	fail := func(step string, err error) error {
		return fmt.Errorf("%s失败，绘本 %s 已创建为草稿（公开接口不可见），可修复后继续或删除: %w", step, st.ID, err)
	}
	for i, page := range spec.Pages {
		if err := a.resolveAssets(page, dir); err != nil {
			return fail(fmt.Sprintf("第 %d 页素材", i+1), err)
		}
		res, err := a.c.Do("POST", "/admin/stories/"+st.ID+"/pages", nil, mustJSON(page), "", map[string]string{"If-Match": fmt.Sprint(st.Revision)})
		if err != nil {
			return fail(fmt.Sprintf("添加第 %d 页", i+1), err)
		}
		var p struct {
			Revision int `json:"revision"`
		}
		_ = json.Unmarshal(res.Data, &p)
		st.Revision = p.Revision
	}
	if spec.Publish {
		if _, err := a.c.Do("POST", "/admin/stories/"+st.ID+"/publish", nil, []byte("{}"), "", map[string]string{"If-Match": fmt.Sprint(st.Revision)}); err != nil {
			return fail("发布", err)
		}
	}
	out, _ := json.Marshal(map[string]any{"id": st.ID, "pages": len(spec.Pages), "published": spec.Publish})
	a.print(out)
	return nil
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
