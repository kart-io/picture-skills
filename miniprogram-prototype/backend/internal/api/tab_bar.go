package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const tabBarSettingKey = "tab_bar"

type TabBarItem struct {
	PagePath string `json:"pagePath"`
	Text     string `json:"text"`
	Icon     string `json:"icon"`
	LinkURL  string `json:"linkUrl"`
	Enabled  bool   `json:"enabled"`
}

type TabBarConfig struct {
	BackgroundColor string       `json:"backgroundColor"`
	Color           string       `json:"color"`
	SelectedColor   string       `json:"selectedColor"`
	Items           []TabBarItem `json:"items"`
}

var tabBarPaths = map[string]bool{
	"pages/index/index":       true,
	"pages/category/category": true,
	"pages/learning/learning": true,
	"pages/profile/profile":   true,
}
var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func defaultTabBar() TabBarConfig {
	return TabBarConfig{
		BackgroundColor: "#FFFFFF", Color: "#6B7280", SelectedColor: "#F97316",
		Items: []TabBarItem{
			{PagePath: "pages/index/index", Text: "首页", Icon: "⌂", LinkURL: "/pages/index/index", Enabled: true},
			{PagePath: "pages/category/category", Text: "分类", Icon: "▦", LinkURL: "/pages/category/category", Enabled: true},
			{PagePath: "pages/learning/learning", Text: "学习", Icon: "✎", LinkURL: "/pages/learning/learning", Enabled: true},
			{PagePath: "pages/profile/profile", Text: "我的", Icon: "◉", LinkURL: "/pages/profile/profile", Enabled: true},
		},
	}
}

func validateTabBar(x TabBarConfig) string {
	if !hexColor.MatchString(x.BackgroundColor) || !hexColor.MatchString(x.Color) || !hexColor.MatchString(x.SelectedColor) {
		return "颜色必须是 #RRGGBB 格式"
	}
	if len(x.Items) != len(tabBarPaths) {
		return "items 必须包含全部 4 个已打包页面"
	}
	seen, enabled := map[string]bool{}, 0
	for _, item := range x.Items {
		if !tabBarPaths[item.PagePath] || seen[item.PagePath] {
			return "pagePath 只能使用 4 个已打包页面，且不能重复"
		}
		seen[item.PagePath] = true
		if strings.TrimSpace(item.Text) == "" || utf8.RuneCountInString(item.Text) > 8 || utf8.RuneCountInString(item.Icon) > 8 {
			return "菜单文案不能为空且最多 8 字，图标最多 8 字"
		}
		if !validProfileLink(item.LinkURL) {
			return "linkUrl 只能是已打包的小程序页面路径或 HTTPS 地址，最多 500 字"
		}
		if item.Enabled {
			enabled++
		}
	}
	if enabled < 2 {
		return "至少启用 2 个菜单"
	}
	if !seen["pages/index/index"] {
		return "必须包含首页"
	}
	for _, item := range x.Items {
		if item.PagePath == "pages/index/index" && !item.Enabled {
			return "首页必须启用"
		}
	}
	return ""
}

func (s *Server) loadTabBar() (TabBarConfig, error) {
	var row AppSetting
	result := s.DB.Where("key = ?", tabBarSettingKey).Limit(1).Find(&row)
	if result.Error != nil {
		return TabBarConfig{}, result.Error
	}
	if result.RowsAffected == 0 {
		return defaultTabBar(), nil
	}
	var config TabBarConfig
	if err := json.Unmarshal([]byte(row.Value), &config); err != nil {
		return TabBarConfig{}, err
	}
	for i := range config.Items {
		if config.Items[i].LinkURL == "" {
			config.Items[i].LinkURL = "/" + config.Items[i].PagePath
		}
	}
	return config, nil
}

func (s *Server) publicTabBar(c *gin.Context) { s.getTabBar(c) }
func (s *Server) adminTabBar(c *gin.Context)  { s.getTabBar(c) }

func (s *Server) getTabBar(c *gin.Context) {
	x, err := s.loadTabBar()
	if err != nil {
		fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "读取底部菜单配置失败")
		return
	}
	ok(c, x)
}

func (s *Server) putTabBar(c *gin.Context) {
	var x TabBarConfig
	if c.ShouldBindJSON(&x) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	for i := range x.Items {
		if x.Items[i].LinkURL == "" {
			x.Items[i].LinkURL = "/" + x.Items[i].PagePath
		}
	}
	if msg := validateTabBar(x); msg != "" {
		fail(c, 400, "VALIDATION_ERROR", msg)
		return
	}
	b, _ := json.Marshal(x)
	row := AppSetting{Key: tabBarSettingKey, Value: string(b)}
	if err := s.DB.Save(&row).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "保存底部菜单配置失败")
		return
	}
	s.audit(c, "update", "app-config", tabBarSettingKey, "更新底部菜单配置")
	ok(c, x)
}
