package controller

import (
	"github.com/gin-gonic/gin"
	"hugo-editor-go/config"
	"hugo-editor-go/utils"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Claude Prompt: Article API endpoints - REST API for article management
// 文章API接口相关功能

// GetArticlesAPI 获取文章列表API
func GetArticlesAPI(c *gin.Context) {
	// 获取查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := c.Query("search")
	year, _ := strconv.Atoi(c.Query("year"))
	month, _ := strconv.Atoi(c.Query("month"))
	isDraftParam := c.Query("is_draft")
	showIssues := c.Query("show_issues") == "true"
	contentType := c.DefaultQuery("content_type", "post") // 默认只返回文章，"post", "page", 或"all"(全部)
	
	// 如果参数是"all"，则返回所有类型
	if contentType == "all" {
		contentType = ""
	}
	
	// 根据内容类型获取文章
	articles, err := getArticlesByType(contentType)
	if err != nil {
		c.JSON(500, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	// 应用过滤条件
	filteredArticles := articles
	
	// 按搜索关键词过滤
	if search != "" {
		filteredArticles = filterArticlesBySearch(filteredArticles, search)
	}
	
	// 按年份过滤
	if year > 0 {
		filteredArticles = filterArticlesByYear(filteredArticles, year)
	}
	
	// 按月份过滤
	if month > 0 {
		filteredArticles = filterArticlesByMonth(filteredArticles, time.Month(month))
	}
	
	// 按草稿状态过滤
	if isDraftParam != "" {
		isDraft := isDraftParam == "true"
		filteredArticles = filterArticlesByDraft(filteredArticles, isDraft)
	}
	
	// 按问题状态过滤
	if showIssues {
		filteredArticles = filterArticlesByIssues(filteredArticles)
	}
	
	// 计算分页
	total := len(filteredArticles)
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	
	if page < 1 {
		page = 1
	}
	if page > totalPages && totalPages > 0 {
		page = totalPages
	}
	
	start := (page - 1) * limit
	end := start + limit
	
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	
	paginatedArticles := filteredArticles[start:end]
	
	// 构建响应
	response := gin.H{
		"success": true,
		"data": gin.H{
			"articles": paginatedArticles,
			"pagination": gin.H{
				"page":        page,
				"limit":       limit,
				"total":       total,
				"total_pages": totalPages,
				"has_prev":    page > 1,
				"has_next":    page < totalPages,
			},
		},
	}
	
	// 如果请求统计信息
	if c.Query("include_stats") == "true" {
		yearStats := getYearStats(articles)
		monthStats := getMonthStats(articles)
		availableYears := getAvailableYears(articles)
		
		response["data"].(gin.H)["stats"] = gin.H{
			"year_stats":      yearStats,
			"month_stats":     monthStats,
			"available_years": availableYears,
		}
	}
	
	c.JSON(200, response)
}

// GetArticleStatsAPI 获取文章统计API
func GetArticleStatsAPI(c *gin.Context) {
	articles, err := getAllArticles()
	if err != nil {
		c.JSON(500, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	// 计算统计信息
	totalArticles := len(articles)
	draftCount := len(filterArticlesByDraft(articles, true))
	publishedCount := totalArticles - draftCount
	articlesWithIssues := len(filterArticlesByIssues(articles))
	
	// 年份统计
	yearStats := getYearStats(articles)
	
	// 月份统计
	monthStats := getMonthStats(articles)
	
	// 可用年份
	availableYears := getAvailableYears(articles)
	
	// 最近文章
	recentArticles := articles
	if len(recentArticles) > 10 {
		recentArticles = recentArticles[:10]
	}
	
	c.JSON(200, gin.H{
		"success": true,
		"data": gin.H{
			"summary": gin.H{
				"total_articles":        totalArticles,
				"published_articles":    publishedCount,
				"draft_articles":        draftCount,
				"articles_with_issues":  articlesWithIssues,
			},
			"year_stats":      yearStats,
			"month_stats":     monthStats,
			"available_years": availableYears,
			"recent_articles": recentArticles,
		},
	})
}

// CheckHugoServerAPI 检查Hugo服务器状态API
func CheckHugoServerAPI(c *gin.Context) {
	// 检查Hugo是否已安装
	_, err := exec.LookPath("hugo")
	if err != nil {
		c.JSON(200, gin.H{
			"success":    true,
			"running":    false,
			"available":  false,
			"message":    "Hugo未安装",
		})
		return
	}
	
	// 检查Hugo服务器是否运行
	manager := utils.GetHugoServeManager()
	isRunning := manager.IsRunning()
	
	var port int
	var url string
	if isRunning {
		port = manager.GetPort()
		url = "http://localhost:" + strconv.Itoa(port)
	}
	
	c.JSON(200, gin.H{
		"success":   true,
		"running":   isRunning,
		"available": true,
		"port":      port,
		"url":       url,
		"message":   getHugoServerStatusMessage(isRunning),
	})
}

// GetHugoServerStatusAPI 获取Hugo服务器详细状态API
func GetHugoServerStatusAPI(c *gin.Context) {
	// 检查Hugo是否已安装
	_, err := exec.LookPath("hugo")
	if err != nil {
		c.JSON(200, gin.H{
			"success":     true,
			"installed":   false,
			"running":     false,
			"message":     "Hugo未安装",
		})
		return
	}
	
	// 获取Hugo版本
	hugoVersion := getHugoVersion()
	
	// 检查服务器状态
	manager := utils.GetHugoServeManager()
	isRunning := manager.IsRunning()
	port := 0
	var url string
	var pid int
	
	if isRunning {
		port = manager.GetPort()
		url = "http://localhost:" + strconv.Itoa(port)
		// PID is not directly exposed, using 0 as placeholder
		pid = 0
	}
	
	// 获取项目配置路径
	projectPath := config.GetHugoProjectPath()
	configPath := projectPath + "/config.toml" // Simple config path
	
	c.JSON(200, gin.H{
		"success":       true,
		"installed":     true,
		"running":       isRunning,
		"version":       hugoVersion,
		"port":          port,
		"url":           url,
		"pid":           pid,
		"project_path":  projectPath,
		"config_path":   configPath,
		"message":       getHugoServerStatusMessage(isRunning),
	})
}

// getHugoVersion 获取Hugo版本
func getHugoVersion() string {
	cmd := exec.Command("hugo", "version")
	output, err := cmd.Output()
	if err != nil {
		return "未知版本"
	}
	
	version := strings.TrimSpace(string(output))
	// 提取版本号
	if strings.Contains(version, "hugo v") {
		parts := strings.Split(version, " ")
		for _, part := range parts {
			if strings.HasPrefix(part, "v") {
				return strings.TrimPrefix(part, "v")
			}
		}
	}
	
	return version
}

// getHugoServerStatusMessage 获取Hugo服务器状态消息
func getHugoServerStatusMessage(isRunning bool) string {
	if isRunning {
		return "Hugo开发服务器正在运行"
	}
	return "Hugo开发服务器未运行"
}

// GetPagesAPI 获取页面列表API
func GetPagesAPI(c *gin.Context) {
	// 获取查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := c.Query("search")
	showIssues := c.Query("show_issues") == "true"
	
	// 只获取页面类型的内容
	articles, err := getArticlesByType("page")
	if err != nil {
		c.JSON(500, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	// 应用过滤条件
	filteredArticles := articles
	
	// 按搜索关键词过滤
	if search != "" {
		filteredArticles = filterArticlesBySearch(filteredArticles, search)
	}
	
	// 过滤问题文章
	if showIssues {
		filteredArticles = filterArticlesByIssues(filteredArticles)
	}
	
	// 分页处理
	totalCount := len(filteredArticles)
	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))
	
	// 确保页码在有效范围内
	if page < 1 {
		page = 1
	}
	if page > totalPages && totalPages > 0 {
		page = totalPages
	}
	
	// 计算分页
	start := (page - 1) * limit
	end := start + limit
	
	if start > totalCount {
		start = totalCount
	}
	if end > totalCount {
		end = totalCount
	}
	
	paginatedArticles := filteredArticles[start:end]
	
	c.JSON(200, gin.H{
		"success": true,
		"data": gin.H{
			"pages": paginatedArticles,
			"pagination": gin.H{
				"current_page": page,
				"total_pages":  totalPages,
				"total_count":  totalCount,
				"limit":        limit,
			},
		},
	})
}

// GetPageStatsAPI 获取页面统计信息API
func GetPageStatsAPI(c *gin.Context) {
	pages, err := getArticlesByType("page")
	if err != nil {
		c.JSON(500, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	totalPages := len(pages)
	issuePages := 0
	
	for _, page := range pages {
		if len(page.Issues) > 0 {
			issuePages++
		}
	}
	
	c.JSON(200, gin.H{
		"success": true,
		"data": gin.H{
			"total_pages":  totalPages,
			"issue_pages":  issuePages,
			"normal_pages": totalPages - issuePages,
		},
	})
}