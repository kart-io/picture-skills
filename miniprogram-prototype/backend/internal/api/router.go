package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Server struct {
	DB      *gorm.DB
	Config  Config
	Assets  AssetStorage
	limitMu sync.Mutex
	limits  map[string]rateBucket
}
type rateBucket struct {
	Count int
	Reset time.Time
}

func (s *Server) rateLimit(name string, max int) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := name + ":" + c.ClientIP()
		now := time.Now()
		s.limitMu.Lock()
		if s.limits == nil {
			s.limits = map[string]rateBucket{}
		}
		if len(s.limits) > 10000 {
			for k, v := range s.limits {
				if now.After(v.Reset) {
					delete(s.limits, k)
				}
			}
		}
		b := s.limits[key]
		if now.After(b.Reset) {
			b = rateBucket{Reset: now.Add(time.Minute)}
		}
		b.Count++
		s.limits[key] = b
		s.limitMu.Unlock()
		if b.Count > max {
			fail(c, 429, "RATE_LIMITED", "请求过于频繁")
			return
		}
		c.Next()
	}
}

func NewRouter(db *gorm.DB, cfg Config) *gin.Engine {
	assets, err := NewAssetStorage(cfg)
	if err != nil {
		panic(err)
	}
	return NewRouterWithStorage(db, cfg, assets)
}

