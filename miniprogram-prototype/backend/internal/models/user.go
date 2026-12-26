package models

import (
	"time"
)

// User 用户模型
type User struct {
	ID          int64      `json:"id" gorm:"primaryKey"`
	OpenID      string     `json:"openid" gorm:"type:varchar(64);unique;not null;index"`
	UnionID     string     `json:"unionid" gorm:"type:varchar(64)"`
	Nickname    string     `json:"nickname" gorm:"type:varchar(100)"`
	AvatarURL   string     `json:"avatar_url" gorm:"type:varchar(500)"`
	Age         int        `json:"age" gorm:"index"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	LastLoginAt *time.Time `json:"last_login_at"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// UserFavorite 用户收藏模型
type UserFavorite struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	UserID    int64     `json:"user_id" gorm:"not null;index;uniqueIndex:idx_user_story"`
	StoryID   int64     `json:"story_id" gorm:"not null;index;uniqueIndex:idx_user_story"`
	CreatedAt time.Time `json:"created_at" gorm:"index:idx_user_time"`

	// 关联
	Story Story `json:"story,omitempty" gorm:"foreignKey:StoryID"`
}

// TableName 指定表名
func (UserFavorite) TableName() string {
	return "user_favorites"
}

// UserReadingHistory 阅读历史模型
type UserReadingHistory struct {
	ID            int64     `json:"id" gorm:"primaryKey"`
	UserID        int64     `json:"user_id" gorm:"not null;index;uniqueIndex:idx_user_story"`
	StoryID       int64     `json:"story_id" gorm:"not null;index;uniqueIndex:idx_user_story"`
	LastPage      int       `json:"last_page" gorm:"default:1"`
	ReadCount     int       `json:"read_count" gorm:"default:1"`
	TotalDuration int       `json:"total_duration" gorm:"default:0"`
	LastReadAt    time.Time `json:"last_read_at" gorm:"index:idx_user_time"`
	CreatedAt     time.Time `json:"created_at"`

	// 关联
	Story Story `json:"story,omitempty" gorm:"foreignKey:StoryID"`
}

// TableName 指定表名
func (UserReadingHistory) TableName() string {
	return "user_reading_history"
}

// UserLearningProgress 学习进度模型
type UserLearningProgress struct {
	ID           int64      `json:"id" gorm:"primaryKey"`
	UserID       int64      `json:"user_id" gorm:"not null;index;uniqueIndex:idx_user_char"`
	CharacterID  int64      `json:"character_id" gorm:"not null;index;uniqueIndex:idx_user_char"`
	LearnedAt    time.Time  `json:"learned_at"`
	ReviewCount  int        `json:"review_count" gorm:"default:0"`
	MasteryLevel int        `json:"mastery_level" gorm:"default:1;index"`
	LastReviewAt *time.Time `json:"last_review_at"`

	// 关联
	Character Character `json:"character,omitempty" gorm:"foreignKey:CharacterID"`
}

// TableName 指定表名
func (UserLearningProgress) TableName() string {
	return "user_learning_progress"
}

// Achievement 成就模型
type Achievement struct {
	ID            int64     `json:"id" gorm:"primaryKey"`
	Code          string    `json:"code" gorm:"type:varchar(50);unique;not null;index"`
	NameZh        string    `json:"name_zh" gorm:"type:varchar(100);not null"`
	NameEn        string    `json:"name_en" gorm:"type:varchar(100);not null"`
	DescriptionZh string    `json:"description_zh" gorm:"type:text"`
	DescriptionEn string    `json:"description_en" gorm:"type:text"`
	IconURL       string    `json:"icon_url" gorm:"type:varchar(500)"`
	Requirement   string    `json:"requirement" gorm:"type:jsonb;not null"`
	Category      string    `json:"category" gorm:"type:varchar(50);index"`
	Points        int       `json:"points" gorm:"default:0"`
	CreatedAt     time.Time `json:"created_at"`
}

// TableName 指定表名
func (Achievement) TableName() string {
	return "achievements"
}

// UserAchievement 用户成就模型
type UserAchievement struct {
	ID            int64     `json:"id" gorm:"primaryKey"`
	UserID        int64     `json:"user_id" gorm:"not null;index;uniqueIndex:idx_user_achievement"`
	AchievementID int64     `json:"achievement_id" gorm:"not null;index;uniqueIndex:idx_user_achievement"`
	UnlockedAt    time.Time `json:"unlocked_at" gorm:"index"`

	// 关联
	Achievement Achievement `json:"achievement,omitempty" gorm:"foreignKey:AchievementID"`
}

// TableName 指定表名
func (UserAchievement) TableName() string {
	return "user_achievements"
}

// UserStats 用户统计
type UserStats struct {
	TotalReadStories   int `json:"total_read_stories"`
	TotalFavorites     int `json:"total_favorites"`
	TotalLearnedChars  int `json:"total_learned_chars"`
	TotalReadCount     int `json:"total_read_count"`
	TotalDuration      int `json:"total_duration_seconds"`
	TotalAchievements  int `json:"total_achievements"`
}
