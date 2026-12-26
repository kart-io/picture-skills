package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Config struct {
	DatabaseURL, JWTSecret, AdminAccount, AdminPassword, WechatAppID, WechatSecret, PublicBaseURL, UploadDir string
	AssetStorage, OSSEndpoint, OSSAccessKeyID, OSSAccessKeySecret, OSSBucketName, OSSCDNDomain               string
}

func ConfigFromEnv() (Config, error) {
	c := Config{DatabaseURL: os.Getenv("DATABASE_URL"), JWTSecret: os.Getenv("JWT_SECRET"), AdminAccount: os.Getenv("ADMIN_BOOTSTRAP_ACCOUNT"), AdminPassword: os.Getenv("ADMIN_BOOTSTRAP_PASSWORD"), WechatAppID: os.Getenv("WECHAT_APPID"), WechatSecret: os.Getenv("WECHAT_SECRET"), PublicBaseURL: os.Getenv("PUBLIC_BASE_URL"), UploadDir: os.Getenv("UPLOAD_DIR"), AssetStorage: env("ASSET_STORAGE", "auto"), OSSEndpoint: os.Getenv("OSS_ENDPOINT"), OSSAccessKeyID: os.Getenv("OSS_ACCESS_KEY_ID"), OSSAccessKeySecret: os.Getenv("OSS_ACCESS_KEY_SECRET"), OSSBucketName: os.Getenv("OSS_BUCKET_NAME"), OSSCDNDomain: os.Getenv("OSS_CDN_DOMAIN")}
	if c.DatabaseURL == "" {
		c.DatabaseURL = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", env("DB_HOST", "localhost"), env("DB_PORT", "5432"), env("DB_USER", "postgres"), os.Getenv("DB_PASSWORD"), env("DB_NAME", "picturebook"), env("DB_SSLMODE", "disable"))
	}
	if len(c.JWTSecret) < 32 {
		return c, errors.New("JWT_SECRET must be at least 32 characters")
	}
	if c.AssetStorage != "auto" && c.AssetStorage != "local" && c.AssetStorage != "oss" {
		return c, errors.New("ASSET_STORAGE must be auto, local or oss")
	}
	if c.AssetStorage == "oss" && (c.OSSEndpoint == "" || c.OSSAccessKeyID == "" || c.OSSAccessKeySecret == "" || c.OSSBucketName == "") {
		return c, errors.New("OSS_ENDPOINT, OSS_ACCESS_KEY_ID, OSS_ACCESS_KEY_SECRET and OSS_BUCKET_NAME are required when ASSET_STORAGE=oss")
	}
	if c.AssetStorage == "auto" && (c.OSSAccessKeyID == "") != (c.OSSAccessKeySecret == "") {
		return c, errors.New("OSS_ACCESS_KEY_ID and OSS_ACCESS_KEY_SECRET must be configured together")
	}
	if c.AssetStorage == "auto" && c.OSSAccessKeyID != "" && (c.OSSEndpoint == "" || c.OSSBucketName == "") {
		return c, errors.New("OSS_ENDPOINT and OSS_BUCKET_NAME are required when OSS credentials are configured")
	}
	if c.UploadDir == "" {
		c.UploadDir = "uploads"
	}
	return c, nil
}
func env(k, fallback string) string {
	if s := os.Getenv(k); s != "" {
		return s
	}
	return fallback
}

type Story struct {
	ID                  uint64          `json:"id,string" gorm:"primaryKey"`
	Revision            int             `json:"revision" gorm:"not null;default:1"`
	Status              string          `json:"status" gorm:"size:20;not null;index;default:draft"`
	TitleZh             string          `json:"titleZh" gorm:"size:200;not null"`
	TitleEn             string          `json:"titleEn" gorm:"size:200"`
	CoverAssetID        *uint64         `json:"coverAssetId,string,omitempty"`
	CoverURL            string          `json:"coverUrl"`
	StyleCode           string          `json:"styleCode" gorm:"size:50;index"`
	SceneCode           string          `json:"sceneCode" gorm:"size:50;index"`
	CharacterCode       string          `json:"characterCode" gorm:"size:50"`
	AgeMin              int             `json:"ageMin"`
	AgeMax              int             `json:"ageMax"`
	Theme               string          `json:"theme"`
	Tags                []string        `json:"tags" gorm:"serializer:json;type:jsonb"`
	SummaryZh           string          `json:"summaryZh"`
	SummaryEn           string          `json:"summaryEn"`
	SummaryImageAssetID *uint64         `json:"summaryImageAssetId,string,omitempty"`
	SummaryImageURL     string          `json:"summaryImageUrl"`
	CoreValue           string          `json:"coreValue"`
	ExtensionActivities json.RawMessage `json:"extensionActivities" gorm:"type:jsonb"`
	ViewCount           int64           `json:"viewCount"`
	CompletionCount     int64           `json:"completionCount" gorm:"not null;default:0"`
	FavoriteCount       int64           `json:"favoriteCount"`
	PublishedAt         *time.Time      `json:"publishedAt"`
	CreatedAt           time.Time       `json:"createdAt"`
	UpdatedAt           time.Time       `json:"updatedAt"`
	DeletedAt           gorm.DeletedAt  `json:"-" gorm:"index"`
}

