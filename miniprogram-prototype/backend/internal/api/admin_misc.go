package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func (s *Server) operators(c *gin.Context) {
	var x []Operator
	s.DB.Order("id desc").Find(&x)
	ok(c, x)
}
func validRole(r string) bool { _, yes := rolePermissions[r]; return yes }
func (s *Server) createOperator(c *gin.Context) {
	var in struct{ Account, Name, Role, Password string }
	if c.ShouldBindJSON(&in) != nil || !validRole(in.Role) || len(in.Password) < 12 || !strings.Contains(in.Account, "@") {
		fail(c, 400, "VALIDATION_ERROR", "操作员参数不合法")
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	x := Operator{Account: strings.ToLower(in.Account), Name: in.Name, Role: in.Role, Active: true, PasswordHash: string(hash)}
	if s.DB.Create(&x).Error != nil {
		fail(c, 409, "CONFLICT", "账号已存在")
		return
	}
	s.audit(c, "create", "operator", strconv.FormatUint(x.ID, 10), "创建操作员")
	created(c, x)
}
func (s *Server) patchOperator(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var x Operator
	if s.DB.First(&x, id).Error != nil {
		fail(c, 404, "NOT_FOUND", "操作员不存在")
		return
	}
	var in map[string]any
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	for k, v := range in {
		switch k {
		case "name":
			x.Name, _ = v.(string)
		case "role":
			r, _ := v.(string)
			if !validRole(r) {
				fail(c, 400, "VALIDATION_ERROR", "角色无效")
				return
			}
			x.Role = r
		case "active":
			b, ok := v.(bool)
			if !ok {
				fail(c, 400, "VALIDATION_ERROR", "active 必须为布尔值")
				return
			}
			if x.ID == c.GetUint64("operatorID") && !b {
				fail(c, 409, "CONFLICT", "不能停用当前账号")
				return
			}
			x.Active = b
		case "password":
			p, _ := v.(string)
			if len(p) < 12 {
				fail(c, 400, "VALIDATION_ERROR", "密码至少 12 位")
				return
			}
			h, _ := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
			x.PasswordHash = string(h)
		default:
			fail(c, 400, "VALIDATION_ERROR", "不允许修改字段 "+k)
			return
		}
	}
	s.DB.Save(&x)
	s.audit(c, "update", "operator", c.Param("id"), "更新操作员")
	ok(c, x)
}
func (s *Server) uploadAsset(c *gin.Context) {
	kind := c.PostForm("type")
	if kind != "image" && kind != "audio" {
		fail(c, 400, "VALIDATION_ERROR", "type 必须是 image 或 audio")
		return
	}
	h, e := c.FormFile("file")
	if e != nil {
		fail(c, 400, "VALIDATION_ERROR", "缺少文件")
		return
	}
	limit := int64(10 << 20)
	if kind == "audio" {
		limit = 20 << 20
	}
	if h.Size > limit || h.Size == 0 {
		fail(c, 400, "VALIDATION_ERROR", "文件大小不合法")
		return
	}
	f, e := h.Open()
	if e != nil {
		fail(c, 400, "VALIDATION_ERROR", "文件无法读取")
		return
	}
	defer f.Close()
	head := make([]byte, 512)
	n, _ := f.Read(head)
	mime := http.DetectContentType(head[:n])
	ext := ""
	if kind == "image" {
		switch mime {
		case "image/jpeg":
			ext = ".jpg"
		case "image/png":
			ext = ".png"
		case "image/webp":
			ext = ".webp"
		}
	} else {
		switch mime {
		case "audio/mpeg":
			ext = ".mp3"
		case "audio/aac", "audio/x-aac":
			ext = ".aac"
		}
	}
	if ext == "" {
		fail(c, 400, "VALIDATION_ERROR", "文件格式不支持")
		return
	}
	_, _ = f.Seek(0, 0)
	b := make([]byte, 16)
	if _, e = rand.Read(b); e != nil {
		fail(c, 500, "INTERNAL_ERROR", "生成素材名称失败")
		return
	}
	name := hex.EncodeToString(b) + ext
	if s.Assets == nil {
		fail(c, 503, "SERVICE_UNAVAILABLE", "素材存储未配置")
		return
	}
	if e = s.Assets.Put(c.Request.Context(), name, mime, f); e != nil {
		fail(c, 502, "STORAGE_ERROR", "素材上传到对象存储失败")
		return
	}
	base := strings.TrimRight(s.Config.PublicBaseURL, "/")
	if base == "" {
		base = "http://" + c.Request.Host
	}
	localURL := base + "/uploads/" + name
	asset := Asset{Type: kind, URL: s.Assets.URL(name, localURL), MIME: mime, Size: h.Size, Name: name}
	if s.DB.Create(&asset).Error != nil {
		_ = s.Assets.Delete(context.Background(), name)
		fail(c, 500, "INTERNAL_ERROR", "保存素材失败")
		return
	}
	s.audit(c, "create", "asset", strconv.FormatUint(asset.ID, 10), "上传素材")
	created(c, asset)
}
func (s *Server) assets(c *gin.Context) {
	q := s.DB.Model(&Asset{})
	if v := c.Query("type"); v != "" {
		q = q.Where("type=?", v)
	}
	p, n := paging(c)
	var total int64
	var out []Asset
	q.Count(&total)
	q.Order("id desc").Offset((p - 1) * n).Limit(n).Find(&out)
	list(c, out, p, n, total)
}
func (s *Server) deleteAsset(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var count int64
	s.DB.Model(&Story{}).Where("cover_asset_id=? OR summary_image_asset_id=?", id, id).Count(&count)
	var pages int64
	s.DB.Model(&Page{}).Where("image_asset_id=? OR audio_zh_asset_id=? OR audio_en_asset_id=?", id, id, id).Count(&pages)
	if count+pages > 0 {
		fail(c, 409, "CONFLICT", "素材正在被绘本使用")
		return
	}
	var a Asset
	if s.DB.First(&a, id).Error != nil {
		fail(c, 404, "NOT_FOUND", "素材不存在")
		return
	}
	if s.Assets != nil {
		if err := s.Assets.Delete(c.Request.Context(), a.Name); err != nil {
			fail(c, 502, "STORAGE_ERROR", "无法从对象存储删除素材")
			return
		}
	}
	if err := s.DB.Delete(&a).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "素材文件已删除，但删除素材记录失败")
		return
	}
	s.audit(c, "delete", "asset", c.Param("id"), "删除素材")
	c.Status(204)
}
func (s *Server) taxonomies(c *gin.Context) {
	var all []Taxonomy
	s.DB.Order("sort_order asc,id asc").Find(&all)
	out := gin.H{"styles": []Taxonomy{}, "scenes": []Taxonomy{}, "characters": []Taxonomy{}, "ageGroups": []Taxonomy{}}
	for _, x := range all {
		k := x.Kind
		if k == "age-groups" {
			k = "ageGroups"
		}
		out[k] = append(out[k].([]Taxonomy), x)
	}
	ok(c, out)
}
func taxonomyKind(k string) bool {
	return k == "styles" || k == "scenes" || k == "characters" || k == "age-groups"
}
func (s *Server) createTaxonomy(c *gin.Context) {
	kind := c.Param("kind")
	if !taxonomyKind(kind) {
		fail(c, 400, "VALIDATION_ERROR", "分类类型无效")
		return
	}
	var x Taxonomy
	if c.ShouldBindJSON(&x) != nil || x.Code == "" || x.NameZh == "" {
		fail(c, 400, "VALIDATION_ERROR", "分类字段不完整")
		return
	}
	x.Kind = kind
	if s.DB.Create(&x).Error != nil {
		fail(c, 409, "CONFLICT", "分类 code 已存在")
		return
	}
	s.audit(c, "create", "taxonomy", kind+":"+x.Code, "新增分类")
	created(c, x)
}
func (s *Server) patchTaxonomy(c *gin.Context) {
	var x Taxonomy
	if s.DB.Where("kind=? AND code=?", c.Param("kind"), c.Param("code")).First(&x).Error != nil {
		fail(c, 404, "NOT_FOUND", "分类不存在")
		return
	}
	var in map[string]any
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	for k, v := range in {
		switch k {
		case "nameZh":
			x.NameZh, _ = v.(string)
		case "nameEn":
			x.NameEn, _ = v.(string)
		case "icon":
			x.Icon, _ = v.(string)
		case "color":
			x.Color, _ = v.(string)
		case "enabled":
			x.Enabled, _ = v.(bool)
		case "sortOrder":
			f, _ := v.(float64)
			x.SortOrder = int(f)
		default:
			fail(c, 400, "VALIDATION_ERROR", "不允许修改字段 "+k)
			return
		}
	}
	s.DB.Save(&x)
	s.audit(c, "update", "taxonomy", x.Kind+":"+x.Code, "编辑分类")
	ok(c, x)
}
func (s *Server) featuredStories(c *gin.Context) {
	var rows []FeaturedStory
	s.DB.Order("sort_order asc").Find(&rows)
	ok(c, rows)
}
func (s *Server) putFeaturedStories(c *gin.Context) {
	var in struct {
		StoryIDs []string `json:"storyIds"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "storyIds 不合法")
		return
	}
	seen := map[uint64]bool{}
	ids := []uint64{}
	for _, str := range in.StoryIDs {
		id, e := strconv.ParseUint(str, 10, 64)
		if e != nil || seen[id] {
			fail(c, 400, "VALIDATION_ERROR", "storyIds 有重复或无效 ID")
			return
		}
		seen[id] = true
		var n int64
		s.DB.Model(&Story{}).Where("id=? AND status='published'", id).Count(&n)
		if n == 0 {
			fail(c, 400, "VALIDATION_ERROR", "推荐位只允许已发布绘本")
			return
		}
		ids = append(ids, id)
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if e := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&FeaturedStory{}).Error; e != nil {
			return e
		}
		for i, id := range ids {
			if e := tx.Create(&FeaturedStory{StoryID: id, SortOrder: i + 1}).Error; e != nil {
				return e
			}
		}
		return nil
	})
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "保存推荐位失败")
		return
	}
	s.audit(c, "update", "featured-stories", "all", "更新推荐位")
	ok(c, gin.H{"storyIds": in.StoryIDs})
}
func (s *Server) adminCharacters(c *gin.Context) {
	p, n := paging(c)
	q := s.DB.Model(&Character{})
	if v := c.Query("q"); v != "" {
		q = q.Where("char LIKE ? OR pinyin LIKE ?", "%"+v+"%", "%"+v+"%")
	}
	var total int64
	var rows []Character
	q.Count(&total)
	q.Order("id desc").Offset((p - 1) * n).Limit(n).Find(&rows)
	list(c, rows, p, n, total)
}
func (s *Server) createCharacter(c *gin.Context) {
	var x Character
	if c.ShouldBindJSON(&x) != nil || x.Char == "" || x.Pinyin == "" || x.Meaning == "" {
		fail(c, 400, "VALIDATION_ERROR", "汉字、拼音和释义必填")
		return
	}
	if s.DB.Create(&x).Error != nil {
		fail(c, 409, "CONFLICT", "汉字已存在")
		return
	}
	s.audit(c, "create", "character", strconv.FormatUint(x.ID, 10), "新增汉字")
	created(c, x)
}
func (s *Server) patchCharacter(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var x Character
	if s.DB.First(&x, id).Error != nil {
		fail(c, 404, "NOT_FOUND", "汉字不存在")
		return
	}
	var in map[string]any
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	for k, v := range in {
		switch k {
		case "pinyin":
			x.Pinyin, _ = v.(string)
		case "meaning":
			x.Meaning, _ = v.(string)
		case "audioUrl":
			x.AudioURL, _ = v.(string)
		case "radical":
			x.Radical, _ = v.(string)
		case "strokes":
			f, _ := v.(float64)
			x.Strokes = int(f)
		case "hskLevel":
			f, _ := v.(float64)
			x.HSKLevel = int(f)
		default:
			fail(c, 400, "VALIDATION_ERROR", "不允许修改字段 "+k)
			return
		}
	}
	s.DB.Save(&x)
	s.audit(c, "update", "character", c.Param("id"), "编辑汉字")
	ok(c, x)
}
func (s *Server) adminFeedback(c *gin.Context) {
	q := s.DB.Model(&Feedback{})
	if v := c.Query("status"); v != "" {
		q = q.Where("status=?", v)
	}
	if v := c.Query("type"); v != "" {
		q = q.Where("type=?", v)
	}
	p, n := paging(c)
	var total int64
	var rows []Feedback
	q.Count(&total)
	q.Order("created_at desc,id desc").Offset((p - 1) * n).Limit(n).Find(&rows)
	list(c, rows, p, n, total)
}
func (s *Server) feedbackDetail(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var x Feedback
	if s.DB.First(&x, id).Error != nil {
		fail(c, 404, "NOT_FOUND", "反馈不存在")
		return
	}
	ok(c, x)
}
func (s *Server) patchFeedback(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var x Feedback
	if s.DB.First(&x, id).Error != nil {
		fail(c, 404, "NOT_FOUND", "反馈不存在")
		return
	}
	var in struct{ Status, AssigneeID, InternalNote string }
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	if in.Status != "" {
		if in.Status != "new" && in.Status != "processing" && in.Status != "resolved" && in.Status != "closed" {
			fail(c, 400, "VALIDATION_ERROR", "状态不合法")
			return
		}
		x.Status = in.Status
	}
	if in.AssigneeID != "" {
		v, e := strconv.ParseUint(in.AssigneeID, 10, 64)
		if e != nil {
			fail(c, 400, "VALIDATION_ERROR", "assigneeId 不合法")
			return
		}
		x.AssigneeID = &v
	}
	x.InternalNote = in.InternalNote
	s.DB.Save(&x)
	s.audit(c, "update", "feedback", c.Param("id"), "处理反馈")
	ok(c, x)
}
func (s *Server) users(c *gin.Context) {
	p, n := paging(c)
	q := s.DB.Model(&User{})
	if v := strings.TrimSpace(c.Query("q")); v != "" {
		q = q.Where("nickname ILIKE ? OR CAST(id AS TEXT) = ?", "%"+v+"%", v)
	}
	var total int64
	var rows []User
	q.Count(&total)
	q.Order("created_at desc,id desc").Offset((p - 1) * n).Limit(n).Find(&rows)
	list(c, rows, p, n, total)
}
func (s *Server) userDetail(c *gin.Context) {
	id, yes := parseID(c, "id")
	if !yes {
		return
	}
	var x User
	if s.DB.First(&x, id).Error != nil {
		fail(c, 404, "NOT_FOUND", "用户不存在")
		return
	}
	var read, completed, learned, favorites int64
	s.DB.Model(&ReadingHistory{}).Where("user_id=?", id).Count(&read)
	s.DB.Model(&ReadingHistory{}).Where("user_id=? AND completed_at IS NOT NULL", id).Count(&completed)
	s.DB.Model(&UserCharacterMastery{}).Where("user_id=? AND mastery > 0", id).Count(&learned)
	s.DB.Model(&Favorite{}).Where("user_id=?", id).Count(&favorites)
	ok(c, gin.H{"user": x, "readingCount": read, "completedCount": completed, "learnedCharacters": learned, "favoriteCount": favorites})
}
func (s *Server) readingHistory(c *gin.Context) {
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
	var rows []ReadingHistory
	s.DB.Model(&ReadingHistory{}).Where("user_id=?", id).Count(&total)
	s.DB.Where("user_id=?", id).Order("last_read_at desc,id desc").Offset((p - 1) * n).Limit(n).Find(&rows)
	out := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		var story Story
		s.DB.Unscoped().First(&story, row.StoryID)
		out = append(out, gin.H{"storyId": strconv.FormatUint(row.StoryID, 10), "titleZh": story.TitleZh, "lastPage": row.LastPage, "readCount": row.ReadCount, "lastReadAt": row.LastReadAt, "completedAt": row.CompletedAt})
	}
	list(c, out, p, n, total)
}
func (s *Server) overview(c *gin.Context) {
	var users, stories int64
	s.DB.Model(&User{}).Count(&users)
	s.DB.Model(&Story{}).Where("status='published'").Count(&stories)
	ok(c, gin.H{"dataAvailable": false, "users": users, "publishedStories": stories, "readCount": nil, "favoriteCount": nil, "learnedCharacters": nil, "definition": "users 为累计用户数，publishedStories 为当前已发布绘本数；阅读等事件尚未接入"})
}
func (s *Server) storyStats(c *gin.Context) {
	p, n := paging(c)
	var total int64
	var stories []Story
	s.DB.Model(&Story{}).Where("status='published'").Count(&total)
	s.DB.Where("status='published'").Order("id desc").Offset((p - 1) * n).Limit(n).Find(&stories)
	out := make([]gin.H, 0, len(stories))
	for _, story := range stories {
		out = append(out, gin.H{"storyId": strconv.FormatUint(story.ID, 10), "titleZh": story.TitleZh, "readCount": nil, "favoriteCount": nil, "completionCount": nil, "dataAvailable": false})
	}
	list(c, out, p, n, total)
}
func (s *Server) auditLogs(c *gin.Context) {
	q := s.DB.Model(&AuditLog{})
	if v := c.Query("operatorId"); v != "" {
		q = q.Where("operator_id=?", v)
	}
	if v := c.Query("action"); v != "" {
		q = q.Where("action=?", v)
	}
	if v := c.Query("resourceType"); v != "" {
		q = q.Where("resource_type=?", v)
	}
	p, n := paging(c)
	var total int64
	var rows []AuditLog
	q.Count(&total)
	q.Order("created_at desc,id desc").Offset((p - 1) * n).Limit(n).Find(&rows)
	list(c, rows, p, n, total)
}
