package models

import (
	"time"

	"github.com/lib/pq"
)

// Story 绘本模型
type Story struct {
	ID                  int64          `json:"id" gorm:"primaryKey"`
	TitleZh             string         `json:"title_zh" gorm:"type:varchar(200);not null"`
	TitleEn             string         `json:"title_en" gorm:"type:varchar(200);not null"`
	Style               string         `json:"style" gorm:"type:varchar(50);not null;index"`
	Scene               string         `json:"scene" gorm:"type:varchar(50);not null;index"`
	Character           string         `json:"character" gorm:"type:varchar(50);not null;index"`
	AgeMin              int            `json:"age_min" gorm:"not null;index:idx_age"`
	AgeMax              int            `json:"age_max" gorm:"not null;index:idx_age"`
	TotalPages          int            `json:"total_pages" gorm:"not null"`
	Theme               string         `json:"theme" gorm:"type:varchar(100);index"`
	Tags                pq.StringArray `json:"tags" gorm:"type:text[]"`
	ViewCount           int            `json:"view_count" gorm:"default:0;index:idx_view_count"`
	FavoriteCount       int            `json:"favorite_count" gorm:"default:0;index:idx_favorite_count"`
	SummaryZh           string         `json:"summary_zh" gorm:"type:text"`
	SummaryEn           string         `json:"summary_en" gorm:"type:text"`
	CoreValue           string         `json:"core_value" gorm:"type:varchar(200)"`
	ExtensionActivities string         `json:"extension_activities" gorm:"type:jsonb"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`

	// 关联
	Pages []Page `json:"pages,omitempty" gorm:"foreignKey:StoryID"`
}

// TableName 指定表名
func (Story) TableName() string {
	return "stories"
}

// Page 绘本页面模型
type Page struct {
	ID               int64     `json:"id" gorm:"primaryKey"`
	StoryID          int64     `json:"story_id" gorm:"not null;index"`
	PageNum          int       `json:"page_num" gorm:"not null"`
	StoryZh          string    `json:"story_zh" gorm:"type:text;not null"`
	StoryEn          string    `json:"story_en" gorm:"type:text;not null"`
	Pinyin           string    `json:"pinyin" gorm:"type:text;not null"`
	LearningChar     string    `json:"learning_char" gorm:"type:varchar(10);not null;index"`
	LearningPinyin   string    `json:"learning_pinyin" gorm:"type:varchar(20);not null"`
	LearningMeaning  string    `json:"learning_meaning" gorm:"type:varchar(100);not null"`
	LearningExtended string    `json:"learning_extended" gorm:"type:jsonb"`
	ImagePrompt      string    `json:"image_prompt" gorm:"type:text"`
	ImageURL         string    `json:"image_url" gorm:"type:varchar(500)"`
	AudioZhURL       string    `json:"audio_zh_url" gorm:"type:varchar(500)"`
	AudioEnURL       string    `json:"audio_en_url" gorm:"type:varchar(500)"`
	CreatedAt        time.Time `json:"created_at"`
}

// TableName 指定表名
func (Page) TableName() string {
	return "pages"
}

// Character 汉字模型
type Character struct {
	ID         int64     `json:"id" gorm:"primaryKey"`
	Char       string    `json:"char" gorm:"type:varchar(10);unique;not null;index"`
	Pinyin     string    `json:"pinyin" gorm:"type:varchar(20);not null"`
	Meaning    string    `json:"meaning" gorm:"type:varchar(200);not null"`
	HSKLevel   int       `json:"hsk_level" gorm:"index"`
	Strokes    int       `json:"strokes"`
	Radical    string    `json:"radical" gorm:"type:varchar(10)"`
	StoryCount int       `json:"story_count" gorm:"default:0;index"`
	CreatedAt  time.Time `json:"created_at"`
}

// TableName 指定表名
func (Character) TableName() string {
	return "characters"
}

// StoryListResponse 绘本列表响应
type StoryListResponse struct {
	Total   int64   `json:"total"`
	Page    int     `json:"page"`
	PerPage int     `json:"per_page"`
	Stories []Story `json:"stories"`
}

// StoryDetailResponse 绘本详情响应
type StoryDetailResponse struct {
	Story
	IsFavorited bool `json:"is_favorited"`
	ReadCount   int  `json:"read_count"`
}
