package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type issue struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (s *Server) story(id uint64) (Story, error) {
	var x Story
	e := s.DB.First(&x, id).Error
	return x, e
}
func (s *Server) storyPages(id uint64) []Page {
	var p []Page
	s.DB.Where("story_id=?", id).Order("page_num asc, id asc").Find(&p)
	return p
}
func storyDTO(x Story, p []Page) gin.H {
	return gin.H{"id": strconv.FormatUint(x.ID, 10), "revision": x.Revision, "status": x.Status, "titleZh": x.TitleZh, "titleEn": x.TitleEn, "coverAssetId": idString(x.CoverAssetID), "coverUrl": x.CoverURL, "styleCode": x.StyleCode, "sceneCode": x.SceneCode, "characterCode": x.CharacterCode, "ageMin": x.AgeMin, "ageMax": x.AgeMax, "theme": x.Theme, "tags": nonNil(x.Tags), "summaryZh": x.SummaryZh, "summaryEn": x.SummaryEn, "summaryImageAssetId": idString(x.SummaryImageAssetID), "summaryImageUrl": x.SummaryImageURL, "coreValue": x.CoreValue, "extensionActivities": x.ExtensionActivities, "pageCount": len(p), "viewCount": x.ViewCount, "completionCount": x.CompletionCount, "favoriteCount": x.FavoriteCount, "publishedAt": x.PublishedAt, "createdAt": x.CreatedAt, "updatedAt": x.UpdatedAt}
}
func idString(id *uint64) any {
	if id == nil {
		return nil
	}
	return strconv.FormatUint(*id, 10)
}
func nonNil(x []string) []string {
	if x == nil {
		return []string{}
	}
	return x
}
func pageDTO(p Page) gin.H {
	return gin.H{"id": strconv.FormatUint(p.ID, 10), "pageNum": p.PageNum, "storyZh": p.StoryZh, "storyEn": p.StoryEn, "pinyin": p.Pinyin, "learningChar": p.LearningChar, "learningPinyin": p.LearningPinyin, "learningMeaning": p.LearningMeaning, "learningExtended": p.LearningExtended, "imagePrompt": p.ImagePrompt, "imageAssetId": idString(p.ImageAssetID), "imageUrl": p.ImageURL, "audioZhAssetId": idString(p.AudioZhAssetID), "audioZhUrl": p.AudioZhURL, "audioEnAssetId": idString(p.AudioEnAssetID), "audioEnUrl": p.AudioEnURL, "audioZhStale": p.AudioZhStale, "audioEnStale": p.AudioEnStale}
}
func pageDTOs(p []Page) []gin.H {
	out := make([]gin.H, 0, len(p))
	for _, x := range p {
		out = append(out, pageDTO(x))
	}
	return out
}
func (s *Server) validate(x Story, p []Page) ([]issue, []issue) {
	errs := []issue{}
	warn := []issue{}
	add := func(field, msg string) { errs = append(errs, issue{field, "REQUIRED", msg}) }
	if strings.TrimSpace(x.TitleZh) == "" {
		add("titleZh", "请填写中文标题")
	}
	if x.CoverAssetID == nil {
		add("coverAssetId", "请上传封面")
	}
	if len(p) == 0 {
		add("pages", "至少添加一页正文")
	}
	for i, page := range p {
		if strings.TrimSpace(page.StoryZh) == "" {
			add(fmt.Sprintf("pages[%d].storyZh", i), "请填写中文正文")
		}
		if page.ImageAssetID == nil {
			add(fmt.Sprintf("pages[%d].imageAssetId", i), "请上传插图")
		}
		if page.StoryEn == "" {
			warn = append(warn, issue{fmt.Sprintf("pages[%d].storyEn", i), "MISSING_OPTIONAL", "英文正文缺失"})
		}
	}
	if x.SummaryEn == "" {
		warn = append(warn, issue{"summaryEn", "MISSING_OPTIONAL", "英文总结缺失"})
	}
	return errs, warn
}
func revision(c *gin.Context, x Story) bool {
	v := strings.Trim(c.GetHeader("If-Match"), "\" ")
	n, e := strconv.Atoi(v)
	if e != nil {
		fail(c, 400, "VALIDATION_ERROR", "请提供 If-Match 绘本版本")
		return false
	}
	if n != x.Revision {
		fail(c, 409, "REVISION_CONFLICT", "绘本已由其他人更新")
		return false
	}
	return true
}
func (s *Server) adminStories(c *gin.Context) {
	q := s.DB.Model(&Story{})
	if v := c.Query("status"); v != "" {
		q = q.Where("status=?", v)
	}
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
	p, n := paging(c)
	var total int64
	var rows []Story
	q.Count(&total)
	q.Order("created_at desc,id desc").Offset((p - 1) * n).Limit(n).Find(&rows)
	out := make([]gin.H, 0, len(rows))
	for _, x := range rows {
		out = append(out, storyDTO(x, s.storyPages(x.ID)))
	}
	list(c, out, p, n, total)
}
func (s *Server) createStory(c *gin.Context) {
	var in map[string]any
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	x := Story{Status: "draft", Revision: 1, Tags: []string{}}
	if err := applyStory(&x, in); err != "" {
		fail(c, 400, "VALIDATION_ERROR", err)
		return
	}
	if err := s.resolveStoryAssets(&x); err != "" {
		fail(c, 400, "VALIDATION_ERROR", err)
		return
	}
	if msg := s.validateStoryCodes(x); msg != "" {
		fail(c, 400, "VALIDATION_ERROR", msg)
		return
	}
	if strings.TrimSpace(x.TitleZh) == "" {
		fail(c, 400, "VALIDATION_ERROR", "请填写中文标题")
		return
	}
	if e := s.DB.Create(&x).Error; e != nil {
		fail(c, 500, "INTERNAL_ERROR", "创建失败")
		return
	}
	s.audit(c, "create", "story", strconv.FormatUint(x.ID, 10), "创建草稿")
	created(c, storyDTO(x, nil))
}
func (s *Server) adminStory(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	x, e := s.story(id)
	if e != nil {
		fail(c, 404, "NOT_FOUND", "绘本不存在")
		return
	}
	p := s.storyPages(id)
	errs, warn := s.validate(x, p)
	d := storyDTO(x, p)
	d["pages"] = pageDTOs(p)
	d["publishCheck"] = gin.H{"canPublish": len(errs) == 0, "errors": errs, "warnings": warn}
	ok(c, d)
}
func (s *Server) patchStory(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var in map[string]any
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	var out Story
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var x Story
		if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&x, id).Error; e != nil {
			return e
		}
		if x.Status == "published" {
			return fmt.Errorf("published")
		}
		if !revision(c, x) {
			return fmt.Errorf("handled")
		}
		if msg := applyStory(&x, in); msg != "" {
			fail(c, 400, "VALIDATION_ERROR", msg)
			return fmt.Errorf("handled")
		}
		if msg := s.resolveStoryAssets(&x); msg != "" {
			fail(c, 400, "VALIDATION_ERROR", msg)
			return fmt.Errorf("handled")
		}
		if msg := s.validateStoryCodes(x); msg != "" {
			fail(c, 400, "VALIDATION_ERROR", msg)
			return fmt.Errorf("handled")
		}
		x.Revision++
		if e := tx.Save(&x).Error; e != nil {
			return e
		}
		out = x
		return nil
	})
	if err != nil {
		storyError(c, err)
		return
	}
	s.audit(c, "update", "story", c.Param("id"), "更新元数据")
	ok(c, storyDTO(out, s.storyPages(id)))
}
func storyError(c *gin.Context, e error) {
	if e.Error() == "handled" {
		return
	}
	if e.Error() == "published" {
		fail(c, 409, "CONFLICT", "请先下架绘本再编辑")
		return
	}
	if e == gorm.ErrRecordNotFound {
		fail(c, 404, "NOT_FOUND", "绘本不存在")
		return
	}
	fail(c, 500, "INTERNAL_ERROR", "操作失败")
}
func (s *Server) validateStory(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	x, e := s.story(id)
	if e != nil {
		fail(c, 404, "NOT_FOUND", "绘本不存在")
		return
	}
	errs, warn := s.validate(x, s.storyPages(id))
	ok(c, gin.H{"canPublish": len(errs) == 0, "errors": errs, "warnings": warn})
}
func (s *Server) publishStory(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var out Story
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var x Story
		if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&x, id).Error; e != nil {
			return e
		}
		if x.Status == "published" {
			return fmt.Errorf("published")
		}
		if !revision(c, x) {
			return fmt.Errorf("handled")
		}
		var p []Page
		tx.Where("story_id=?", id).Order("page_num").Find(&p)
		errs, warn := s.validate(x, p)
		if len(errs) > 0 {
			c.JSON(422, gin.H{"error": gin.H{"code": "PUBLISH_CHECK_FAILED", "message": "发布校验未通过", "fields": errs, "warnings": warn}, "requestId": c.GetString("requestId")})
			return fmt.Errorf("handled")
		}
		now := time.Now()
		x.Status = "published"
		x.PublishedAt = &now
		x.Revision++
		if e := tx.Save(&x).Error; e != nil {
			return e
		}
		out = x
		return nil
	})
	if err != nil {
		storyError(c, err)
		return
	}
	s.audit(c, "publish", "story", c.Param("id"), "发布绘本")
	ok(c, storyDTO(out, s.storyPages(id)))
}
func (s *Server) unpublishStory(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&in)
	res := s.DB.Model(&Story{}).Where("id=? AND status='published'", id).Updates(map[string]any{"status": "unpublished", "revision": gorm.Expr("revision + 1")})
	if res.RowsAffected == 0 {
		fail(c, 409, "CONFLICT", "绘本不是已发布状态")
		return
	}
	s.audit(c, "unpublish", "story", c.Param("id"), in.Reason)
	x, _ := s.story(id)
	ok(c, storyDTO(x, s.storyPages(id)))
}
func (s *Server) deleteStory(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	res := s.DB.Where("id=? AND status IN ?", id, []string{"draft", "unpublished"}).Delete(&Story{})
	if res.RowsAffected == 0 {
		fail(c, 409, "CONFLICT", "只可删除草稿或已下架绘本")
		return
	}
	s.audit(c, "delete", "story", c.Param("id"), "软删除绘本")
	c.Status(204)
}
func (s *Server) previewStory(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	x, e := s.story(id)
	if e != nil {
		fail(c, 404, "NOT_FOUND", "绘本不存在")
		return
	}
	ok(c, publicStoryDTO(x, s.storyPages(id)))
}
func applyStory(x *Story, in map[string]any) string {
	stringsFields := map[string]*string{"titleZh": &x.TitleZh, "titleEn": &x.TitleEn, "styleCode": &x.StyleCode, "sceneCode": &x.SceneCode, "characterCode": &x.CharacterCode, "theme": &x.Theme, "summaryZh": &x.SummaryZh, "summaryEn": &x.SummaryEn, "coreValue": &x.CoreValue}
	for k, v := range in {
		if target, ok := stringsFields[k]; ok {
			if v == nil {
				*target = ""
				continue
			}
			s, ok := v.(string)
			if !ok {
				return k + " 必须为字符串"
			}
			*target = strings.TrimSpace(s)
			continue
		}
		switch k {
		case "ageMin", "ageMax":
			n, ok := v.(float64)
			if !ok || n < 0 || n > 18 || n != float64(int(n)) {
				return k + " 应为 0 到 18 的整数"
			}
			if k == "ageMin" {
				x.AgeMin = int(n)
			} else {
				x.AgeMax = int(n)
			}
		case "tags":
			a, ok := v.([]any)
			if !ok || len(a) > 20 {
				return "tags 不合法"
			}
			x.Tags = []string{}
			for _, it := range a {
				v, yes := it.(string)
				if !yes || len([]rune(v)) > 30 {
					return "tags 项不合法"
				}
				x.Tags = append(x.Tags, v)
			}
		case "coverAssetId", "summaryImageAssetId":
			if v == nil {
				if k == "coverAssetId" {
					x.CoverAssetID = nil
				} else {
					x.SummaryImageAssetID = nil
				}
				break
			}
			str, ok := v.(string)
			if !ok {
				return k + " 必须为 ID 字符串"
			}
			id, e := strconv.ParseUint(str, 10, 64)
			if e != nil {
				return k + " 不合法"
			}
			if k == "coverAssetId" {
				x.CoverAssetID = &id
			} else {
				x.SummaryImageAssetID = &id
			}
		default:
			return "不允许修改字段 " + k
		}
	}
	if len([]rune(x.TitleZh)) > 200 || len([]rune(x.TitleEn)) > 200 {
		return "标题过长"
	}
	if x.AgeMax != 0 && x.AgeMin > x.AgeMax {
		return "年龄范围不合法"
	}
	return ""
}
func (s *Server) createPage(c *gin.Context) { s.writePage(c, "create") }
func (s *Server) patchPage(c *gin.Context)  { s.writePage(c, "patch") }
func (s *Server) writePage(c *gin.Context, mode string) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var in map[string]any
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	var out Page
	var rev int
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var x Story
		if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&x, id).Error; e != nil {
			return e
		}
		if x.Status == "published" {
			return fmt.Errorf("published")
		}
		if !revision(c, x) {
			return fmt.Errorf("handled")
		}
		var p Page
		if mode == "patch" {
			pid, e := strconv.ParseUint(c.Param("pageId"), 10, 64)
			if e != nil {
				return gorm.ErrRecordNotFound
			}
			if e := tx.Where("id=? AND story_id=?", pid, id).First(&p).Error; e != nil {
				return e
			}
		} else {
			var n int64
			tx.Model(&Page{}).Where("story_id=?", id).Count(&n)
			p.StoryID = id
			p.PageNum = int(n) + 1
		}
		oldZh, oldEn, oldImageID := p.StoryZh, p.StoryEn, p.ImageAssetID
		if msg := applyPage(&p, in); msg != "" {
			fail(c, 400, "VALIDATION_ERROR", msg)
			return fmt.Errorf("handled")
		}
		if msg := s.resolvePageAssets(&p); msg != "" {
			fail(c, 400, "VALIDATION_ERROR", msg)
			return fmt.Errorf("handled")
		}
		imageChanged := !sameID(oldImageID, p.ImageAssetID)
		if mode == "patch" && (oldZh != p.StoryZh || imageChanged) && p.AudioZhAssetID != nil {
			p.AudioZhAssetID = nil
			p.AudioZhURL = ""
			p.AudioZhStale = true
		}
		if mode == "patch" && (oldEn != p.StoryEn || imageChanged) && p.AudioEnAssetID != nil {
			p.AudioEnAssetID = nil
			p.AudioEnURL = ""
			p.AudioEnStale = true
		}
		if mode == "create" {
			if e := tx.Create(&p).Error; e != nil {
				return e
			}
		} else {
			if e := tx.Save(&p).Error; e != nil {
				return e
			}
		}
		x.Revision++
		tx.Model(&x).Update("revision", x.Revision)
		out = p
		rev = x.Revision
		return nil
	})
	if err != nil {
		storyError(c, err)
		return
	}
	s.audit(c, mode, "page", strconv.FormatUint(out.ID, 10), "编辑正文页")
	d := pageDTO(out)
	d["revision"] = rev
	if mode == "create" {
		created(c, d)
	} else {
		ok(c, d)
	}
}
func applyPage(p *Page, in map[string]any) string {
	fields := map[string]*string{"storyZh": &p.StoryZh, "storyEn": &p.StoryEn, "pinyin": &p.Pinyin, "learningChar": &p.LearningChar, "learningPinyin": &p.LearningPinyin, "learningMeaning": &p.LearningMeaning, "imagePrompt": &p.ImagePrompt}
	for k, v := range in {
		if target, ok := fields[k]; ok {
			if v == nil {
				*target = ""
				continue
			}
			s, yes := v.(string)
			if !yes {
				return k + " 必须为字符串"
			}
			*target = strings.TrimSpace(s)
			continue
		}
		switch k {
		case "imageAssetId", "audioZhAssetId", "audioEnAssetId":
			var id *uint64
			if v != nil {
				str, ok := v.(string)
				if !ok {
					return k + " 必须为 ID 字符串"
				}
				n, e := strconv.ParseUint(str, 10, 64)
				if e != nil {
					return k + " 不合法"
				}
				id = &n
			}
			if k == "imageAssetId" {
				p.ImageAssetID = id
			} else if k == "audioZhAssetId" {
				p.AudioZhAssetID = id
				p.AudioZhStale = false
			} else {
				p.AudioEnAssetID = id
				p.AudioEnStale = false
			}
		default:
			return "不允许修改字段 " + k
		}
	}
	return ""
}
func (s *Server) deletePage(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	pid, yes := parseID(c, "pageId")
	if !yes {
		return
	}
	var rev int
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var x Story
		if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&x, id).Error; e != nil {
			return e
		}
		if x.Status == "published" {
			return fmt.Errorf("published")
		}
		if !revision(c, x) {
			return fmt.Errorf("handled")
		}
		res := tx.Where("id=? AND story_id=?", pid, id).Delete(&Page{})
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		var pages []Page
		tx.Where("story_id=?", id).Order("page_num").Find(&pages)
		for i, p := range pages {
			tx.Model(&p).Update("page_num", i+1)
		}
		x.Revision++
		tx.Model(&x).Update("revision", x.Revision)
		rev = x.Revision
		return nil
	})
	if err != nil {
		storyError(c, err)
		return
	}
	s.audit(c, "delete", "page", c.Param("pageId"), "删除正文页")
	c.Header("ETag", fmt.Sprintf("\"%d\"", rev))
	c.Status(http.StatusNoContent)
}
func (s *Server) orderPages(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var in struct {
		PageIDs []string `json:"pageIds"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "pageIds 不合法")
		return
	}
	var rev int
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var x Story
		if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&x, id).Error; e != nil {
			return e
		}
		if x.Status == "published" {
			return fmt.Errorf("published")
		}
		if !revision(c, x) {
			return fmt.Errorf("handled")
		}
		var pages []Page
		tx.Where("story_id=?", id).Find(&pages)
		if len(pages) != len(in.PageIDs) {
			fail(c, 400, "VALIDATION_ERROR", "pageIds 必须包含全部页面")
			return fmt.Errorf("handled")
		}
		seen := map[uint64]bool{}
		for i, str := range in.PageIDs {
			pid, e := strconv.ParseUint(str, 10, 64)
			if e != nil || seen[pid] {
				fail(c, 400, "VALIDATION_ERROR", "pageIds 有重复或无效 ID")
				return fmt.Errorf("handled")
			}
			seen[pid] = true
			found := false
			for _, p := range pages {
				if p.ID == pid {
					found = true
					break
				}
			}
			if !found {
				fail(c, 400, "VALIDATION_ERROR", "pageIds 包含其他绘本页面")
				return fmt.Errorf("handled")
			}
			tx.Model(&Page{}).Where("id=?", pid).Update("page_num", i+1)
		}
		x.Revision++
		tx.Model(&x).Update("revision", x.Revision)
		rev = x.Revision
		return nil
	})
	if err != nil {
		storyError(c, err)
		return
	}
	s.audit(c, "reorder", "page", c.Param("id"), "调整页面顺序")
	ok(c, gin.H{"revision": rev, "pages": pageDTOs(s.storyPages(id))})
}
func (s *Server) assetURL(id *uint64, kind string) (string, string) {
	if id == nil {
		return "", ""
	}
	var a Asset
	if s.DB.Where("id=? AND type=?", *id, kind).First(&a).Error != nil {
		return "", "素材不存在或类型不匹配"
	}
	return a.URL, ""
}
func sameID(a, b *uint64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
func (s *Server) resolveStoryAssets(x *Story) string {
	var msg string
	x.CoverURL, msg = s.assetURL(x.CoverAssetID, "image")
	if msg != "" {
		return "coverAssetId: " + msg
	}
	x.SummaryImageURL, msg = s.assetURL(x.SummaryImageAssetID, "image")
	if msg != "" {
		return "summaryImageAssetId: " + msg
	}
	return ""
}
func (s *Server) resolvePageAssets(p *Page) string {
	var msg string
	p.ImageURL, msg = s.assetURL(p.ImageAssetID, "image")
	if msg != "" {
		return "imageAssetId: " + msg
	}
	p.AudioZhURL, msg = s.assetURL(p.AudioZhAssetID, "audio")
	if msg != "" {
		return "audioZhAssetId: " + msg
	}
	p.AudioEnURL, msg = s.assetURL(p.AudioEnAssetID, "audio")
	if msg != "" {
		return "audioEnAssetId: " + msg
	}
	return ""
}
func (s *Server) validateStoryCodes(x Story) string {
	for _, item := range []struct{ kind, code, field string }{{"styles", x.StyleCode, "styleCode"}, {"scenes", x.SceneCode, "sceneCode"}} {
		if item.code == "" {
			continue
		}
		var n int64
		s.DB.Model(&Taxonomy{}).Where("kind=? AND code=? AND enabled=?", item.kind, item.code, true).Count(&n)
		if n == 0 {
			return item.field + " 不是已启用分类"
		}
	}
	return ""
}
