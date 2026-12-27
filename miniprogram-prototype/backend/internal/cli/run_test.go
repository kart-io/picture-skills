package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type rec struct {
	Method, Path, Query, IfMatch, CT string
	Body                             []byte
}

type fake struct {
	mu   sync.Mutex
	reqs []rec
	h    func(r *http.Request, body []byte) (int, string)
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	if r.URL.Path == "/v1/admin/auth/login" {
		_, _ = w.Write([]byte(`{"data":{"accessToken":"A","refreshToken":"R","user":{"name":"运营"}}}`))
		return
	}
	f.mu.Lock()
	f.reqs = append(f.reqs, rec{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("If-Match"), r.Header.Get("Content-Type"), b})
	f.mu.Unlock()
	code, out := f.h(r, b)
	w.WriteHeader(code)
	_, _ = w.Write([]byte(out))
}

func run(t *testing.T, f *fake, stdin string, args ...string) (int, string, string) {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	env := map[string]string{"PBCLI_API": srv.URL + "/v1", "PBCLI_ACCOUNT": "ops@example.com", "PBCLI_PASSWORD": "a-long-password-1",
		"PBCLI_SESSION_FILE": filepath.Join(t.TempDir(), "s.json")}
	var out, errb bytes.Buffer
	code := Run(args, func(k string) string { return env[k] }, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

func TestList把未知flag当查询参数(t *testing.T) {
	f := &fake{h: func(r *http.Request, _ []byte) (int, string) { return 200, `{"data":[{"id":"1"}]}` }}
	code, out, _ := run(t, f, "", "stories", "list", "--q", "测试", "--page", "2")
	if code != 0 || !strings.Contains(out, `"id": "1"`) {
		t.Fatalf("code=%d out=%s", code, out)
	}
	if f.reqs[0].Path != "/v1/admin/stories" || f.reqs[0].Query != "page=2&q=%E6%B5%8B%E8%AF%95" {
		t.Fatalf("请求不对: %+v", f.reqs[0])
	}
}

func TestStories更新自动取revision作为IfMatch(t *testing.T) {
	f := &fake{h: func(r *http.Request, _ []byte) (int, string) {
		if r.Method == "GET" {
			return 200, `{"data":{"id":"7","revision":4}}`
		}
		return 200, `{"data":{"id":"7","revision":5}}`
	}}
	code, _, e := run(t, f, "", "stories", "update", "7", "--set", "titleZh=新标题", "--set", "ageMin=3")
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, e)
	}
	p := f.reqs[1]
	var body map[string]any
	_ = json.Unmarshal(p.Body, &body)
	if p.Method != "PATCH" || p.Path != "/v1/admin/stories/7" || p.IfMatch != "4" || body["titleZh"] != "新标题" || body["ageMin"] != float64(3) {
		t.Fatalf("PATCH 不对: %+v %v", p, body)
	}
}

func TestIfMatch可显式指定且不再预取(t *testing.T) {
	f := &fake{h: func(*http.Request, []byte) (int, string) { return 200, `{"data":{}}` }}
	code, _, _ := run(t, f, "", "stories", "publish", "9", "--if-match", "12")
	if code != 0 || len(f.reqs) != 1 || f.reqs[0].IfMatch != "12" || f.reqs[0].Method != "POST" {
		t.Fatalf("code=%d reqs=%+v", code, f.reqs)
	}
}

func TestDelete没有yes时拒绝且不发请求(t *testing.T) {
	f := &fake{h: func(*http.Request, []byte) (int, string) { return 200, `{"data":{}}` }}
	code, _, e := run(t, f, "", "users", "delete", "5")
	if code != 2 || len(f.reqs) != 0 || !strings.Contains(e, "--yes") {
		t.Fatalf("code=%d reqs=%d err=%s", code, len(f.reqs), e)
	}
	if code, _, _ = run(t, f, "", "users", "delete", "5", "--yes"); code != 0 || f.reqs[0].Method != "DELETE" {
		t.Fatalf("加 --yes 后应删除: %d %+v", code, f.reqs)
	}
}

