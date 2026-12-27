package cli

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/costa92/picturebook-api/internal/api"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// 对接真实路由与 PostgreSQL，验证 CLI 与服务端契约一致（需要 TEST_DATABASE_URL）。
func TestCLI对接真实后端完成绘本导入发布与权限边界(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration test")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = api.Migrate(db); err != nil {
		t.Fatal(err)
	}
	cfg := api.Config{JWTSecret: "12345678901234567890123456789012", UploadDir: t.TempDir(), PublicBaseURL: "http://example.test",
		AdminAccount: "cli-owner@example.com", AdminPassword: "cli-owner-password-1"}
	if err = api.BootstrapAdmin(db, cfg); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(api.NewRouter(db, cfg))
	defer srv.Close()

	dir := t.TempDir()
	for _, n := range []string{"cover.png", "p1.png"} {
		var b bytes.Buffer
		img := image.NewRGBA(image.Rect(0, 0, 8, 8))
		img.Set(1, 1, color.RGBA{R: 200, A: 255})
		_ = png.Encode(&b, img)
		_ = os.WriteFile(filepath.Join(dir, n), b.Bytes(), 0o600)
	}
	title := "【CLI测试】小种子 " + filepath.Base(dir)
	spec := map[string]any{"story": map[string]any{"titleZh": title, "titleEn": "CLI test", "coverAsset": "cover.png", "ageMin": 3, "ageMax": 4,
		"summaryZh": "测试", "summaryEn": "test"},
		"pages":   []map[string]any{{"storyZh": "第一页", "storyEn": "Page one", "imageAsset": "p1.png", "learningChar": "小", "learningPinyin": "xiǎo", "learningMeaning": "small"}},
		"publish": false}
	b, _ := json.Marshal(spec)
	file := filepath.Join(dir, "story.json")
	_ = os.WriteFile(file, b, 0o600)

	env := map[string]string{"PBCLI_API": srv.URL + "/v1", "PBCLI_ACCOUNT": cfg.AdminAccount, "PBCLI_PASSWORD": cfg.AdminPassword,
		"PBCLI_SESSION_FILE": filepath.Join(dir, "session.json")}
	run := func(args ...string) (int, string, string) {
		var out, e bytes.Buffer
		code := Run(args, func(k string) string { return env[k] }, strings.NewReader(""), &out, &e)
		return code, out.String(), e.String()
	}

	code, out, e := run("stories", "import", file)
	if code != 0 {
		t.Fatalf("import 失败 code=%d err=%s", code, e)
	}
	var imp struct{ ID string }
	_ = json.Unmarshal([]byte(out), &imp)
	if imp.ID == "" {
		t.Fatalf("import 输出缺少 id: %s", out)
	}
	if code, _, e = run("stories", "import", file); code != 1 || !strings.Contains(e, "已存在") {
		t.Fatalf("重复导入应被拒绝: %d %s", code, e)
	}
	if code, out, e = run("stories", "validate", imp.ID); code != 0 {
		t.Fatalf("validate: %d %s %s", code, out, e)
	}
	if code, _, e = run("stories", "update", imp.ID, "--set", "theme=成长"); code != 0 {
		t.Fatalf("update(自动 If-Match): %d %s", code, e)
	}
	if code, _, e = run("stories", "publish", imp.ID); code != 0 {
		t.Fatalf("publish: %d %s", code, e)
	}
	if code, out, _ = run("stories", "get", imp.ID); code != 0 || !strings.Contains(out, `"status": "published"`) {
		t.Fatalf("应已发布: %d %s", code, out)
	}
	if code, out, _ = run("whoami"); code != 0 || !strings.Contains(out, "permissions") {
		t.Fatalf("whoami: %d %s", code, out)
	}
	if code, _, _ = run("stories", "delete", imp.ID); code != 2 {
		t.Fatalf("未加 --yes 应为用法错误: %d", code)
	}
	if code, _, e = run("stories", "unpublish", imp.ID, "--set", "reason=测试结束"); code != 0 {
		t.Fatalf("unpublish: %d %s", code, e)
	}
	if code, _, e = run("stories", "delete", imp.ID, "--yes"); code != 0 {
		t.Fatalf("delete: %d %s", code, e)
	}
	// 权限边界：未登录且无凭据 => 退出码 3
	env["PBCLI_ACCOUNT"], env["PBCLI_PASSWORD"], env["PBCLI_SESSION_FILE"] = "", "", filepath.Join(dir, "none.json")
	if code, _, _ = run("stories", "list"); code != 3 {
		t.Fatalf("无凭据应退出 3: %d", code)
	}
}