func (Story) TableName() string { return "stories" }

type Page struct {
	ID               uint64          `json:"id,string" gorm:"primaryKey"`
	StoryID          uint64          `json:"-" gorm:"index;not null"`
	PageNum          int             `json:"pageNum"`
	StoryZh          string          `json:"storyZh"`
	StoryEn          string          `json:"storyEn"`
	Pinyin           string          `json:"pinyin"`
	LearningChar     string          `json:"learningChar"`
	LearningPinyin   string          `json:"learningPinyin"`
	LearningMeaning  string          `json:"learningMeaning"`
	LearningExtended json.RawMessage `json:"learningExtended" gorm:"type:jsonb"`
	ImagePrompt      string          `json:"imagePrompt"`
	ImageAssetID     *uint64         `json:"imageAssetId,string,omitempty"`
	ImageURL         string          `json:"imageUrl"`
	AudioZhAssetID   *uint64         `json:"audioZhAssetId,string,omitempty"`
	AudioZhURL       string          `json:"audioZhUrl"`
	AudioEnAssetID   *uint64         `json:"audioEnAssetId,string,omitempty"`
	AudioEnURL       string          `json:"audioEnUrl"`
	AudioZhStale     bool            `json:"audioZhStale"`
	AudioEnStale     bool            `json:"audioEnStale"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
}

func (Page) TableName() string { return "pages" }

type Operator struct {
	ID           uint64    `json:"id,string" gorm:"primaryKey"`
	Account      string    `json:"account" gorm:"uniqueIndex;not null"`
	Name         string    `json:"name"`
	Role         string    `json:"role"`
	Active       bool      `json:"active"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (Operator) TableName() string { return "admin_operators" }

type RefreshToken struct {
	ID         uint64 `gorm:"primaryKey"`
	OperatorID uint64 `gorm:"index"`
	TokenHash  string `gorm:"uniqueIndex"`
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	CreatedAt  time.Time
}

func (RefreshToken) TableName() string { return "admin_refresh_tokens" }

type AuditLog struct {
	ID           uint64    `json:"id,string" gorm:"primaryKey"`
	OperatorID   uint64    `json:"operatorId,string"`
	Action       string    `json:"action"`
	ResourceType string    `json:"resourceType"`
	ResourceID   string    `json:"resourceId"`
	Summary      string    `json:"summary"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (AuditLog) TableName() string { return "admin_audit_logs" }

type Asset struct {
	ID        uint64    `json:"id,string" gorm:"primaryKey"`
	Type      string    `json:"type"`
	URL       string    `json:"url"`
	MIME      string    `json:"mime"`
	Size      int64     `json:"size"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

func (Asset) TableName() string { return "assets" }

type Taxonomy struct {
	ID        uint64 `json:"-" gorm:"primaryKey"`
	Kind      string `json:"kind" gorm:"uniqueIndex:idx_taxonomy"`
	Code      string `json:"code" gorm:"uniqueIndex:idx_taxonomy"`
	NameZh    string `json:"nameZh"`
	NameEn    string `json:"nameEn"`
	Icon      string `json:"icon"`
	Color     string `json:"color"`
	Enabled   bool   `json:"enabled"`
	SortOrder int    `json:"sortOrder"`
}

func (Taxonomy) TableName() string { return "taxonomies" }

type FeaturedStory struct {
	ID        uint64 `gorm:"primaryKey"`
	StoryID   uint64 `json:"storyId,string" gorm:"uniqueIndex"`
	SortOrder int    `json:"sortOrder"`
}

func (FeaturedStory) TableName() string { return "featured_stories" }

type Character struct {
	ID        uint64    `json:"id,string" gorm:"primaryKey"`
	Char      string    `json:"char" gorm:"uniqueIndex"`
	Pinyin    string    `json:"pinyin"`
	Meaning   string    `json:"meaning"`
	AudioURL  string    `json:"audioUrl"`
	Radical   string    `json:"radical"`
	Strokes   int       `json:"strokes"`
	HSKLevel  int       `json:"hskLevel"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Character) TableName() string { return "characters" }

type User struct {
	ID          uint64     `json:"id,string" gorm:"primaryKey"`
	OpenID      string     `json:"-" gorm:"uniqueIndex"`
	UnionID     string     `json:"-"`
	Nickname    string     `json:"nickname"`
	AvatarURL   string     `json:"avatarUrl"`
	Age         int        `json:"age"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	LastLoginAt *time.Time `json:"lastLoginAt"`
}

func (User) TableName() string { return "users" }

type ReadingHistory struct {
	ID            uint64 `gorm:"primaryKey"`
	UserID        uint64 `gorm:"uniqueIndex:idx_history_user_story"`
	StoryID       uint64 `gorm:"uniqueIndex:idx_history_user_story"`
	LastPage      int
	ReadCount     int
	TotalDuration int
	LastReadAt    time.Time
	CompletedAt   *time.Time
	CreatedAt     time.Time
}

func (ReadingHistory) TableName() string { return "user_reading_history" }

type Favorite struct {
	ID        uint64 `gorm:"primaryKey"`
	UserID    uint64 `gorm:"uniqueIndex:idx_favorite_user_story"`
	StoryID   uint64 `gorm:"uniqueIndex:idx_favorite_user_story"`
	CreatedAt time.Time
}

func (Favorite) TableName() string { return "user_favorites" }

type LearningProgress struct {
	ID          uint64 `gorm:"primaryKey"`
	UserID      uint64 `gorm:"uniqueIndex:idx_learning_user_character"`
	CharacterID uint64 `gorm:"uniqueIndex:idx_learning_user_character"`
	LearnedAt   time.Time
}

func (LearningProgress) TableName() string { return "user_learning_progress" }

type UserCharacterMastery struct {
	ID        uint64    `json:"id,string" gorm:"primaryKey"`
	UserID    uint64    `json:"-" gorm:"uniqueIndex:idx_user_character_mastery"`
	Character string    `json:"character" gorm:"size:16;uniqueIndex:idx_user_character_mastery"`
	Mastery   int       `json:"mastery" gorm:"not null;default:0"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (UserCharacterMastery) TableName() string { return "user_character_mastery" }

type UserStudyDaily struct {
	ID        uint64 `gorm:"primaryKey"`
	UserID    uint64 `gorm:"uniqueIndex:idx_user_study_day"`
	Day       string `gorm:"size:10;uniqueIndex:idx_user_study_day"`
	Seconds   int64  `gorm:"not null;default:0"`
	UpdatedAt time.Time
}

func (UserStudyDaily) TableName() string { return "user_study_daily" }

type UserNotification struct {
	ID        uint64    `gorm:"primaryKey"`
	UserID    uint64    `gorm:"uniqueIndex:idx_user_notification"`
	NoticeID  string    `gorm:"size:160;uniqueIndex:idx_user_notification"`
	Title     string    `gorm:"size:200;not null"`
	Body      string    `gorm:"type:text"`
	StoryID   string    `gorm:"size:32"`
	Read      bool      `gorm:"not null;default:false"`
	CreatedAt time.Time `gorm:"not null"`
}

func (UserNotification) TableName() string { return "user_notifications" }

type UserAchievement struct {
	ID          uint64    `gorm:"primaryKey"`
	UserID      uint64    `gorm:"uniqueIndex:idx_mini_user_achievement"`
	Achievement string    `gorm:"size:80;uniqueIndex:idx_mini_user_achievement"`
	UnlockedAt  time.Time `gorm:"not null"`
}

func (UserAchievement) TableName() string { return "mini_user_achievements" }

type Feedback struct {
	ID           uint64    `json:"id,string" gorm:"primaryKey"`
	UserID       *uint64   `json:"userId,string,omitempty"`
	Type         string    `json:"type"`
	Title        string    `json:"title"`
	Content      string    `json:"content"`
	Contact      string    `json:"contact"`
	Status       string    `json:"status"`
	AssigneeID   *uint64   `json:"assigneeId,string,omitempty"`
	InternalNote string    `json:"internalNote"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// AppSetting stores operator-managed miniapp presentation settings.
type AppSetting struct {
	Key       string `gorm:"primaryKey;size:80"`
	Value     string `gorm:"type:text;not null"`
	UpdatedAt time.Time
}

func (AppSetting) TableName() string { return "app_settings" }

func (Feedback) TableName() string { return "feedback" }
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&Story{}, &Page{}, &Operator{}, &RefreshToken{}, &AuditLog{}, &Asset{}, &Taxonomy{}, &FeaturedStory{}, &Character{}, &User{}, &ReadingHistory{}, &Favorite{}, &LearningProgress{}, &UserCharacterMastery{}, &UserStudyDaily{}, &UserNotification{}, &UserAchievement{}, &Feedback{}, &AppSetting{})
}
func BootstrapAdmin(db *gorm.DB, c Config) error {
	if c.AdminAccount == "" && c.AdminPassword == "" {
		return nil
	}
	if c.AdminAccount == "" || len(c.AdminPassword) < 12 {
		return errors.New("bootstrap admin requires account and password of at least 12 characters")
	}
	var n int64
	db.Model(&Operator{}).Where("account = ?", strings.ToLower(c.AdminAccount)).Count(&n)
	if n > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(c.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return db.Create(&Operator{Account: strings.ToLower(c.AdminAccount), Name: "Owner", Role: "owner", Active: true, PasswordHash: string(hash)}).Error
}
