package api

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPublishedPageCreatesPublicCharacter(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration test")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	char := "测"
	story := Story{TitleZh: "汉字接口测试", Status: "published", PublishedAt: func() *time.Time { now := time.Now(); return &now }()}
	if err := db.Create(&story).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Unscoped().Where("story_id = ?", story.ID).Delete(&Page{})
		db.Unscoped().Delete(&story)
	})
	page := Page{StoryID: story.ID, PageNum: 1, StoryZh: "测试", LearningChar: char, LearningPinyin: "cè", LearningMeaning: "test"}
	if err := db.Create(&page).Error; err != nil {
		t.Fatal(err)
	}
	router := NewRouter(db, Config{JWTSecret: strings.Repeat("x", 32), UploadDir: t.TempDir()})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/v1/characters", nil))
	if w.Code != 200 {
		t.Fatalf("characters status %d: %s", w.Code, w.Body.String())
	}
	var response struct {
		Data []Character `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	for _, item := range response.Data {
		if item.Char == char {
			if item.Pinyin != "cè" || item.Meaning != "test" {
				t.Fatalf("page metadata lost: %+v", item)
			}
			return
		}
	}
	t.Fatal("published page character missing")
}

func TestPublicCharactersWithDifferentStoryStatesAndAudio(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration test")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	createStory := func(title, status string, pages ...Page) Story {
		t.Helper()
		story := Story{TitleZh: title, Status: status}
		if err := db.Create(&story).Error; err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			db.Unscoped().Where("story_id = ?", story.ID).Delete(&Page{})
			db.Unscoped().Delete(&story)
		})
		for i := range pages {
			pages[i].StoryID = story.ID
			pages[i].PageNum = i + 1
			if err := db.Create(&pages[i]).Error; err != nil {
				t.Fatal(err)
			}
		}
		return story
	}

	createStory("第一本", "published",
		Page{LearningChar: "甲", LearningPinyin: "jiǎ", LearningMeaning: "first"},
		Page{LearningChar: "乙", LearningPinyin: "yǐ", LearningMeaning: "second"})
	createStory("第二本", "published",
		Page{LearningChar: "甲", LearningPinyin: "jiǎ", LearningMeaning: "duplicate"},
		Page{LearningChar: "丙", LearningPinyin: "bǐng", LearningMeaning: "third"},
		Page{LearningChar: ""})
	createStory("草稿", "draft", Page{LearningChar: "丁"})
	deleted := createStory("已删除", "published", Page{LearningChar: "戊"})
	if err := db.Delete(&deleted).Error; err != nil {
		t.Fatal(err)
	}

	curated := Character{Char: "甲", Pinyin: "jiǎ", Meaning: "curated first", AudioURL: "https://example.test/jia.mp3"}
	if err := db.Create(&curated).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Unscoped().Delete(&curated) })

	router := NewRouter(db, Config{JWTSecret: strings.Repeat("x", 32), UploadDir: t.TempDir()})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/v1/characters", nil))
	if w.Code != 200 {
		t.Fatalf("characters status %d: %s", w.Code, w.Body.String())
	}
	var response struct {
		Data []Character `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Data) != 3 {
		t.Fatalf("want 3 unique published characters, got %d: %+v", len(response.Data), response.Data)
	}
	byChar := make(map[string]Character)
	for _, item := range response.Data {
		if _, exists := byChar[item.Char]; exists {
			t.Fatalf("duplicate character %q", item.Char)
		}
		byChar[item.Char] = item
	}
	for _, char := range []string{"甲", "乙", "丙"} {
		if _, exists := byChar[char]; !exists {
			t.Errorf("published character %q missing", char)
		}
	}
	for _, char := range []string{"丁", "戊", ""} {
		if _, exists := byChar[char]; exists {
			t.Errorf("unpublished or blank character %q leaked", char)
		}
	}
	if got := byChar["甲"]; got.Meaning != "curated first" || got.AudioURL != "https://example.test/jia.mp3" {
		t.Errorf("curated metadata or audio lost: %+v", got)
	}
	if got := byChar["乙"]; got.Pinyin != "yǐ" || got.Meaning != "second" || got.AudioURL != "" {
		t.Errorf("page metadata or missing-audio state incorrect: %+v", got)
	}
}
