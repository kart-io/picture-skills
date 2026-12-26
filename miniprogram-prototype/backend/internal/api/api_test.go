package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestAdminAndMiniRouteSeparation(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration test")
	}
	db, e := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if e != nil {
		t.Fatal(e)
	}
	if e = Migrate(db); e != nil {
		t.Fatal(e)
	}
	cfg := Config{JWTSecret: "12345678901234567890123456789012", UploadDir: t.TempDir(), PublicBaseURL: "http://example.test"}
	r := NewRouter(db, cfg)
	call := func(method, path string, body any, token, match string) (int, map[string]any) {
		t.Helper()
		var data []byte
		if body != nil {
			data, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if match != "" {
			req.Header.Set("If-Match", match)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	if code, _ := call("GET", "/v1/admin/stories", nil, "", ""); code != 401 {
		t.Fatalf("admin boundary: %d", code)
	}
	mini, _ := (&Server{DB: db, Config: cfg}).sign(1, "mini", 3600*1000000000)
	if code, out := call("POST", "/v1/auth/login", map[string]any{"code": "test-code"}, "", ""); code != 503 || out["error"].(map[string]any)["code"] != "SERVICE_UNAVAILABLE" {
		t.Fatalf("unconfigured WeChat login: %d %v", code, out)
	}
	miniUser := User{OpenID: "test-mini-profile-" + strconv.FormatInt(time.Now().UnixNano(), 10)}
	if e = db.Create(&miniUser).Error; e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Delete(&miniUser) })
	miniUserToken, _ := (&Server{DB: db, Config: cfg}).sign(miniUser.ID, "mini", time.Hour)
	if code, _ := call("POST", "/v1/user/profile", map[string]any{"nickname": " "}, miniUserToken, ""); code != 400 {
		t.Fatalf("blank nickname accepted: %d", code)
	}
	if code, out := call("POST", "/v1/user/profile", map[string]any{"nickname": "小读者"}, miniUserToken, ""); code != 200 || out["data"].(map[string]any)["nickname"] != "小读者" {
		t.Fatalf("profile update failed: %d %v", code, out)
	}
	avatarRequest := func(token string, data []byte) (int, map[string]any) {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		file, err := writer.CreateFormFile("file", "avatar.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = file.Write(data); err != nil {
			t.Fatal(err)
		}
		if err = writer.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/v1/user/avatar", &body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	if code, _ := avatarRequest("", []byte("not image")); code != 401 {
		t.Fatalf("anonymous avatar upload accepted: %d", code)
	}
	if code, _ := avatarRequest(miniUserToken, []byte("not image")); code != 400 {
		t.Fatalf("invalid avatar accepted: %d", code)
	}
	pngData := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00")
	if code, out := avatarRequest(miniUserToken, pngData); code != 200 || out["data"].(map[string]any)["avatar_url"] == "" {
		t.Fatalf("avatar upload failed: %d %v", code, out)
	}
	if e := db.First(&miniUser, miniUser.ID).Error; e != nil || miniUser.AvatarURL == "" {
		t.Fatalf("avatar URL not saved: %v", e)
	}
	if code, _ := call("GET", "/v1/admin/stories", nil, mini, ""); code != 401 {
		t.Fatalf("mini token crossed admin boundary: %d", code)
	}
	admin := Operator{Account: "test-operator", Name: "Test", Role: "owner", Active: true, PasswordHash: "unused"}
	if e = db.Create(&admin).Error; e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Where("operator_id=?", admin.ID).Delete(&AuditLog{}); db.Delete(&admin) })
	token, _ := (&Server{DB: db, Config: cfg}).sign(admin.ID, "admin", 3600*1000000000)
	editor := Operator{Account: "test-editor", Name: "Editor", Role: "editor", Active: true}
	if e = db.Create(&editor).Error; e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Where("operator_id=?", editor.ID).Delete(&AuditLog{}); db.Delete(&editor) })
	editorToken, _ := (&Server{DB: db, Config: cfg}).sign(editor.ID, "admin", 3600*1000000000)
	var previous AppSetting
	prior := db.Where("key = ?", tabBarSettingKey).Limit(1).Find(&previous).RowsAffected > 0
	t.Cleanup(func() {
		if prior {
			db.Save(&previous)
		} else {
			db.Where("key = ?", tabBarSettingKey).Delete(&AppSetting{})
		}
	})
	if code, _ := call("GET", "/v1/app-config/tab-bar", nil, "", ""); code != 200 {
		t.Fatalf("public tab config: %d", code)
	}
	bar := defaultTabBar()
	bar.Items[0], bar.Items[1] = bar.Items[1], bar.Items[0]
	if code, _ := call("PUT", "/v1/admin/app-config/tab-bar", bar, mini, ""); code != 401 {
		t.Fatalf("mini changed tab config: %d", code)
	}
	if code, _ := call("PUT", "/v1/admin/app-config/tab-bar", bar, editorToken, ""); code != 200 {
		t.Fatalf("editor changed tab config: %d", code)
	}
	if code, out := call("GET", "/v1/app-config/tab-bar", nil, "", ""); code != 200 || out["data"].(map[string]any)["items"].([]any)[0].(map[string]any)["pagePath"] != "pages/category/category" {
		t.Fatalf("tab config not published: %d %v", code, out)
	}
	bar.Items[0].PagePath = "pages/invalid/invalid"
	if code, _ := call("PUT", "/v1/admin/app-config/tab-bar", bar, editorToken, ""); code != 400 {
		t.Fatalf("invalid tab config accepted: %d", code)
	}
	var previousHome AppSetting
	priorHome := db.Where("key = ?", homeLayoutSettingKey).Limit(1).Find(&previousHome).RowsAffected > 0
	t.Cleanup(func() {
		if priorHome {
			db.Save(&previousHome)
		} else {
			db.Where("key = ?", homeLayoutSettingKey).Delete(&AppSetting{})
		}
	})
	layout := defaultHomeLayout()
	layout.Sections[0], layout.Sections[3] = layout.Sections[3], layout.Sections[0]
	layout.Sections[1].Enabled = false
	if code, _ := call("PUT", "/v1/admin/app-config/home-layout", layout, mini, ""); code != 401 {
		t.Fatalf("mini changed homepage layout: %d", code)
	}
	if code, out := call("PUT", "/v1/admin/app-config/home-layout", layout, editorToken, ""); code != 200 {
		t.Fatalf("editor changed homepage layout: %d %v", code, out)
	}
	if code, out := call("GET", "/v1/home", nil, "", ""); code != 200 || out["data"].(map[string]any)["layout"].(map[string]any)["sections"].([]any)[0].(map[string]any)["key"] != "featured" {
		t.Fatalf("homepage layout not delivered: %d %v", code, out)
	}
	layout.Sections[1].Key = "invalid"
	if code, _ := call("PUT", "/v1/admin/app-config/home-layout", layout, editorToken, ""); code != 400 {
		t.Fatalf("invalid homepage layout accepted: %d", code)
	}
	var previousLearning AppSetting
	priorLearning := db.Where("key = ?", learningLayoutSettingKey).Limit(1).Find(&previousLearning).RowsAffected > 0
	t.Cleanup(func() {
		if priorLearning {
			db.Save(&previousLearning)
		} else {
			db.Where("key = ?", learningLayoutSettingKey).Delete(&AppSetting{})
		}
	})
	learningLayout := defaultLearningLayout()
	learningLayout.Sections[0], learningLayout.Sections[3] = learningLayout.Sections[3], learningLayout.Sections[0]
	learningLayout.Sections[1].Enabled = false
	learningLayout.DailyTip = "今天学习一个新汉字。"
	if code, _ := call("PUT", "/v1/admin/app-config/learning-layout", learningLayout, mini, ""); code != 401 {
		t.Fatalf("mini changed learning layout: %d", code)
	}
	if code, out := call("PUT", "/v1/admin/app-config/learning-layout", learningLayout, editorToken, ""); code != 200 {
		t.Fatalf("editor changed learning layout: %d %v", code, out)
	}
	if code, out := call("GET", "/v1/app-config/learning-layout", nil, "", ""); code != 200 || out["data"].(map[string]any)["sections"].([]any)[0].(map[string]any)["key"] != "achievements" {
		t.Fatalf("learning layout not delivered: %d %v", code, out)
	}
	learningLayout.Sections[1].Key = "invalid"
	if code, _ := call("PUT", "/v1/admin/app-config/learning-layout", learningLayout, editorToken, ""); code != 400 {
		t.Fatalf("invalid learning layout accepted: %d", code)
	}
	var previousProfile AppSetting
	priorProfile := db.Where("key = ?", profileLayoutSettingKey).Limit(1).Find(&previousProfile).RowsAffected > 0
	t.Cleanup(func() {
		if priorProfile {
			db.Save(&previousProfile)
		} else {
			db.Where("key = ?", profileLayoutSettingKey).Delete(&AppSetting{})
		}
	})
	profileLayout := defaultProfileLayout()
	profileLayout.Sections[0], profileLayout.Sections[2] = profileLayout.Sections[2], profileLayout.Sections[0]
	profileLayout.QuickActions[0].Enabled = false
	profileLayout.MenuItems[1].Title = "偏好设置"
	profileLayout.MenuItems[1].LinkURL = "/pages/settings/settings"
	if code, _ := call("PUT", "/v1/admin/app-config/profile-layout", profileLayout, mini, ""); code != 401 {
		t.Fatalf("mini changed profile layout: %d", code)
	}
	if code, out := call("PUT", "/v1/admin/app-config/profile-layout", profileLayout, editorToken, ""); code != 200 {
		t.Fatalf("editor changed profile layout: %d %v", code, out)
	}
	if code, out := call("GET", "/v1/app-config/profile-layout", nil, "", ""); code != 200 || out["data"].(map[string]any)["sections"].([]any)[0].(map[string]any)["key"] != "menu" || out["data"].(map[string]any)["menuItems"].([]any)[1].(map[string]any)["linkUrl"] != "/pages/settings/settings" {
		t.Fatalf("profile layout not delivered: %d %v", code, out)
	}
	profileLayout.MenuItems[1].Key = "invalid"
	if code, _ := call("PUT", "/v1/admin/app-config/profile-layout", profileLayout, editorToken, ""); code != 400 {
		t.Fatalf("invalid profile layout accepted: %d", code)
	}
	if code, _ := call("GET", "/v1/admin/operators", nil, editorToken, ""); code != 403 {
		t.Fatalf("editor accessed operators: %d", code)
	}
	code, out := call("POST", "/v1/admin/stories", map[string]any{"titleZh": "集成测试绘本"}, token, "")
	if code != 201 {
		t.Fatalf("create: %d %v", code, out)
	}
	story := out["data"].(map[string]any)
	id := story["id"].(string)
	t.Cleanup(func() { db.Where("story_id=?", id).Delete(&Page{}); db.Unscoped().Delete(&Story{}, id) })
	if code, _ = call("GET", "/v1/stories/"+id, nil, "", ""); code != 404 {
		t.Fatalf("draft exposed: %d", code)
	}
	if code, _ = call("POST", "/v1/admin/stories/"+id+"/publish", map[string]any{}, token, "\"1\""); code != 422 {
		t.Fatalf("invalid publish: %d", code)
	}
	cover := Asset{Type: "image", URL: "https://example.test/cover.webp", MIME: "image/webp"}
	image := Asset{Type: "image", URL: "https://example.test/page.webp", MIME: "image/webp"}
	db.Create(&cover)
	db.Create(&image)
	t.Cleanup(func() { db.Delete(&cover); db.Delete(&image) })
	code, out = call("PATCH", "/v1/admin/stories/"+id, map[string]any{"coverAssetId": strconv.FormatUint(cover.ID, 10)}, token, "\"1\"")
	if code != 200 {
		t.Fatalf("cover: %d %v", code, out)
	}
	code, out = call("POST", "/v1/admin/stories/"+id+"/pages", map[string]any{"storyZh": "你好。", "imageAssetId": strconv.FormatUint(image.ID, 10)}, token, "\"2\"")
	if code != 201 {
		t.Fatalf("page: %d %v", code, out)
	}
	if code, _ = call("POST", "/v1/admin/stories/"+id+"/publish", map[string]any{}, token, "\"2\""); code != 409 {
		t.Fatalf("revision conflict: %d", code)
	}
	if code, out = call("POST", "/v1/admin/stories/"+id+"/publish", map[string]any{}, token, "\"3\""); code != 200 {
		t.Fatalf("publish: %d %v", code, out)
	}
	var published Story
	if e = db.First(&published, id).Error; e != nil || published.PublishedAt == nil {
		t.Fatalf("published story missing timestamp: %v", e)
	}
	older := published.PublishedAt.Add(-time.Second)
	next := Story{ID: 900001, Status: "published", Revision: 1, TitleZh: "下一本", PublishedAt: &older}
	if e = db.Create(&next).Error; e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Unscoped().Delete(&next) })
	if code, out = call("GET", "/v1/stories/"+id, nil, "", ""); code != 200 || out["data"].(map[string]any)["cover"] != "https://example.test/cover.webp" {
		t.Fatalf("public detail: %d %v", code, out)
	}
	if out["data"].(map[string]any)["nextStoryId"] != strconv.FormatUint(next.ID, 10) {
		t.Fatalf("next story ID: %v", out)
	}
	if code, _ = call("PATCH", "/v1/admin/stories/"+id, map[string]any{"titleZh": "编辑"}, token, "\"4\""); code != 409 {
		t.Fatalf("published edit: %d", code)
	}
	if code, _ = call("POST", "/v1/admin/stories/"+id+"/unpublish", map[string]any{"reason": "测试"}, token, ""); code != 200 {
		t.Fatalf("unpublish: %d", code)
	}
	if code, _ = call("GET", "/v1/stories/"+id, nil, "", ""); code != 404 {
		t.Fatalf("unpublished exposed: %d", code)
	}
}
