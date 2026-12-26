package api

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestUserManagement(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration test")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = Migrate(db); err != nil {
		t.Fatal(err)
	}
	cfg := Config{JWTSecret: "12345678901234567890123456789012", UploadDir: t.TempDir()}
	router := NewRouter(db, cfg)
	now := time.Now()
	story := Story{Status: "published", TitleZh: "用户管理测试", PublishedAt: &now}
	owner := Operator{Account: "owner-users-" + strconv.FormatInt(now.UnixNano(), 10) + "@test.local", Role: "owner", Active: true}
	support := Operator{Account: "support-users-" + strconv.FormatInt(now.UnixNano(), 10) + "@test.local", Role: "support", Active: true}
	user := User{OpenID: "user-management-" + strconv.FormatInt(now.UnixNano(), 10), Nickname: "测试读者"}
	for _, item := range []any{&story, &owner, &support, &user} {
		if err := db.Create(item).Error; err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		db.Where("user_id = ?", user.ID).Delete(&Favorite{})
		db.Where("user_id = ?", user.ID).Delete(&ReadingHistory{})
		db.Where("user_id = ?", user.ID).Delete(&LearningProgress{})
		db.Where("resource_type = ? AND resource_id = ?", "user", strconv.FormatUint(user.ID, 10)).Delete(&AuditLog{})
		db.Unscoped().Delete(&story)
		db.Delete(&owner)
		db.Delete(&support)
		db.Delete(&user)
	})
	if err := db.Create(&Page{StoryID: story.ID, PageNum: 1, StoryZh: "测试页"}).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Where("story_id = ?", story.ID).Delete(&Page{}) })
	if err := db.Create(&Favorite{UserID: user.ID, StoryID: story.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&ReadingHistory{UserID: user.ID, StoryID: story.ID, LastPage: 1, LastReadAt: now, CompletedAt: &now}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&LearningProgress{UserID: user.ID, CharacterID: 999999}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&Feedback{UserID: &user.ID, Type: "other", Content: "test", Status: "new"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&story).Updates(map[string]any{"favorite_count": 1, "completion_count": 1}).Error; err != nil {
		t.Fatal(err)
	}
	ownerToken, _ := (&Server{Config: cfg}).sign(owner.ID, "admin", time.Hour)
	supportToken, _ := (&Server{Config: cfg}).sign(support.ID, "admin", time.Hour)
	miniToken, _ := (&Server{Config: cfg}).sign(user.ID, "mini", time.Hour)
	miniRefreshToken, _ := (&Server{Config: cfg}).sign(user.ID, "mini-refresh", time.Hour)
	call := func(method, path, token string, body any) (int, map[string]any) {
		t.Helper()
		data, _ := json.Marshal(body)
		req := httptest.NewRequest(method, path, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		var result map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &result)
		return w.Code, result
	}
	id := strconv.FormatUint(user.ID, 10)
	if code, out := call("GET", "/v1/admin/users?q="+id, supportToken, nil); code != 200 || len(out["data"].([]any)) != 1 {
		t.Fatalf("search by ID: %d %v", code, out)
	}
	if code, out := call("GET", "/v1/admin/users/"+id, supportToken, nil); code != 200 || out["data"].(map[string]any)["completedCount"] != float64(1) {
		t.Fatalf("detail: %d %v", code, out)
	}
	if code, out := call("GET", "/v1/admin/users/"+id+"/favorites", supportToken, nil); code != 200 || len(out["data"].([]any)) != 1 {
		t.Fatalf("favorites: %d %v", code, out)
	}
	if code, out := call("GET", "/v1/admin/users/"+id+"/reading-history", supportToken, nil); code != 200 || out["data"].([]any)[0].(map[string]any)["completedAt"] == nil {
		t.Fatalf("history: %d %v", code, out)
	}
	if code, _ := call("DELETE", "/v1/admin/users/"+id, supportToken, nil); code != 403 {
		t.Fatalf("support delete: %d", code)
	}
	if code, _ := call("DELETE", "/v1/admin/users/"+id, ownerToken, nil); code != 204 {
		t.Fatalf("owner delete: %d", code)
	}
	if code, _ := call("GET", "/v1/user/favorites", miniToken, nil); code != 401 {
		t.Fatalf("old mini token: %d", code)
	}
	if code, _ := call("POST", "/v1/auth/refresh", "", map[string]any{"refresh_token": miniRefreshToken}); code != 401 {
		t.Fatalf("old refresh token: %d", code)
	}
	if code, _ := call("POST", "/v1/feedback", miniToken, map[string]any{"type": "other", "content": "deleted user feedback"}); code != 401 {
		t.Fatalf("old feedback token: %d", code)
	}
	if code, _ := call("PUT", "/v1/user/favorites/"+strconv.FormatUint(story.ID, 10), miniToken, nil); code != 401 {
		t.Fatalf("old mini write: %d", code)
	}
	if code, _ := call("GET", "/v1/admin/users/"+id, ownerToken, nil); code != 404 {
		t.Fatalf("deleted detail: %d", code)
	}
	if code, _ := call("DELETE", "/v1/admin/users/"+id, ownerToken, nil); code != 404 {
		t.Fatalf("repeat delete: %d", code)
	}
	var updated Story
	if err := db.First(&updated, story.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.FavoriteCount != 0 || updated.CompletionCount != 0 {
		t.Fatalf("story counters: %+v", updated)
	}
	for _, model := range []any{&Favorite{}, &ReadingHistory{}, &LearningProgress{}} {
		var count int64
		db.Model(model).Where("user_id = ?", user.ID).Count(&count)
		if count != 0 {
			t.Fatalf("user record remains: %T", model)
		}
	}
	var feedback Feedback
	if err := db.Where("content = ?", "test").Order("id desc").First(&feedback).Error; err != nil {
		t.Fatal(err)
	}
	if feedback.UserID != nil {
		t.Fatal("feedback still linked")
	}
	db.Delete(&feedback)
}
