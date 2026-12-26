package api

import (
	"errors"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Lock the story before changing a per-user record and its public counter.
// This keeps repeat requests and simultaneous taps from changing the count twice.
func (s *Server) lockedPublishedStory(tx *gorm.DB, id uint64) (Story, error) {
	var story Story
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND status = ?", id, "published").First(&story).Error
	return story, err
}

var errMiniUserGone = errors.New("mini user deleted")

func lockMiniUser(tx *gorm.DB, id uint64) error {
	var user User
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return errMiniUserGone
	} else {
		return err
	}
}

func (s *Server) miniReadingHistory(c *gin.Context) {
	var rows []ReadingHistory
	if err := s.DB.Where("user_id = ?", c.GetUint64("userID")).Order("last_read_at desc, id desc").Find(&rows).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "读取阅读历史失败")
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		var story Story
		if err := s.DB.Where("id = ? AND status = ?", row.StoryID, "published").First(&story).Error; err != nil {
			continue
		}
		var pageCount int64
		if err := s.DB.Model(&Page{}).Where("story_id = ?", story.ID).Count(&pageCount).Error; err != nil {
			fail(c, 500, "INTERNAL_ERROR", "读取阅读历史失败")
			return
		}
		progress := 0
		if pageCount > 0 {
			progress = row.LastPage * 100 / int(pageCount)
			if progress > 100 {
				progress = 100
			}
		}
		if row.CompletedAt != nil {
			progress = 100
		}
		out = append(out, gin.H{
			"storyId": strconv.FormatUint(story.ID, 10), "titleZh": story.TitleZh, "titleEn": story.TitleEn,
			"cover": story.CoverURL, "coverUrl": story.CoverURL, "currentPage": row.LastPage,
			"progress": progress, "totalPages": int(pageCount) + 1, "lastReadTime": row.LastReadAt,
			"completedAt": row.CompletedAt,
		})
	}
	ok(c, out)
}

func (s *Server) miniClearReadingHistory(c *gin.Context) {
	if err := s.DB.Where("user_id = ?", c.GetUint64("userID")).Delete(&ReadingHistory{}).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "清空阅读历史失败")
		return
	}
	ok(c, gin.H{"cleared": true})
}

func (s *Server) miniFavorites(c *gin.Context) {
	var favorites []Favorite
	if err := s.DB.Where("user_id = ?", c.GetUint64("userID")).Order("created_at desc, id desc").Find(&favorites).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "读取收藏失败")
		return
	}
	out := make([]gin.H, 0, len(favorites))
	for _, favorite := range favorites {
		out = append(out, gin.H{"storyId": strconv.FormatUint(favorite.StoryID, 10), "addTime": favorite.CreatedAt})
	}
	ok(c, out)
}

func (s *Server) miniAddFavorite(c *gin.Context)    { s.miniSetFavorite(c, true) }
func (s *Server) miniRemoveFavorite(c *gin.Context) { s.miniSetFavorite(c, false) }

func (s *Server) miniSetFavorite(c *gin.Context, add bool) {
	id, valid := parseID(c, "id")
	if !valid {
		return
	}
	userID := c.GetUint64("userID")
	var count int64
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := lockMiniUser(tx, userID); err != nil {
			return err
		}
		story, err := s.lockedPublishedStory(tx, id)
		if err != nil {
			return err
		}
		if add {
			var favorite Favorite
			err = tx.Where("user_id = ? AND story_id = ?", userID, id).First(&favorite).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err = tx.Create(&Favorite{UserID: userID, StoryID: id}).Error; err != nil {
					return err
				}
				story.FavoriteCount++
			} else if err != nil {
				return err
			}
		} else {
			result := tx.Where("user_id = ? AND story_id = ?", userID, id).Delete(&Favorite{})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected > 0 && story.FavoriteCount > 0 {
				story.FavoriteCount--
			}
		}
		if err = tx.Model(&Story{}).Where("id = ?", id).Update("favorite_count", story.FavoriteCount).Error; err != nil {
			return err
		}
		count = story.FavoriteCount
		return nil
	})
	if errors.Is(err, errMiniUserGone) {
		fail(c, 401, "UNAUTHENTICATED", "用户已删除，请重新授权")
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "NOT_FOUND", "绘本不存在或已下架")
		return
	}
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "保存收藏失败")
		return
	}
	ok(c, gin.H{"isFavorite": add, "favoriteCount": count})
}

func (s *Server) miniSaveProgress(c *gin.Context) {
	id, valid := parseID(c, "id")
	if !valid {
		return
	}
	var in struct {
		LastPage  int  `json:"lastPage"`
		Completed bool `json:"completed"`
	}
	if c.ShouldBindJSON(&in) != nil || in.LastPage < 0 {
		fail(c, 400, "VALIDATION_ERROR", "阅读页码不合法")
		return
	}
	userID := c.GetUint64("userID")
	var count int64
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := lockMiniUser(tx, userID); err != nil {
			return err
		}
		story, err := s.lockedPublishedStory(tx, id)
		if err != nil {
			return err
		}
		var pageCount int64
		if err = tx.Model(&Page{}).Where("story_id = ?", id).Count(&pageCount).Error; err != nil {
			return err
		}
		if in.LastPage > int(pageCount) || (in.Completed && in.LastPage != int(pageCount)) {
			return errInvalidPage
		}
		now := time.Now()
		var history ReadingHistory
		err = tx.Where("user_id = ? AND story_id = ?", userID, id).First(&history).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			history = ReadingHistory{UserID: userID, StoryID: id, LastPage: in.LastPage, LastReadAt: now}
			if in.Completed {
				history.CompletedAt = &now
				story.CompletionCount++
			}
			if err = tx.Create(&history).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else {
			updates := map[string]any{"last_page": in.LastPage, "last_read_at": now}
			if in.Completed && history.CompletedAt == nil {
				updates["completed_at"] = now
				story.CompletionCount++
			}
			if err = tx.Model(&history).Updates(updates).Error; err != nil {
				return err
			}
		}
		if err = tx.Model(&Story{}).Where("id = ?", id).Update("completion_count", story.CompletionCount).Error; err != nil {
			return err
		}
		count = story.CompletionCount
		return nil
	})
	if errors.Is(err, errMiniUserGone) {
		fail(c, 401, "UNAUTHENTICATED", "用户已删除，请重新授权")
		return
	}
	if errors.Is(err, errInvalidPage) {
		fail(c, 400, "VALIDATION_ERROR", "阅读页码不合法")
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 404, "NOT_FOUND", "绘本不存在或已下架")
		return
	}
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "保存阅读进度失败")
		return
	}
	ok(c, gin.H{"completionCount": count})
}

var errInvalidPage = errors.New("invalid page")
