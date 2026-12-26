package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func publicStoryDTO(x Story, p []Page) gin.H {
	out := gin.H{"id": strconv.FormatUint(x.ID, 10), "titleZh": x.TitleZh, "titleEn": x.TitleEn, "cover": x.CoverURL, "coverUrl": x.CoverURL, "styleCode": x.StyleCode, "sceneCode": x.SceneCode, "characterCode": x.CharacterCode, "ageMin": x.AgeMin, "ageMax": x.AgeMax, "theme": x.Theme, "tags": nonNil(x.Tags), "summaryZh": x.SummaryZh, "summaryEn": x.SummaryEn, "summaryImageUrl": x.SummaryImageURL, "coreValue": x.CoreValue, "pageCount": len(p), "totalPages": len(p) + 1, "viewCount": x.ViewCount, "completionCount": x.CompletionCount, "favoriteCount": x.FavoriteCount, "pages": pageDTOs(p)}
	return out
}
func publicCard(x Story) gin.H {
	return gin.H{"id": strconv.FormatUint(x.ID, 10), "titleZh": x.TitleZh, "titleEn": x.TitleEn, "cover": x.CoverURL, "coverUrl": x.CoverURL, "styleCode": x.StyleCode, "sceneCode": x.SceneCode, "ageMin": x.AgeMin, "ageMax": x.AgeMax, "tags": nonNil(x.Tags), "viewCount": x.ViewCount, "completionCount": x.CompletionCount, "favoriteCount": x.FavoriteCount}
}
func (s *Server) publicStories(c *gin.Context) {
	q := s.DB.Model(&Story{}).Where("status='published'")
	if v := c.Query("q"); v != "" {
		q = q.Where("title_zh ILIKE ? OR title_en ILIKE ?", "%"+v+"%", "%"+v+"%")
	}
	for _, k := range []string{"styleCode", "sceneCode"} {
		if v := c.Query(k); v != "" {
			col := "style_code"
			if k == "sceneCode" {
				col = "scene_code"
			}
			q = q.Where(col+"=?", v)
		}
	}
	if v := c.Query("ageMin"); v != "" {
		q = q.Where("age_max >= ?", v)
	}
	if v := c.Query("ageMax"); v != "" {
		q = q.Where("age_min <= ?", v)
	}
	order := "published_at desc,id desc"
	switch c.Query("sort") {
	case "hot":
		order = "view_count desc,id desc"
	case "new":
		order = "published_at desc,id desc"
	}
	p, n := paging(c)
	var total int64
	var rows []Story
	q.Count(&total)
	q.Order(order).Offset((p - 1) * n).Limit(n).Find(&rows)
	out := make([]gin.H, 0, len(rows))
	for _, x := range rows {
		out = append(out, publicCard(x))
	}
	list(c, out, p, n, total)
}
func (s *Server) publicStory(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var x Story
	if s.DB.Where("id=? AND status='published'", id).First(&x).Error != nil {
		fail(c, 404, "NOT_FOUND", "绘本不存在或已下架")
		return
	}
	detail := publicStoryDTO(x, s.storyPages(id))
	var next Story
	if x.PublishedAt != nil && s.DB.Where("status='published' AND (published_at < ? OR (published_at = ? AND id < ?))", *x.PublishedAt, *x.PublishedAt, x.ID).Order("published_at desc,id desc").First(&next).Error == nil {
		detail["nextStoryId"] = strconv.FormatUint(next.ID, 10)
	} else {
		detail["nextStoryId"] = nil
	}
	ok(c, detail)
}
func (s *Server) home(c *gin.Context) {
	var featured []FeaturedStory
	s.DB.Order("sort_order asc").Find(&featured)
	fs := []gin.H{}
	for _, f := range featured {
		var x Story
		if s.DB.Where("id=? AND status='published'", f.StoryID).First(&x).Error == nil {
			fs = append(fs, publicCard(x))
		}
	}
	const hotStoriesLimit = 10
	var hot []Story
	s.DB.Where("status='published'").Order("view_count desc,id desc").Limit(hotStoriesLimit + 1).Find(&hot)
	hotStoriesHasMore := len(hot) > hotStoriesLimit
	if hotStoriesHasMore {
		hot = hot[:hotStoriesLimit]
	}
	hs := []gin.H{}
	for _, x := range hot {
		hs = append(hs, publicCard(x))
	}
	var tax []Taxonomy
	s.DB.Where("enabled=?", true).Order("sort_order asc,id asc").Find(&tax)
	cats := []Taxonomy{}
	ages := []Taxonomy{}
	for _, x := range tax {
		if x.Kind == "age-groups" {
			ages = append(ages, x)
		} else {
			cats = append(cats, x)
		}
	}
	layout, err := s.loadHomeLayout()
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "读取首页配置失败")
		return
	}
	ok(c, gin.H{"categories": cats, "ageGroups": ages, "featuredStories": fs, "hotStories": hs, "hotStoriesHasMore": hotStoriesHasMore, "layout": layout})
}
func (s *Server) publicCharacters(c *gin.Context) {
	var pages []Page
	if err := s.DB.Model(&Page{}).
		Joins("JOIN stories ON stories.id = pages.story_id AND stories.status = 'published' AND stories.deleted_at IS NULL").
		Where("pages.learning_char <> ''").Order("pages.id desc").Find(&pages).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "汉字加载失败")
		return
	}
	chars := make([]string, 0, len(pages))
	seen := make(map[string]bool, len(pages))
	for _, page := range pages {
		if !seen[page.LearningChar] {
			chars = append(chars, page.LearningChar)
			seen[page.LearningChar] = true
		}
	}
	if len(chars) == 0 {
		ok(c, []Character{})
		return
	}
	var records []Character
	if err := s.DB.Where("char IN ?", chars).Find(&records).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "汉字加载失败")
		return
	}
	byChar := make(map[string]Character, len(records))
	for _, record := range records {
		byChar[record.Char] = record
	}
	out := make([]Character, 0, len(chars))
	for _, page := range pages {
		if !seen[page.LearningChar] {
			continue
		}
		seen[page.LearningChar] = false
		record := byChar[page.LearningChar]
		record.Char = page.LearningChar
		if record.Pinyin == "" {
			record.Pinyin = page.LearningPinyin
		}
		if record.Meaning == "" {
			record.Meaning = page.LearningMeaning
		}
		out = append(out, record)
	}
	ok(c, out)
}
func (s *Server) submitFeedback(c *gin.Context) {
	var in struct{ Type, Title, Content, Contact string }
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	if in.Type != "bug" && in.Type != "suggestion" && in.Type != "other" {
		fail(c, 400, "VALIDATION_ERROR", "反馈类型不合法")
		return
	}
	if strings.TrimSpace(in.Content) == "" || len([]rune(in.Content)) > 5000 || len([]rune(in.Title)) > 200 {
		fail(c, 400, "VALIDATION_ERROR", "反馈内容不合法")
		return
	}
	f := Feedback{Type: in.Type, Title: strings.TrimSpace(in.Title), Content: strings.TrimSpace(in.Content), Contact: strings.TrimSpace(in.Contact), Status: "new"}
	var authenticatedUserID uint64
	if token := bearer(c); token != "" {
		if id, e := s.verify(token, "mini"); e == nil {
			f.UserID = &id
			authenticatedUserID = id
		}
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if authenticatedUserID != 0 {
			if err := lockMiniUser(tx, authenticatedUserID); err != nil {
				return err
			}
		}
		return tx.Create(&f).Error
	})
	if errors.Is(err, errMiniUserGone) {
		fail(c, 401, "UNAUTHENTICATED", "用户已删除，请重新授权")
		return
	}
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "提交失败")
		return
	}
	created(c, gin.H{"id": strconv.FormatUint(f.ID, 10)})
}
func (s *Server) miniLogin(c *gin.Context) {
	var in struct{ Code, AppID string }
	if c.ShouldBindJSON(&in) != nil || in.Code == "" {
		fail(c, 400, "VALIDATION_ERROR", "code 缺失")
		return
	}
	if s.Config.WechatAppID == "" || s.Config.WechatSecret == "" {
		fail(c, 503, "SERVICE_UNAVAILABLE", "微信登录尚未配置")
		return
	}
	if in.AppID != "" && in.AppID != s.Config.WechatAppID {
		fail(c, 400, "VALIDATION_ERROR", "appid 不匹配")
		return
	}
	query := url.Values{"appid": {s.Config.WechatAppID}, "secret": {s.Config.WechatSecret}, "js_code": {in.Code}, "grant_type": {"authorization_code"}}
	endpoint := "https://api.weixin.qq.com/sns/jscode2session?" + query.Encode()
	client := http.Client{Timeout: 5 * time.Second}
	resp, e := client.Get(endpoint)
	if e != nil {
		fail(c, 503, "SERVICE_UNAVAILABLE", "微信登录暂不可用")
		return
	}
	defer resp.Body.Close()
	var wx struct {
		OpenID  string `json:"openid"`
		ErrCode int    `json:"errcode"`
	}
	if json.NewDecoder(resp.Body).Decode(&wx) != nil || wx.OpenID == "" {
		fail(c, 401, "UNAUTHENTICATED", "微信登录失败")
		return
	}
	var u User
	now := time.Now()
	e = s.DB.Where("open_id=?", wx.OpenID).First(&u).Error
	if e == gorm.ErrRecordNotFound {
		u = User{OpenID: wx.OpenID, LastLoginAt: &now}
		e = s.DB.Create(&u).Error
	} else if e == nil {
		e = s.DB.Model(&u).Update("last_login_at", now).Error
	}
	if e != nil {
		fail(c, 500, "INTERNAL_ERROR", "登录失败")
		return
	}
	s.miniTokens(c, u)
}
func (s *Server) miniTokens(c *gin.Context, u User) {
	a, _ := s.sign(u.ID, "mini", 7*24*time.Hour)
	r, _ := s.sign(u.ID, "mini-refresh", 30*24*time.Hour)
	ok(c, gin.H{"access_token": a, "refresh_token": r, "expires_in": 7 * 24 * 3600, "user": gin.H{"id": strconv.FormatUint(u.ID, 10), "openid": u.OpenID, "nickname": u.Nickname, "avatar_url": u.AvatarURL, "age": u.Age}})
}
func (s *Server) miniRefresh(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "refresh_token 缺失")
		return
	}
	id, e := s.verify(in.RefreshToken, "mini-refresh")
	if e != nil {
		fail(c, 401, "UNAUTHENTICATED", "令牌无效")
		return
	}
	var u User
	if s.DB.First(&u, id).Error != nil {
		fail(c, 401, "UNAUTHENTICATED", "用户不存在")
		return
	}
	s.miniTokens(c, u)
}
func (s *Server) updateProfile(c *gin.Context) {
	var in struct {
		Nickname  *string `json:"nickname"`
		AvatarURL *string `json:"avatar_url"`
		Age       *int    `json:"age"`
	}
	if c.ShouldBindJSON(&in) != nil || (in.Age != nil && (*in.Age < 0 || *in.Age > 18)) ||
		(in.Nickname != nil && (strings.TrimSpace(*in.Nickname) == "" || utf8.RuneCountInString(strings.TrimSpace(*in.Nickname)) > 30)) {
		fail(c, 400, "VALIDATION_ERROR", "资料不合法")
		return
	}
	var u User
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := lockMiniUser(tx, c.GetUint64("userID")); err != nil {
			return err
		}
		if err := tx.First(&u, c.GetUint64("userID")).Error; err != nil {
			return err
		}
		if in.Nickname != nil {
			u.Nickname = strings.TrimSpace(*in.Nickname)
		}
		if in.AvatarURL != nil {
			u.AvatarURL = *in.AvatarURL
		}
		if in.Age != nil {
			u.Age = *in.Age
		}
		return tx.Save(&u).Error
	})
	if errors.Is(err, errMiniUserGone) {
		fail(c, 401, "UNAUTHENTICATED", "用户已删除，请重新授权")
		return
	}
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "保存资料失败")
		return
	}
	ok(c, u)
}
