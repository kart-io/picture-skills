package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const learningLayoutSettingKey = "learning_layout"

type LearningLayout struct {
	Sections []HomeSection `json:"sections"`
	DailyTip string        `json:"dailyTip"`
}

var learningSectionKeys = map[string]bool{
	"stats": true, "progress": true, "recentChars": true, "achievements": true, "dailyTip": true,
}

func defaultLearningLayout() LearningLayout {
	return LearningLayout{Sections: []HomeSection{
		{Key: "stats", Title: "", Enabled: true},
		{Key: "progress", Title: "📊 学习进度", Icon: "📊", Enabled: true},
		{Key: "recentChars", Title: "✨ 最近学习", Icon: "✨", Enabled: true},
		{Key: "achievements", Title: "🏅 成就勋章", Icon: "🏅", Enabled: true},
		{Key: "dailyTip", Title: "今日学习建议", Icon: "💡", Enabled: true},
	}, DailyTip: "今天读一页喜欢的绘本吧。"}
}

func validateLearningLayout(x LearningLayout) string {
	if len(x.Sections) != len(learningSectionKeys) {
		return "sections 必须包含全部 5 个学习模块"
	}
	seen, enabled := map[string]bool{}, 0
	for _, section := range x.Sections {
		if !learningSectionKeys[section.Key] || seen[section.Key] {
			return "模块 key 无效或重复"
		}
		seen[section.Key] = true
		if section.Key != "stats" && (strings.TrimSpace(section.Title) == "" || utf8.RuneCountInString(section.Title) > 30) {
			return "模块标题不能为空且最多 30 字"
		}
		if section.Key == "stats" && utf8.RuneCountInString(section.Title) > 30 {
			return "模块标题最多 30 字"
		}
		if utf8.RuneCountInString(section.Icon) > 8 {
			return "模块图标最多 8 字"
		}
		if section.Enabled {
			enabled++
		}
	}
	if enabled == 0 {
		return "至少启用 1 个学习模块"
	}
	if strings.TrimSpace(x.DailyTip) == "" || utf8.RuneCountInString(x.DailyTip) > 200 {
		return "dailyTip 不能为空且最多 200 字"
	}
	return ""
}

func (s *Server) loadLearningLayout() (LearningLayout, error) {
	var row AppSetting
	result := s.DB.Where("key = ?", learningLayoutSettingKey).Limit(1).Find(&row)
	if result.Error != nil {
		return LearningLayout{}, result.Error
	}
	if result.RowsAffected == 0 {
		return defaultLearningLayout(), nil
	}
	var x LearningLayout
	if err := json.Unmarshal([]byte(row.Value), &x); err != nil {
		return LearningLayout{}, err
	}
	return x, nil
}

func (s *Server) getLearningLayout(c *gin.Context) {
	x, err := s.loadLearningLayout()
	if err != nil {
		fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "读取学习配置失败")
		return
	}
	ok(c, x)
}

func (s *Server) putLearningLayout(c *gin.Context) {
	var x LearningLayout
	if c.ShouldBindJSON(&x) != nil {
		fail(c, 400, "VALIDATION_ERROR", "JSON 不合法")
		return
	}
	if msg := validateLearningLayout(x); msg != "" {
		fail(c, 400, "VALIDATION_ERROR", msg)
		return
	}
	b, _ := json.Marshal(x)
	if err := s.DB.Save(&AppSetting{Key: learningLayoutSettingKey, Value: string(b)}).Error; err != nil {
		fail(c, 500, "INTERNAL_ERROR", "保存学习配置失败")
		return
	}
	s.audit(c, "update", "app-config", learningLayoutSettingKey, "更新学习模块配置")
	ok(c, x)
}
