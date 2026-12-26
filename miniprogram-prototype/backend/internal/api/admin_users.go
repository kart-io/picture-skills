package api

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *Server) userFavorites(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var user User
	if s.DB.First(&user, id).Error != nil {
		fail(c, 404, "NOT_FOUND", "用户不存在")
		return
	}
	p, n := paging(c)
	var total int64
	var rows []Favorite
	if err := s.DB.Model(&Favorite{}).Where("user_id = ?", id).Count(&total).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "读取收藏失败")
		return
	}
	if err := s.DB.Where("user_id = ?", id).Order("created_at desc,id desc").Offset((p - 1) * n).Limit(n).Find(&rows).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "读取收藏失败")
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		var story Story
		_ = s.DB.Unscoped().First(&story, row.StoryID).Error
		out = append(out, gin.H{"storyId": strconv.FormatUint(row.StoryID, 10), "titleZh": story.TitleZh, "coverUrl": story.CoverURL, "status": story.Status, "createdAt": row.CreatedAt})
	}
	list(c, out, p, n, total)
}

var avatarFileName = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|png|webp)$`)

func (s *Server) deleteUser(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var user User
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, id).Error; err != nil {
			return err
		}
		var favorites []Favorite
		if err := tx.Where("user_id = ?", id).Find(&favorites).Error; err != nil {
			return err
		}
		var histories []ReadingHistory
		if err := tx.Where("user_id = ?", id).Find(&histories).Error; err != nil {
			return err
		}
		type counts struct{ favorite, completed int }
		byStory := map[uint64]counts{}
		for _, favorite := range favorites {
			count := byStory[favorite.StoryID]
			count.favorite++
			byStory[favorite.StoryID] = count
		}
		for _, history := range histories {
			if history.CompletedAt != nil {
				count := byStory[history.StoryID]
				count.completed++
				byStory[history.StoryID] = count
			}
		}
		ids := make([]uint64, 0, len(byStory))
		for storyID := range byStory {
			ids = append(ids, storyID)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		for _, storyID := range ids {
			count := byStory[storyID]
			updates := map[string]any{}
			if count.favorite > 0 {
				updates["favorite_count"] = gorm.Expr("GREATEST(favorite_count - ?, 0)", count.favorite)
			}
			if count.completed > 0 {
				updates["completion_count"] = gorm.Expr("GREATEST(completion_count - ?, 0)", count.completed)
			}
			if err := tx.Unscoped().Model(&Story{}).Where("id = ?", storyID).Updates(updates).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("user_id = ?", id).Delete(&Favorite{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&ReadingHistory{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&LearningProgress{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&UserCharacterMastery{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&UserStudyDaily{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&UserNotification{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&UserAchievement{}).Error; err != nil {
			return err
		}
		if err := tx.Model(&Feedback{}).Where("user_id = ?", id).Update("user_id", nil).Error; err != nil {
			return err
		}
		return tx.Delete(&user).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "NOT_FOUND", "用户不存在")
		return
	}
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "删除用户失败")
		return
	}
	s.audit(c, "delete", "user", strconv.FormatUint(id, 10), "删除用户资料、阅读、收藏和学习记录")
	if name := filepath.Base(user.AvatarURL); avatarFileName.MatchString(name) && strings.Contains(user.AvatarURL, "/uploads/avatars/") {
		_ = os.Remove(filepath.Join(s.Config.UploadDir, "avatars", name))
	}
	c.Status(http.StatusNoContent)
}
