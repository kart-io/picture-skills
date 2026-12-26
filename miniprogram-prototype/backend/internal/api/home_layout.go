package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const homeLayoutSettingKey = "home_layout"

type HomeSection struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	Icon    string `json:"icon"`
	Enabled bool   `json:"enabled"`
}

type HomeLayout struct {
	Sections []HomeSection `json:"sections"`
}

var homeSectionTitles = map[string]string{
	"search": "搜索绘本、汉字...", "continueReading": "📖 继续阅读", "categories": "分类导航",
	"featured": "推荐绘本", "hotStories": "🔥 热门绘本", "ageGroups": "👶 按年龄推荐",
}

var homeSectionIcons = map[string]string{
	"search": "🔍", "continueReading": "📖", "categories": "🗂️",
	"featured": "✨", "hotStories": "🔥", "ageGroups": "👶",
}

func defaultHomeLayout() HomeLayout {
	return HomeLayout{Sections: []HomeSection{
		{Key: "search", Title: homeSectionTitles["search"], Icon: homeSectionIcons["search"], Enabled: true},
		{Key: "continueReading", Title: homeSectionTitles["continueReading"], Icon: homeSectionIcons["continueReading"], Enabled: true},
		{Key: "categories", Title: homeSectionTitles["categories"], Icon: homeSectionIcons["categories"], Enabled: true},
		{Key: "featured", Title: homeSectionTitles["featured"], Icon: homeSectionIcons["featured"], Enabled: true},
		{Key: "hotStories", Title: homeSectionTitles["hotStories"], Icon: homeSectionIcons["hotStories"], Enabled: true},
		{Key: "ageGroups", Title: homeSectionTitles["ageGroups"], Icon: homeSectionIcons["ageGroups"], Enabled: true},
	}}
}

func validateHomeLayout(x HomeLayout) string {
	if len(x.Sections) != len(homeSectionTitles) {
		return "sections 必须包含全部 6 个首页模块"
	}
	seen, enabled := map[string]bool{}, 0
	for _, section := range x.Sections {
		if _, valid := homeSectionTitles[section.Key]; !valid || seen[section.Key] {
			return "模块 key 无效或重复"
		}
		seen[section.Key] = true
		if section.Key != "categories" && (strings.TrimSpace(section.Title) == "" || utf8.RuneCountInString(section.Title) > 30) {
			return "模块标题不能为空且最多 30 字"
		}
		if utf8.RuneCountInString(section.Icon) > 8 {
			return "模块图标最多 8 字"
		}
		if section.Key == "categories" && utf8.RuneCountInString(section.Title) > 30 {
			return "模块标题最多 30 字"
		}
		if section.Enabled {
			enabled++
		}
	}
	if enabled == 0 {
		return "至少启用 1 个首页模块"
	}
	return ""
}

func (s *Server) loadHomeLayout() (HomeLayout, error) {
	var row AppSetting
	result := s.DB.Where("key = ?", homeLayoutSettingKey).Limit(1).Find(&row)
	if result.Error != nil {
		return HomeLayout{}, result.Error
	}
	if result.RowsAffected == 0 {
		return defaultHomeLayout(), nil
	}
	var x HomeLayout
	if err := json.Unmarshal([]byte(row.Value), &x); err != nil {
		return HomeLayout{}, err
	}
	return x, nil
}

func (s *Server) publicHomeLayout(c *gin.Context) { s.getHomeLayout(c) }
func (s *Server) adminHomeLayout(c *gin.Context)  { s.getHomeLayout(c) }
func (s *Server) getHomeLayout(c *gin.Context) {
	x, err := s.loadHomeLayout()
	if err != nil {
		fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "读取首页配置失败")
		return
	}
	ok(c, x)
}

func (s *Server) putHomeLayout(c *gin.Context) {
	var x HomeLayout
	if c.ShouldBindJSON(&x) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	if msg := validateHomeLayout(x); msg != "" {
		fail(c, 400, "VALIDATION_ERROR", msg)
		return
	}
	b, _ := json.Marshal(x)
	if err := s.DB.Save(&AppSetting{Key: homeLayoutSettingKey, Value: string(b)}).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "保存首页配置失败")
		return
	}
	s.audit(c, "update", "app-config", homeLayoutSettingKey, "更新首页模块配置")
	ok(c, x)
}