func TestForbidden退出码为3(t *testing.T) {
	f := &fake{h: func(*http.Request, []byte) (int, string) {
		return 403, `{"error":{"code":"FORBIDDEN","message":"没有操作权限"}}`
	}}
	code, _, e := run(t, f, "", "operators", "list")
	if code != 3 || !strings.Contains(e, "FORBIDDEN") {
		t.Fatalf("code=%d err=%s", code, e)
	}
}

func TestAll合并全部分页(t *testing.T) {
	f := &fake{h: func(r *http.Request, _ []byte) (int, string) {
		if r.URL.Query().Get("page") == "2" {
			return 200, `{"data":[{"id":"3"}],"pagination":{"page":2,"pageSize":2,"total":3,"totalPages":2}}`
		}
		return 200, `{"data":[{"id":"1"},{"id":"2"}],"pagination":{"page":1,"pageSize":2,"total":3,"totalPages":2}}`
	}}
	code, out, _ := run(t, f, "", "assets", "list", "--all")
	var arr []map[string]string
	if code != 0 || json.Unmarshal([]byte(out), &arr) != nil || len(arr) != 3 {
		t.Fatalf("code=%d out=%s", code, out)
	}
}

func TestApi万能入口(t *testing.T) {
	f := &fake{h: func(*http.Request, []byte) (int, string) { return 200, `{"data":{"ok":1}}` }}
	code, _, _ := run(t, f, "", "api", "PUT", "/admin/featured-stories", "--data", `{"items":[]}`)
	if code != 0 || f.reqs[0].Method != "PUT" || f.reqs[0].Path != "/v1/admin/featured-stories" || string(f.reqs[0].Body) != `{"items":[]}` {
		t.Fatalf("code=%d %+v", code, f.reqs)
	}
}

func TestData支持文件与标准输入(t *testing.T) {
	f := &fake{h: func(*http.Request, []byte) (int, string) { return 200, `{"data":{}}` }}
	p := filepath.Join(t.TempDir(), "b.json")
	_ = os.WriteFile(p, []byte(`{"code":"a"}`), 0o600)
	run(t, f, "", "taxonomies", "add", "styles", "--data", "@"+p)
	run(t, f, `{"code":"b"}`, "taxonomies", "add", "scenes", "--data", "-")
	if string(f.reqs[0].Body) != `{"code":"a"}` || f.reqs[0].Path != "/v1/admin/taxonomies/styles" || string(f.reqs[1].Body) != `{"code":"b"}` {
		t.Fatalf("%+v", f.reqs)
	}
}

func TestAssets上传按扩展名推断类型(t *testing.T) {
	dir := t.TempDir()
	img := filepath.Join(dir, "a.png")
	_ = os.WriteFile(img, []byte("\x89PNG-fake"), 0o600)
	f := &fake{h: func(*http.Request, []byte) (int, string) { return 201, `{"data":{"id":"11","url":"http://x/a.png"}}` }}
	code, out, e := run(t, f, "", "assets", "upload", img)
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, e)
	}
	mt, params, _ := mime.ParseMediaType(f.reqs[0].CT)
	mr := multipart.NewReader(bytes.NewReader(f.reqs[0].Body), params["boundary"])
	fields := map[string]string{}
	for {
		part, err := mr.NextPart()
		if err != nil {
			break
		}
		b, _ := io.ReadAll(part)
		fields[part.FormName()] = string(b)
		if part.FormName() == "file" && part.FileName() != "a.png" {
			t.Fatalf("文件名不对: %s", part.FileName())
		}
	}
	if mt != "multipart/form-data" || fields["type"] != "image" || fields["file"] == "" || !strings.Contains(out, `"id": "11"`) {
		t.Fatalf("上传不对: %s %v %s", mt, fields, out)
	}
}

