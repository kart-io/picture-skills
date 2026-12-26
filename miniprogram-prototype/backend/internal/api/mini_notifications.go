package api

import (
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

func (s *Server) miniNotifications(c *gin.Context) {
	var notices []UserNotification
	if err := s.DB.Where("user_id = ?", c.GetUint64("userID")).Order("created_at desc, id desc").Limit(100).Find(&notices).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "读取消息失败")
		return
	}
	out := make([]gin.H, 0, len(notices))
	for _, n := range notices {
		out = append(out, gin.H{"id": n.NoticeID, "title": n.Title, "body": n.Body, "storyId": n.StoryID, "read": n.Read, "createdAt": n.CreatedAt})
	}
	ok(c, out)
}

func (s *Server) miniUpsertNotification(c *gin.Context) {
	var in struct {
		ID        string    `json:"id"`
		Title     string    `json:"title"`
		Body      string    `json:"body"`
		StoryID   string    `json:"storyId"`
		Read      bool      `json:"read"`
		CreatedAt time.Time `json:"createdAt"`
	}
	if c.ShouldBindJSON(&in) != nil || in.ID == "" || in.Title == "" || len(in.ID) > 160 || len(in.Title) > 200 {
		fail(c, 400, "VALIDATION_ERROR", "消息格式不合法")
		return
	}
	if in.CreatedAt.IsZero() {
		in.CreatedAt = time.Now()
	}
	row := UserNotification{UserID: c.GetUint64("userID"), NoticeID: in.ID, Title: in.Title, Body: in.Body, StoryID: in.StoryID, Read: in.Read, CreatedAt: in.CreatedAt}
	if err := s.DB.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "notice_id"}}, DoUpdates: clause.AssignmentColumns([]string{"title", "body", "story_id", "read", "created_at"})}).Create(&row).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "保存消息失败")
		return
	}
	ok(c, gin.H{"saved": true})
}

func (s *Server) miniMarkNotificationRead(c *gin.Context) {
	id := c.Param("id")
	result := s.DB.Model(&UserNotification{}).Where("user_id = ? AND notice_id = ?", c.GetUint64("userID"), id).Update("read", true)
	if result.Error != nil {
		fail(c, 500, "INTERNAL_ERROR", "更新消息状态失败")
		return
	}
	ok(c, gin.H{"updated": result.RowsAffected > 0})
}

func (s *Server) miniMarkAllNotificationsRead(c *gin.Context) {
	if err := s.DB.Model(&UserNotification{}).Where("user_id = ?", c.GetUint64("userID")).Update("read", true).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "更新消息状态失败")
		return
	}
	ok(c, gin.H{"updated": true})
}