func NewRouterWithStorage(db *gorm.DB, cfg Config, assets AssetStorage) *gin.Engine {
	s := &Server{DB: db, Config: cfg, Assets: assets}
	r := gin.New()
	_ = r.SetTrustedProxies(nil)
	r.Use(gin.Recovery(), requestID())
	r.GET("/health", func(c *gin.Context) { ok(c, gin.H{"status": "ok"}) })
	r.Static("/uploads", cfg.UploadDir)
	v := r.Group("/v1")
	v.GET("/home", s.home)
	v.GET("/app-config/tab-bar", s.publicTabBar)
	v.GET("/app-config/home-layout", s.publicHomeLayout)
	v.GET("/app-config/learning-layout", s.getLearningLayout)
	v.GET("/app-config/profile-layout", s.getProfileLayout)
	v.GET("/stories", s.publicStories)
	v.GET("/stories/:id", s.publicStory)
	v.GET("/characters", s.publicCharacters)
	v.POST("/feedback", s.rateLimit("feedback", 5), s.submitFeedback)
	v.POST("/auth/login", s.miniLogin)
	v.POST("/auth/refresh", s.miniRefresh)
	v.POST("/user/profile", s.miniAuth(), s.updateProfile)
	v.POST("/user/avatar", s.miniAuth(), s.uploadAvatar)
	v.GET("/user/history", s.miniAuth(), s.miniReadingHistory)
	v.DELETE("/user/history", s.miniAuth(), s.miniClearReadingHistory)
	v.GET("/user/favorites", s.miniAuth(), s.miniFavorites)
	v.PUT("/user/favorites/:id", s.miniAuth(), s.miniAddFavorite)
	v.DELETE("/user/favorites/:id", s.miniAuth(), s.miniRemoveFavorite)
	v.PUT("/user/stories/:id/progress", s.miniAuth(), s.miniSaveProgress)
	v.GET("/user/learning", s.miniAuth(), s.miniLearningProgress)
	v.PUT("/user/learning/:character", s.miniAuth(), s.miniSetCharacterMastery)
	v.POST("/user/learning/time", s.miniAuth(), s.miniAddStudyTime)
	v.GET("/user/achievements", s.miniAuth(), s.miniAchievements)
	v.POST("/user/achievements/check", s.miniAuth(), s.miniCheckAchievements)
	v.GET("/user/notifications", s.miniAuth(), s.miniNotifications)
	v.POST("/user/notifications", s.miniAuth(), s.miniUpsertNotification)
	v.PUT("/user/notifications/:id/read", s.miniAuth(), s.miniMarkNotificationRead)
	v.PUT("/user/notifications/read-all", s.miniAuth(), s.miniMarkAllNotificationsRead)
	a := v.Group("/admin")
	a.POST("/auth/login", s.rateLimit("admin-login", 10), s.adminLogin)
	a.POST("/auth/refresh", s.adminRefresh)
	a.Use(s.adminAuth())
	a.POST("/auth/logout", s.adminLogout)
	a.GET("/auth/me", s.adminMe)
	a.GET("/app-config/tab-bar", s.require("app-config:read"), s.adminTabBar)
	a.PUT("/app-config/tab-bar", s.require("app-config:write"), s.putTabBar)
	a.GET("/app-config/home-layout", s.require("app-config:read"), s.adminHomeLayout)
	a.PUT("/app-config/home-layout", s.require("app-config:write"), s.putHomeLayout)
	a.GET("/app-config/learning-layout", s.require("app-config:read"), s.getLearningLayout)
	a.PUT("/app-config/learning-layout", s.require("app-config:write"), s.putLearningLayout)
	a.GET("/app-config/profile-layout", s.require("app-config:read"), s.getProfileLayout)
	a.PUT("/app-config/profile-layout", s.require("app-config:write"), s.putProfileLayout)
	a.GET("/operators", s.require("operators:read"), s.operators)
	a.POST("/operators", s.require("operators:write"), s.createOperator)
	a.PATCH("/operators/:id", s.require("operators:write"), s.patchOperator)
	a.GET("/stories", s.require("stories:read"), s.adminStories)
	a.POST("/stories", s.require("stories:write"), s.createStory)
	a.GET("/stories/:id", s.require("stories:read"), s.adminStory)
	a.PATCH("/stories/:id", s.require("stories:write"), s.patchStory)
	a.DELETE("/stories/:id", s.require("stories:delete"), s.deleteStory)
	a.POST("/stories/:id/validate", s.require("stories:read"), s.validateStory)
	a.POST("/stories/:id/publish", s.require("stories:publish"), s.publishStory)
	a.POST("/stories/:id/unpublish", s.require("stories:publish"), s.unpublishStory)
	a.GET("/stories/:id/preview", s.require("stories:read"), s.previewStory)
	a.POST("/stories/:id/pages", s.require("stories:write"), s.createPage)
	a.PATCH("/stories/:id/pages/:pageId", s.require("stories:write"), s.patchPage)
	a.DELETE("/stories/:id/pages/:pageId", s.require("stories:write"), s.deletePage)
	a.PUT("/stories/:id/pages/order", s.require("stories:write"), s.orderPages)
	a.POST("/assets", s.require("assets:write"), s.uploadAsset)
	a.GET("/assets", s.require("assets:read"), s.assets)
	a.DELETE("/assets/:id", s.require("assets:write"), s.deleteAsset)
	a.GET("/taxonomies", s.require("stories:read"), s.taxonomies)
	a.POST("/taxonomies/:kind", s.require("stories:write"), s.createTaxonomy)
	a.PATCH("/taxonomies/:kind/:code", s.require("stories:write"), s.patchTaxonomy)
	a.GET("/featured-stories", s.require("stories:read"), s.featuredStories)
	a.PUT("/featured-stories", s.require("stories:publish"), s.putFeaturedStories)
	a.GET("/characters", s.require("stories:read"), s.adminCharacters)
	a.POST("/characters", s.require("stories:write"), s.createCharacter)
	a.PATCH("/characters/:id", s.require("stories:write"), s.patchCharacter)
	a.GET("/feedback", s.require("feedback:read"), s.adminFeedback)
	a.GET("/feedback/:id", s.require("feedback:read"), s.feedbackDetail)
	a.PATCH("/feedback/:id", s.require("feedback:write"), s.patchFeedback)
	a.GET("/users", s.require("users:read"), s.users)
	a.GET("/users/:id", s.require("users:read"), s.userDetail)
	a.GET("/users/:id/reading-history", s.require("users:read"), s.readingHistory)
	a.GET("/users/:id/favorites", s.require("users:read"), s.userFavorites)
	a.DELETE("/users/:id", s.require("users:delete"), s.deleteUser)
	a.GET("/statistics/overview", s.require("analytics:read"), s.overview)
	a.GET("/statistics/stories", s.require("analytics:read"), s.storyStats)
	a.GET("/audit-logs", s.require("operators:read"), s.auditLogs)
	return r
}
func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		id := "req_" + hex.EncodeToString(b)
		c.Set("requestId", id)
		c.Header("X-Request-Id", id)
		c.Next()
	}
}
func ok(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data, "requestId": c.GetString("requestId")})
}
func created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{"data": data, "requestId": c.GetString("requestId")})
}
func fail(c *gin.Context, status int, code, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": msg}, "requestId": c.GetString("requestId")})
}
func list(c *gin.Context, data any, page, size int, total int64) {
	c.JSON(200, gin.H{"data": data, "pagination": gin.H{"page": page, "pageSize": size, "total": total, "totalPages": (total + int64(size) - 1) / int64(size)}, "requestId": c.GetString("requestId")})
}
func paging(c *gin.Context) (int, int) {
	p, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	n, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if p < 1 {
		p = 1
	}
	if n < 1 {
		n = 20
	}
	if n > 100 {
		n = 100
	}
	return p, n
}
func parseID(c *gin.Context, key string) (uint64, bool) {
	id, e := strconv.ParseUint(c.Param(key), 10, 64)
	if e != nil || id == 0 {
		fail(c, 400, "VALIDATION_ERROR", "ID 不合法")
		return 0, false
	}
	return id, true
}
func (s *Server) audit(c *gin.Context, action, kind, id, summary string) {
	s.DB.Create(&AuditLog{OperatorID: c.GetUint64("operatorID"), Action: action, ResourceType: kind, ResourceID: id, Summary: summary})
}

