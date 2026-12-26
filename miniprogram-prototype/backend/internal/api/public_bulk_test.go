package api

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPublicEndpointsWithHundredsOfStoriesAndPages(t *testing.T) {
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

	const publishedCount, draftCount, deletedCount, pagesPerStory = 120, 20, 10, 5
	prefix := fmt.Sprintf("批量接口验证%d-", time.Now().UnixNano())
	now := time.Now()
	stories := make([]Story, 0, publishedCount+draftCount+deletedCount)
	for i := 0; i < publishedCount+draftCount+deletedCount; i++ {
		status := "published"
		if i >= publishedCount && i < publishedCount+draftCount {
			status = "draft"
		}
		story := Story{TitleZh: fmt.Sprintf("%s%03d", prefix, i+1), Status: status,
			StyleCode: []string{"bulk-a", "bulk-b"}[i%2], AgeMin: 3, AgeMax: 6}
		if status == "published" {
			publishedAt := now.Add(time.Duration(i) * time.Second)
			story.PublishedAt = &publishedAt
		}
		stories = append(stories, story)
	}
	if err := db.CreateInBatches(&stories, 50).Error; err != nil {
		t.Fatal(err)
	}
	storyIDs := make([]uint64, len(stories))
	for i, story := range stories {
		storyIDs[i] = story.ID
	}
	t.Cleanup(func() {
		db.Unscoped().Where("story_id IN ?", storyIDs).Delete(&Page{})
		db.Unscoped().Where("id IN ?", storyIDs).Delete(&Story{})
	})
	pages := make([]Page, 0, len(stories)*pagesPerStory)
	for i, story := range stories {
		for pageNum := 1; pageNum <= pagesPerStory; pageNum++ {
			char := rune(0x4e00 + (i*pagesPerStory+pageNum-1)%180)
			if i >= publishedCount {
				char = rune(0x7000 + i - publishedCount)
			}
			pages = append(pages, Page{StoryID: story.ID, PageNum: pageNum,
				StoryZh: "批量页面", LearningChar: string(char), LearningPinyin: "test", LearningMeaning: "test"})
		}
	}
	if err := db.CreateInBatches(&pages, 100).Error; err != nil {
		t.Fatal(err)
	}
	deletedStories := stories[publishedCount+draftCount:]
	if err := db.Delete(&deletedStories).Error; err != nil {
		t.Fatal(err)
	}

	router := NewRouter(db, Config{JWTSecret: strings.Repeat("x", 32), UploadDir: t.TempDir()})
	get := func(path string) (int, []byte) {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w.Code, w.Body.Bytes()
	}
	for _, page := range []int{1, 2, 6, 7} {
		path := fmt.Sprintf("/v1/stories?q=%s&page=%d&pageSize=20", url.QueryEscape(prefix), page)
		code, body := get(path)
		if code != 200 {
			t.Fatalf("story list page %d: %d %s", page, code, body)
		}
		var response struct {
			Data       []Story `json:"data"`
			Pagination struct {
				Total      int `json:"total"`
				TotalPages int `json:"totalPages"`
			} `json:"pagination"`
		}
		if err := json.Unmarshal(body, &response); err != nil {
			t.Fatal(err)
		}
		wantCount := 20
		if page == 7 {
			wantCount = 0
		}
		if response.Pagination.Total != publishedCount || response.Pagination.TotalPages != 6 || len(response.Data) != wantCount {
			t.Fatalf("story page %d: pagination=%+v count=%d", page, response.Pagination, len(response.Data))
		}
	}
	code, body := get("/v1/stories?q=" + url.QueryEscape(prefix) + "&styleCode=bulk-a&pageSize=100")
	if code != 200 || !strings.Contains(string(body), `"total":60`) {
		t.Fatalf("style filter did not return 60 published stories: %d %s", code, body)
	}
	code, body = get(fmt.Sprintf("/v1/stories/%d", stories[0].ID))
	if code != 200 {
		t.Fatalf("published detail: %d %s", code, body)
	}
	var detail struct {
		Data struct {
			Pages []Page `json:"pages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &detail); err != nil || len(detail.Data.Pages) != pagesPerStory {
		t.Fatalf("published detail pages: %v %s", err, body)
	}
	for _, story := range []Story{stories[publishedCount], stories[publishedCount+draftCount]} {
		code, _ = get(fmt.Sprintf("/v1/stories/%d", story.ID))
		if code != 404 {
			t.Fatalf("draft or deleted story %d was public: %d", story.ID, code)
		}
	}
	code, body = get("/v1/characters")
	if code != 200 {
		t.Fatalf("character list: %d %s", code, body)
	}
	var chars struct {
		Data []Character `json:"data"`
	}
	if err := json.Unmarshal(body, &chars); err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for _, char := range chars.Data {
		if seen[char.Char] {
			t.Fatalf("duplicate character %q", char.Char)
		}
		seen[char.Char] = true
	}
	for i := 0; i < 180; i++ {
		if !seen[string(rune(0x4e00+i))] {
			t.Fatalf("published character %d missing", i)
		}
	}
	for i := 0; i < draftCount+deletedCount; i++ {
		if seen[string(rune(0x7000+i))] {
			t.Fatalf("draft or deleted character %d was public", i)
		}
	}
}
