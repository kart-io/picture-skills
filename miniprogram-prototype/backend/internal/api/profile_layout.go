package api

import (
	"encoding/json"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const profileLayoutSettingKey = "profile_layout"

type ProfileItem struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	Icon    string `json:"icon"`
	LinkURL string `json:"linkUrl"`
	Enabled bool   `json:"enabled"`
}

var linkedMiniPages = map[string]bool{
	"/pages/index/index": true, "/pages/category/category": true,
	"/pages/learning/learning": true, "/pages/profile/profile": true,
	"/pages/search/search": true, "/pages/favorites/favorites": true,
	"/pages/history/history": true, "/pages/character-list/character-list": true,
	"/pages/settings/settings": true, "/pages/feedback/feedback": true,
	"/pages/notifications/notifications": true, "/pages/downloads/downloads": true,
	"/pages/story-end-test/story-end-test": true,
}

func validProfileLink(raw string) bool {
	if raw == "" {
		return true
	}
	if strings.TrimSpace(raw) != raw || utf8.RuneCountInString(raw) > 500 {
		return false
	}
	if strings.HasPrefix(raw, "/pages/") {
		return linkedMiniPages[raw]
	}
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && (u.Port() == "" || u.Port() == "443") && !strings.ContainsAny(raw, "\r\n\t@\\")
}

type ProfileLayout struct {
	Sections     []HomeSection `json:"sections"`
	QuickActions []ProfileItem `json:"quickActions"`
	MenuItems    []ProfileItem `json:"menuItems"`
	VersionText  string        `json:"versionText"`
	ContactText  string        `json:"contactText"`
	AboutText    string        `json:"aboutText"`
}

var profileSectionKeys = map[string]bool{"userCard": true, "quickActions": true, "menu": true, "logout": true, "version": true}
var profileQuickKeys = map[string]bool{"favorites": true, "history": true, "downloads": true, "achievements": true}
var profileMenuKeys = map[string]bool{"notifications": true, "settings": true, "storyEndTest": true, "feedback": true, "contact": true, "about": true}

func defaultProfileLayout() ProfileLayout {
	return ProfileLayout{
		Sections: []HomeSection{
			{Key: "userCard", Enabled: true}, {Key: "quickActions", Enabled: true},
			{Key: "menu", Enabled: true}, {Key: "logout", Enabled: true}, {Key: "version", Enabled: true},
		},
		QuickActions: []ProfileItem{
			{Key: "favorites", Title: "我的收藏", Icon: "⭐", Enabled: true},
			{Key: "history", Title: "阅读历史", Icon: "📚", Enabled: true},
			{Key: "downloads", Title: "我的下载", Icon: "📥", Enabled: true},
			{Key: "achievements", Title: "我的成就", Icon: "🏆", Enabled: true},
		},
		MenuItems: []ProfileItem{
			{Key: "notifications", Title: "消息通知", Icon: "🔔", Enabled: true},
			{Key: "settings", Title: "设置", Icon: "⚙️", Enabled: true},
			{Key: "storyEndTest", Title: "测试绘本结尾页", Icon: "🧪", Enabled: true},
			{Key: "feedback", Title: "帮助与反馈", Icon: "💡", Enabled: true},
			{Key: "contact", Title: "联系我们", Icon: "📞", Enabled: true},
			{Key: "about", Title: "关于我们", Icon: "ℹ️", Enabled: true},
		},
		VersionText: "版本 1.0.0",
		ContactText: "客服微信：picturebook_support\n客服邮箱：support@picturebook.com",
		AboutText:   "儿童双语绘本小程序\n版本：1.0.0\n\n致力于为3-12岁儿童提供优质的双语绘本阅读体验，让孩子在快乐中学习中英文。",
	}
}

func validateProfileItems(items []ProfileItem, allowed map[string]bool) string {
	if len(items) != len(allowed) {
		return "入口必须包含全部固定 key"
	}
	seen := map[string]bool{}
	for _, item := range items {
		if !allowed[item.Key] || seen[item.Key] {
			return "入口 key 无效或重复"
		}
		seen[item.Key] = true
		if strings.TrimSpace(item.Title) == "" || utf8.RuneCountInString(item.Title) > 20 {
			return "入口标题不能为空且最多 20 字"
		}
		if strings.TrimSpace(item.Icon) == "" || utf8.RuneCountInString(item.Icon) > 8 {
			return "入口图标不能为空且最多 8 字"
		}
		if !validProfileLink(item.LinkURL) {
			return "跳转链接只能是已打包的小程序页面路径或 HTTPS 地址，最多 500 字"
		}
	}
	return ""
}

func validateProfileLayout(x ProfileLayout) string {
	if len(x.Sections) != len(profileSectionKeys) {
		return "sections 必须包含全部 5 个页面区块"
	}
	seen, enabled := map[string]bool{}, 0
	for _, section := range x.Sections {
		if !profileSectionKeys[section.Key] || seen[section.Key] {
			return "区块 key 无效或重复"
		}
		seen[section.Key] = true
		if utf8.RuneCountInString(section.Title) > 30 {
			return "区块标题最多 30 字"
		}
		if section.Enabled {
			enabled++
		}
	}
	if enabled == 0 {
		return "至少启用 1 个页面区块"
	}
	if msg := validateProfileItems(x.QuickActions, profileQuickKeys); msg != "" {
		return "quickActions: " + msg
	}
	if msg := validateProfileItems(x.MenuItems, profileMenuKeys); msg != "" {
		return "menuItems: " + msg
	}
	for _, value := range []string{x.VersionText, x.ContactText, x.AboutText} {
		if strings.TrimSpace(value) == "" || utf8.RuneCountInString(value) > 500 {
			return "版本、联系和关于文案不能为空且最多 500 字"
		}
	}
	return ""
}

func (s *Server) loadProfileLayout() (ProfileLayout, error) {
	var row AppSetting
	result := s.DB.Where("key = ?", profileLayoutSettingKey).Limit(1).Find(&row)
	if result.Error != nil {
		return ProfileLayout{}, result.Error
	}
	if result.RowsAffected == 0 {
		return defaultProfileLayout(), nil
	}
	var x ProfileLayout
	if err := json.Unmarshal([]byte(row.Value), &x); err != nil {
		return ProfileLayout{}, err
	}
	return x, nil
}

func (s *Server) getProfileLayout(c *gin.Context) {
	x, err := s.loadProfileLayout()
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "读取我的页面配置失败")
		return
	}
	ok(c, x)
}

func (s *Server) putProfileLayout(c *gin.Context) {
	var x ProfileLayout
	if c.ShouldBindJSON(&x) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	if msg := validateProfileLayout(x); msg != "" {
		fail(c, 400, "VALIDATION_ERROR", msg)
		return
	}
	b, _ := json.Marshal(x)
	if err := s.DB.Save(&AppSetting{Key: profileLayoutSettingKey, Value: string(b)}).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "保存我的页面配置失败")
		return
	}
	s.audit(c, "update", "app-config", profileLayoutSettingKey, "更新我的页面配置")
	ok(c, x)
}