func TestStoriesImport上传素材并按revision链创建页面后发布(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"cover.png", "p1.png", "p1-zh.mp3"} {
		_ = os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o600)
	}
	spec := `{"story":{"titleZh":"测试绘本","coverAsset":"cover.png"},"pages":[{"storyZh":"第一页","imageAsset":"p1.png","audioZhAsset":"p1-zh.mp3"}],"publish":true}`
	file := filepath.Join(dir, "story.json")
	_ = os.WriteFile(file, []byte(spec), 0o600)
	n := 0
	f := &fake{h: func(r *http.Request, body []byte) (int, string) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/v1/admin/stories":
			return 200, `{"data":[]}`
		case r.URL.Path == "/v1/admin/assets":
			n++
			return 201, `{"data":{"id":"` + string(rune('0'+n)) + `"}}`
		case r.URL.Path == "/v1/admin/stories" && r.Method == "POST":
			return 201, `{"data":{"id":"50","revision":1}}`
		case strings.HasSuffix(r.URL.Path, "/pages"):
			return 201, `{"data":{"id":"9","revision":2}}`
		}
		return 200, `{"data":{"id":"50","status":"published"}}`
	}}
	code, _, e := run(t, f, "", "stories", "import", file)
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, e)
	}
	var story, page map[string]any
	var pageRec, pubRec rec
	for _, r := range f.reqs {
		switch {
		case r.Path == "/v1/admin/stories" && r.Method == "POST":
			_ = json.Unmarshal(r.Body, &story)
		case strings.HasSuffix(r.Path, "/pages"):
			pageRec = r
			_ = json.Unmarshal(r.Body, &page)
		case strings.HasSuffix(r.Path, "/publish"):
			pubRec = r
		}
	}
	if story["coverAssetId"] != "1" || story["coverAsset"] != nil {
		t.Fatalf("封面应换成 coverAssetId: %v", story)
	}
	if page["imageAssetId"] != "2" || page["audioZhAssetId"] != "3" || pageRec.IfMatch != "1" {
		t.Fatalf("页面素材或 If-Match 不对: %v %q", page, pageRec.IfMatch)
	}
	if pubRec.Path != "/v1/admin/stories/50/publish" || pubRec.IfMatch != "2" {
		t.Fatalf("发布应带最新 revision=2: %+v", pubRec)
	}
}

func TestImport遇到同名绘本拒绝(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "s.json")
	_ = os.WriteFile(file, []byte(`{"story":{"titleZh":"重复"},"pages":[]}`), 0o600)
	f := &fake{h: func(r *http.Request, _ []byte) (int, string) {
		return 200, `{"data":[{"id":"8","titleZh":"重复"}]}`
	}}
	code, _, e := run(t, f, "", "stories", "import", file)
	if code != 1 || !strings.Contains(e, "已存在") || !strings.Contains(e, "8") {
		t.Fatalf("code=%d err=%s", code, e)
	}
}

func TestLogin读取stdin密码且不打印令牌(t *testing.T) {
	f := &fake{h: func(*http.Request, []byte) (int, string) { return 200, `{"data":{}}` }}
	srv := httptest.NewServer(f)
	defer srv.Close()
	env := map[string]string{"PBCLI_API": srv.URL + "/v1", "PBCLI_SESSION_FILE": filepath.Join(t.TempDir(), "s.json")}
	var out, errb bytes.Buffer
	code := Run([]string{"login", "--account", "ops@example.com", "--password-stdin"}, func(k string) string { return env[k] }, strings.NewReader("a-long-password-1\n"), &out, &errb)
	if code != 0 || strings.Contains(out.String(), "accessToken") || strings.Contains(out.String(), "refreshToken") || !strings.Contains(out.String(), "运营") {
		t.Fatalf("code=%d out=%s err=%s", code, out.String(), errb.String())
	}
	if st, err := os.Stat(env["PBCLI_SESSION_FILE"]); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("会话文件权限应为 0600: %v %v", st, err)
	}
}

func TestUsage未知命令退出码为2(t *testing.T) {
	f := &fake{h: func(*http.Request, []byte) (int, string) { return 200, `{"data":{}}` }}
	if code, _, _ := run(t, f, "", "nope", "x"); code != 2 {
		t.Fatalf("code=%d", code)
	}
	if code, out, _ := run(t, f, "", "help"); code != 0 || !strings.Contains(out, "stories import") {
		t.Fatalf("help: %d %s", code, out)
	}
}
