package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *Server) miniLearningProgress(c *gin.Context) {
	var rows []UserCharacterMastery
	if err := s.DB.Where("user_id = ?", c.GetUint64("userID")).Order("updated_at desc, id desc").Find(&rows).Error; err != nil {
		fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "读取学习进度失败")
		return
	}
	var studySeconds int64
	if err := s.DB.Model(&UserStudyDaily{}).Where("user_id = ?", c.GetUint64("userID")).Select("COALESCE(SUM(seconds), 0)").Scan(&studySeconds).Error; err != nil {
		fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "读取学习统计失败")
		return
	}
	ok(c, gin.H{"characters": rows, "studySeconds": studySeconds})
}

func (s *Server) miniAddStudyTime(c *gin.Context) {
	var in struct {
		Seconds int64 `json:"seconds"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Seconds < 1 || in.Seconds > 14400 {
		fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "学习时长必须在 1 秒到 4 小时之间")
		return
	}
	day := time.Now().UTC().Format("2006-01-02")
	row := UserStudyDaily{UserID: c.GetUint64("userID"), Day: day, Seconds: in.Seconds}
	if err := s.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "day"}},
		DoUpdates: clause.Assignments(map[string]any{"seconds": gorm.Expr("user_study_daily.seconds + ?", in.Seconds), "updated_at": time.Now()}),
	}).Create(&row).Error; err != nil {
		fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "保存学习时长失败")
		return
	}
	var total int64
	if err := s.DB.Model(&UserStudyDaily{}).Where("user_id = ?", row.UserID).Select("COALESCE(SUM(seconds), 0)").Scan(&total).Error; err != nil {
		fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "读取学习统计失败")
		return
	}
	ok(c, gin.H{"studySeconds": total})
}

func (s *Server) miniSetCharacterMastery(c *gin.Context) {
	character := c.Param("character")
	if len([]rune(character)) != 1 {
		fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "汉字格式不合法")
		return
	}
	var in struct {
		Mastery int `json:"mastery"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Mastery < 0 || in.Mastery > 3 {
		fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "掌握程度必须是 0 到 3")
		return
	}
	userID := c.GetUint64("userID")
	row := UserCharacterMastery{UserID: userID, Character: character, Mastery: in.Mastery, UpdatedAt: time.Now()}
	if err := s.DB.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "character"}}, DoUpdates: clause.AssignmentColumns([]string{"mastery", "updated_at"})}).Create(&row).Error; err != nil {
		fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "保存学习进度失败")
		return
	}
	ok(c, row)
}

type achievementDefinition struct {
	ID, Name, Icon, Description, Rarity string
	Target                              int
}

func (s *Server) miniAchievements(c *gin.Context) {
	userID := c.GetUint64("userID")
	var stories, chars int64
	if err := s.DB.Model(&ReadingHistory{}).Where("user_id = ? AND completed_at IS NOT NULL", userID).Count(&stories).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "读取成就失败")
		return
	}
	if err := s.DB.Model(&UserCharacterMastery{}).Where("user_id = ? AND mastery > 0", userID).Count(&chars).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "读取成就失败")
		return
	}
	defs := []achievementDefinition{
		{ID: "beginner", Name: "初学者", Icon: "🌱", Description: "完成阅读 1 本绘本", Rarity: "common", Target: 1},
		{ID: "reading-master", Name: "阅读达人", Icon: "📚", Description: "完成阅读 10 本绘本", Rarity: "rare", Target: 10},
		{ID: "curious-baby", Name: "识字小能手", Icon: "🔤", Description: "掌握 10 个汉字", Rarity: "rare", Target: 10},
	}
	var awards []UserAchievement
	if err := s.DB.Where("user_id = ?", userID).Find(&awards).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "读取成就失败")
		return
	}
	awardTimes := make(map[string]time.Time, len(awards))
	for _, award := range awards {
		awardTimes[award.Achievement] = award.UnlockedAt
	}
	out := gin.H{"unlocked": []gin.H{}, "locked": []gin.H{}, "totalUnlocked": 0, "totalAchievements": len(defs)}
	unlocked, locked := make([]gin.H, 0), make([]gin.H, 0)
	for _, d := range defs {
		progress := int(stories)
		if d.ID == "curious-baby" {
			progress = int(chars)
		}
		percent := progress * 100 / d.Target
		if percent > 100 {
			percent = 100
		}
		unlockedAt, done := awardTimes[d.ID]
		item := gin.H{"id": d.ID, "name": d.Name, "icon": d.Icon, "description": d.Description, "rarity": d.Rarity, "unlocked": done, "progress": percent, "current": progress, "target": d.Target, "unlockedAt": unlockedAt}
		if done {
			unlocked = append(unlocked, item)
		} else {
			locked = append(locked, item)
		}
	}
	out["unlocked"], out["locked"], out["totalUnlocked"] = unlocked, locked, len(unlocked)
	ok(c, out)
}

func (s *Server) miniCheckAchievements(c *gin.Context) {
	var in struct {
		Action string `json:"action"`
	}
	if c.ShouldBindJSON(&in) != nil || (in.Action != "story_completed" && in.Action != "char_learned") {
		fail(c, 400, "VALIDATION_ERROR", "成就检查类型不合法")
		return
	}
	newly, err := s.recordEligibleAchievements(c.GetUint64("userID"), in.Action)
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "检查成就失败")
		return
	}
	ok(c, gin.H{"newAchievements": newly, "hasNewAchievements": len(newly) > 0})
}

func (s *Server) recordEligibleAchievements(userID uint64, action string) ([]gin.H, error) {
	var stories, chars int64
	if err := s.DB.Model(&ReadingHistory{}).Where("user_id = ? AND completed_at IS NOT NULL", userID).Count(&stories).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Model(&UserCharacterMastery{}).Where("user_id = ? AND mastery > 0", userID).Count(&chars).Error; err != nil {
		return nil, err
	}
	defs := []achievementDefinition{
		{ID: "beginner", Name: "初学者", Icon: "🌱", Description: "完成阅读 1 本绘本", Rarity: "common", Target: 1},
		{ID: "reading-master", Name: "阅读达人", Icon: "📚", Description: "完成阅读 10 本绘本", Rarity: "rare", Target: 10},
		{ID: "curious-baby", Name: "识字小能手", Icon: "🔤", Description: "掌握 10 个汉字", Rarity: "rare", Target: 10},
	}
	newly := make([]gin.H, 0)
	for _, d := range defs {
		progress, kind := stories, "story_completed"
		if d.ID == "curious-baby" {
			progress, kind = chars, "char_learned"
		}
		if progress < int64(d.Target) || (action != "" && action != kind) {
			continue
		}
		row := UserAchievement{UserID: userID, Achievement: d.ID, UnlockedAt: time.Now()}
		result := s.DB.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "achievement"}}, DoNothing: true}).Create(&row)
		if result.Error != nil {
			return nil, result.Error
		}
		if result.RowsAffected > 0 {
			newly = append(newly, gin.H{"id": d.ID, "name": d.Name, "icon": d.Icon, "description": d.Description, "rarity": d.Rarity, "unlockedAt": row.UnlockedAt})
		}
	}
	return newly, nil
}