var rolePermissions = map[string][]string{"owner": {"*"}, "editor": {"stories:read", "stories:write", "assets:read", "assets:write", "app-config:read", "app-config:write"}, "reviewer": {"stories:read", "stories:publish", "assets:read", "app-config:read"}, "support": {"users:read", "feedback:read", "feedback:write"}, "analyst": {"analytics:read", "stories:read"}}

func permissions(role string) []string { return rolePermissions[role] }
func allowed(role, perm string) bool {
	for _, p := range permissions(role) {
		if p == "*" || p == perm {
			return true
		}
	}
	return false
}
func (s *Server) require(perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !allowed(c.GetString("role"), perm) {
			fail(c, 403, "FORBIDDEN", "没有操作权限")
			return
		}
		c.Next()
	}
}
func (s *Server) sign(id uint64, scope string, d time.Duration) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": strconv.FormatUint(id, 10), "scope": scope, "exp": time.Now().Add(d).Unix(), "iat": time.Now().Unix(), "jti": hex.EncodeToString(b)}).SignedString([]byte(s.Config.JWTSecret))
}
func (s *Server) verify(raw, scope string) (uint64, error) {
	t, e := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("algorithm")
		}
		return []byte(s.Config.JWTSecret), nil
	})
	if e != nil || !t.Valid {
		return 0, errors.New("token")
	}
	m, ok := t.Claims.(jwt.MapClaims)
	if !ok || m["scope"] != scope {
		return 0, errors.New("scope")
	}
	sub, ok := m["sub"].(string)
	if !ok {
		return 0, errors.New("subject")
	}
	return strconv.ParseUint(sub, 10, 64)
}
func bearer(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	return ""
}
func (s *Server) adminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, e := s.verify(bearer(c), "admin")
		if e != nil {
			fail(c, 401, "UNAUTHENTICATED", "管理员登录已失效")
			return
		}
		var u Operator
		if s.DB.First(&u, id).Error != nil || !u.Active {
			fail(c, 401, "UNAUTHENTICATED", "管理员已停用")
			return
		}
		c.Set("operatorID", id)
		c.Set("role", u.Role)
		c.Set("operator", u)
		c.Next()
	}
}
func (s *Server) miniAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, e := s.verify(bearer(c), "mini")
		if e != nil {
			fail(c, 401, "UNAUTHENTICATED", "请先登录")
			return
		}
		var count int64
		if err := s.DB.Model(&User{}).Where("id = ?", id).Count(&count).Error; err != nil {
			fail(c, 500, "INTERNAL_ERROR", "验证用户失败")
			return
		}
		if count == 0 {
			fail(c, 401, "UNAUTHENTICATED", "用户已删除，请重新授权")
			return
		}
		c.Set("userID", id)
		c.Next()
	}
}
func hashToken(t string) string { h := sha256.Sum256([]byte(t)); return hex.EncodeToString(h[:]) }
func (s *Server) issueAdmin(c *gin.Context, u Operator) {
	access, _ := s.sign(u.ID, "admin", time.Hour)
	refresh, _ := s.sign(u.ID, "admin-refresh", 30*24*time.Hour)
	s.DB.Create(&RefreshToken{OperatorID: u.ID, TokenHash: hashToken(refresh), ExpiresAt: time.Now().Add(30 * 24 * time.Hour)})
	ok(c, gin.H{"accessToken": access, "refreshToken": refresh, "expiresIn": 3600, "user": gin.H{"id": strconv.FormatUint(u.ID, 10), "name": u.Name, "role": u.Role, "permissions": permissions(u.Role)}})
}
func (s *Server) adminLogin(c *gin.Context) {
	var in struct{ Account, Password string }
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "登录参数不完整")
		return
	}
	var u Operator
	e := s.DB.Where("account = ?", strings.ToLower(strings.TrimSpace(in.Account))).First(&u).Error
	if e != nil || !u.Active || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		fail(c, 401, "UNAUTHENTICATED", "账号或密码错误")
		return
	}
	s.issueAdmin(c, u)
}
func (s *Server) adminRefresh(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refreshToken"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "刷新令牌缺失")
		return
	}
	id, e := s.verify(in.RefreshToken, "admin-refresh")
	if e != nil {
		fail(c, 401, "UNAUTHENTICATED", "刷新令牌无效")
		return
	}
	now := time.Now()
	res := s.DB.Model(&RefreshToken{}).Where("operator_id=? AND token_hash=? AND revoked_at IS NULL AND expires_at > ?", id, hashToken(in.RefreshToken), now).Update("revoked_at", now)
	if res.Error != nil || res.RowsAffected != 1 {
		fail(c, 401, "UNAUTHENTICATED", "刷新令牌已撤销")
		return
	}
	var u Operator
	s.DB.First(&u, id)
	if !u.Active {
		fail(c, 401, "UNAUTHENTICATED", "管理员已停用")
		return
	}
	s.issueAdmin(c, u)
}
func (s *Server) adminLogout(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refreshToken"`
	}
	if c.ShouldBindJSON(&in) != nil || in.RefreshToken == "" {
		fail(c, 400, "VALIDATION_ERROR", "refreshToken 缺失")
		return
	}
	id, err := s.verify(in.RefreshToken, "admin-refresh")
	if err != nil || id != c.GetUint64("operatorID") {
		fail(c, 401, "UNAUTHENTICATED", "刷新令牌无效")
		return
	}
	now := time.Now()
	s.DB.Model(&RefreshToken{}).Where("operator_id=? AND token_hash=?", id, hashToken(in.RefreshToken)).Update("revoked_at", now)
	c.Status(204)
}
func (s *Server) adminMe(c *gin.Context) {
	u := c.MustGet("operator").(Operator)
	ok(c, gin.H{"id": strconv.FormatUint(u.ID, 10), "name": u.Name, "role": u.Role, "permissions": permissions(u.Role)})
}
