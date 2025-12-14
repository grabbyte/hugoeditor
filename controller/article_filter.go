package controller

import (
	"strconv"
	"strings"
	"time"
)

// Claude Prompt: Article filtering and search functionality
// 文章过滤和搜索相关功能

// YearStat 年份统计结构体
type YearStat struct {
	Year  int `json:"year"`
	Count int `json:"count"`
}

// MonthStat 月份统计结构体
type MonthStat struct {
	Year  int        `json:"year"`
	Month time.Month `json:"month"`
	Name  string     `json:"name"`
	Count int        `json:"count"`
}

// filterArticlesByYear 按年份过滤文章
func filterArticlesByYear(articles []ArticleInfo, year int) []ArticleInfo {
	filtered := []ArticleInfo{}
	for _, article := range articles {
		if article.Date.Year() == year {
			filtered = append(filtered, article)
		}
	}
	return filtered
}

// filterArticlesByMonth 按月份过滤文章
func filterArticlesByMonth(articles []ArticleInfo, month time.Month) []ArticleInfo {
	filtered := []ArticleInfo{}
	for _, article := range articles {
		if article.Date.Month() == month {
			filtered = append(filtered, article)
		}
	}
	return filtered
}

// getAvailableYears 获取所有可用的年份
func getAvailableYears(articles []ArticleInfo) []int {
	yearMap := make(map[int]bool)
	for _, article := range articles {
		yearMap[article.Date.Year()] = true
	}
	
	years := []int{}
	for year := range yearMap {
		years = append(years, year)
	}
	
	// 按年份降序排序
	for i := 0; i < len(years)-1; i++ {
		for j := i + 1; j < len(years); j++ {
			if years[i] < years[j] {
				years[i], years[j] = years[j], years[i]
			}
		}
	}
	
	return years
}

// getYearStats 获取年份统计
func getYearStats(articles []ArticleInfo) []YearStat {
	yearCount := make(map[int]int)
	for _, article := range articles {
		yearCount[article.Date.Year()]++
	}
	
	stats := []YearStat{}
	for year, count := range yearCount {
		stats = append(stats, YearStat{
			Year:  year,
			Count: count,
		})
	}
	
	// 按年份降序排序
	for i := 0; i < len(stats)-1; i++ {
		for j := i + 1; j < len(stats); j++ {
			if stats[i].Year < stats[j].Year {
				stats[i], stats[j] = stats[j], stats[i]
			}
		}
	}
	
	return stats
}

// getMonthStats 获取月份统计
func getMonthStats(articles []ArticleInfo) []MonthStat {
	monthCount := make(map[string]int)
	for _, article := range articles {
		key := strconv.Itoa(article.Date.Year()) + "-" + strconv.Itoa(int(article.Date.Month()))
		monthCount[key]++
	}
	
	stats := []MonthStat{}
	for key, count := range monthCount {
		parts := strings.Split(key, "-")
		year, _ := strconv.Atoi(parts[0])
		month, _ := strconv.Atoi(parts[1])
		
		stats = append(stats, MonthStat{
			Year:  year,
			Month: time.Month(month),
			Name:  time.Month(month).String(),
			Count: count,
		})
	}
	
	return stats
}

// filterArticlesBySearch 按搜索关键词过滤文章
func filterArticlesBySearch(articles []ArticleInfo, search string) []ArticleInfo {
	if search == "" {
		return articles
	}
	
	search = strings.ToLower(search)
	filtered := []ArticleInfo{}
	
	for _, article := range articles {
		// 搜索标题、内容、标签、分类
		if strings.Contains(strings.ToLower(article.Title), search) ||
			strings.Contains(strings.ToLower(article.Content), search) ||
			strings.Contains(strings.ToLower(article.Summary), search) ||
			containsInSlice(article.Tags, search) ||
			containsInSlice(article.Categories, search) {
			filtered = append(filtered, article)
		}
	}
	
	return filtered
}

// containsInSlice 检查字符串切片中是否包含指定字符串（不区分大小写）
func containsInSlice(slice []string, search string) bool {
	for _, item := range slice {
		if strings.Contains(strings.ToLower(item), search) {
			return true
		}
	}
	return false
}

// checkIfDraft 检查文章是否为草稿
func checkIfDraft(content string) bool {
	_, _, _, _, _, _, _, isDraft := extractArticleMetadata(content)
	return isDraft
}

// filterArticlesByDraft 按草稿状态过滤文章
func filterArticlesByDraft(articles []ArticleInfo, isDraft bool) []ArticleInfo {
	filtered := []ArticleInfo{}
	for _, article := range articles {
		if article.IsDraft == isDraft {
			filtered = append(filtered, article)
		}
	}
	return filtered
}

// filterArticlesByIssues 过滤有问题的文章
func filterArticlesByIssues(articles []ArticleInfo) []ArticleInfo {
	filtered := []ArticleInfo{}
	for _, article := range articles {
		if len(article.Issues) > 0 {
			filtered = append(filtered, article)
		}
	}
	return filtered
}