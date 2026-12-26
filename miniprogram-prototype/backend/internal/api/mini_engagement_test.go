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

func TestMiniEngagementCounts(t *testing.T) {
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
	story := Story{Status: "published", TitleZh: "互动计数测试", PublishedAt: &now}
	if err = db.Create(&story).Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&Page{StoryID: story.ID, PageNum: 1, StoryZh: "第一页"}).Error; err != nil {
		t.Fatal(err)
	}
	u1 := User{OpenID: "engagement-1-" + strconv.FormatInt(now.UnixNano(), 10)}
	u2 := User{OpenID: "engagement-2-" + strconv.FormatInt(now.UnixNano(), 10)}
	if err = db.Create(&u1).Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&u2).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Where("story_id = ?", story.ID).Delete(&Favorite{})
		db.Where("story_id = ?", story.ID).Delete(&ReadingHistory{})
		db.Where("user_id IN ?", []uint64{u1.ID, u2.ID}).Delete(&UserCharacterMastery{})
		db.Where("user_id IN ?", []uint64{u1.ID, u2.ID}).Delete(&UserNotification{})
		db.Where("user_id IN ?", []uint64{u1.ID, u2.ID}).Delete(&UserAchievement{})
		db.Where("user_id IN ?", []uint64{u1.ID, u2.ID}).Delete(&UserStudyDaily{})
		db.Where("story_id = ?", story.ID).Delete(&Page{})
		db.Unscoped().Delete(&story)
		db.Delete(&u1)
		db.Delete(&u2)
	})
	token1, _ := (&Server{Config: cfg}).sign(u1.ID, "mini", time.Hour)
	token2, _ := (&Server{Config: cfg}).sign(u2.ID, "mini", time.Hour)
	call := func(method, path, token string, body any) (int, map[string]any) {
		t.Helper()
		data, _ := json.Marshal(body)
		req := httptest.NewRequest(method, path, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return w.Code, out
	}
	path := "/v1/user/favorites/" + strconv.FormatUint(story.ID, 10)
	historyPath := "/v1/user/history"
	progress := "/v1/user/stories/" + strconv.FormatUint(story.ID, 10) + "/progress"
	if code, _ := call("PUT", path, "", nil); code != 401 {
		t.Fatalf("favorite without login: %d", code)
	}
	if code, _ := call("PUT", progress, "", map[string]any{"lastPage": 1, "completed": true}); code != 401 {
		t.Fatalf("progress without login: %d", code)
	}
	if code, _ := call("GET", historyPath, "", nil); code != 401 {
		t.Fatalf("history without login: %d", code)
	}
	if code, _ := call("DELETE", historyPath, "", nil); code != 401 {
		t.Fatalf("clear history without login: %d", code)
	}
	if code, _ := call("GET", "/v1/user/learning", "", nil); code != 401 {
		t.Fatalf("learning without login: %d", code)
	}
	if code, _ := call("POST", "/v1/user/learning/time", "", map[string]any{"seconds": 60}); code != 401 {
		t.Fatalf("study time without login: %d", code)
	}
	if code, _ := call("PUT", progress, token1, map[string]any{"lastPage": 0, "completed": true}); code != 400 {
		t.Fatalf("early completion: %d", code)
	}
	for i := 0; i < 2; i++ {
		if code, out := call("PUT", path, token1, nil); code != 200 || out["data"].(map[string]any)["favoriteCount"] != float64(1) {
			t.Fatalf("favorite #%d: %d %v", i, code, out)
		}
		if code, out := call("PUT", progress, token1, map[string]any{"lastPage": 1, "completed": true}); code != 200 || out["data"].(map[string]any)["completionCount"] != float64(1) {
			t.Fatalf("completion #%d: %d %v", i, code, out)
		}
	}
	if code, out := call("GET", historyPath, token1, nil); code != 200 || len(out["data"].([]any)) != 1 {
		t.Fatalf("reading history: %d %v", code, out)
	} else {
		item := out["data"].([]any)[0].(map[string]any)
		if item["storyId"] != strconv.FormatUint(story.ID, 10) || item["progress"] != float64(100) || item["currentPage"] != float64(1) {
			t.Fatalf("reading history item: %v", item)
		}
	}
	if code, out := call("GET", historyPath, token2, nil); code != 200 || len(out["data"].([]any)) != 0 {
		t.Fatalf("reading history isolation: %d %v", code, out)
	}
	if code, out := call("PUT", "/v1/user/learning/%E6%B0%B4", token1, map[string]any{"mastery": 3}); code != 200 || out["data"].(map[string]any)["mastery"] != float64(3) {
		t.Fatalf("save mastery: %d %v", code, out)
	}
	if code, out := call("GET", "/v1/user/learning", token1, nil); code != 200 || len(out["data"].(map[string]any)["characters"].([]any)) != 1 {
		t.Fatalf("learning list: %d %v", code, out)
	}
	if code, out := call("GET", "/v1/user/learning", token2, nil); code != 200 || len(out["data"].(map[string]any)["characters"].([]any)) != 0 {
		t.Fatalf("learning isolation: %d %v", code, out)
	}
	for _, seconds := range []int{60, 15} {
		if code, _ := call("POST", "/v1/user/learning/time", token1, map[string]any{"seconds": seconds}); code != 200 {
			t.Fatalf("save study time: %d", code)
		}
	}
	if code, out := call("GET", "/v1/user/learning", token1, nil); code != 200 || out["data"].(map[string]any)["studySeconds"] != float64(75) {
		t.Fatalf("study time total: %d %v", code, out)
	}
	if code, _ := call("POST", "/v1/user/learning/time", token1, map[string]any{"seconds": 0}); code != 400 {
		t.Fatalf("invalid study time: %d", code)
	}
	if code, out := call("GET", "/v1/user/achievements", token1, nil); code != 200 || out["data"].(map[string]any)["totalAchievements"] != float64(3) {
		t.Fatalf("achievements: %d %v", code, out)
	}
	if code, out := call("POST", "/v1/user/achievements/check", token1, map[string]any{"action": "story_completed"}); code != 200 || len(out["data"].(map[string]any)["newAchievements"].([]any)) != 1 {
		t.Fatalf("new achievement: %d %v", code, out)
	}
	if code, out := call("POST", "/v1/user/achievements/check", token1, map[string]any{"action": "story_completed"}); code != 200 || out["data"].(map[string]any)["hasNewAchievements"] != false {
		t.Fatalf("achievement should only unlock once: %d %v", code, out)
	}
	if code, _ := call("POST", "/v1/user/notifications", token1, map[string]any{"id": "completed-test", "title": "完成绘本", "storyId": "1"}); code != 200 {
		t.Fatalf("save notification: %d", code)
	}
	if code, out := call("GET", "/v1/user/notifications", token1, nil); code != 200 || len(out["data"].([]any)) != 1 {
		t.Fatalf("notification list: %d %v", code, out)
	}
	if code, _ := call("PUT", "/v1/user/notifications/completed-test/read", token1, nil); code != 200 {
		t.Fatalf("mark notification read: %d", code)
	}
	if code, out := call("GET", "/v1/user/notifications", token2, nil); code != 200 || len(out["data"].([]any)) != 0 {
		t.Fatalf("notification isolation: %d %v", code, out)
	}
	if code, out := call("DELETE", historyPath, token1, nil); code != 200 || out["data"].(map[string]any)["cleared"] != true {
		t.Fatalf("clear reading history: %d %v", code, out)
	}
	if code, out := call("GET", historyPath, token1, nil); code != 200 || len(out["data"].([]any)) != 0 {
		t.Fatalf("history not cleared: %d %v", code, out)
	}
	if code, out := call("GET", "/v1/user/favorites", token1, nil); code != 200 || len(out["data"].([]any)) != 1 {
		t.Fatalf("favorite list: %d %v", code, out)
	}
	if code, out := call("GET", "/v1/user/favorites", token2, nil); code != 200 || len(out["data"].([]any)) != 0 {
		t.Fatalf("favorite isolation: %d %v", code, out)
	}
	if code, out := call("PUT", path, token2, nil); code != 200 || out["data"].(map[string]any)["favoriteCount"] != float64(2) {
		t.Fatalf("second account favorite: %d %v", code, out)
	}
	for i := 0; i < 2; i++ {
		if code, out := call("DELETE", path, token1, nil); code != 200 || out["data"].(map[string]any)["favoriteCount"] != float64(1) {
			t.Fatalf("unfavorite #%d: %d %v", i, code, out)
		}
	}
	if code, out := call("GET", "/v1/stories/"+strconv.FormatUint(story.ID, 10), "", nil); code != 200 || out["data"].(map[string]any)["completionCount"] != float64(1) || out["data"].(map[string]any)["favoriteCount"] != float64(1) {
		t.Fatalf("public counts: %d %v", code, out)
	}
}
