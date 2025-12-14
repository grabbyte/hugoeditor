package controller

import (
	"hugo-editor-go/config"
	"path/filepath"
	"regexp"
	"strings"
	"os"
)

// Claude Prompt: Article content analysis - title extraction, summary generation, issue detection
// 文章内容分析相关功能

// extractTitle 从文章内容中提取标题
func extractTitle(content string) string {
	// 首先尝试从Front Matter中提取title
	title, _, _, _, _, _, _, _ := extractArticleMetadata(content)
	if title != "" {
		return title
	}
	
	// 如果Front Matter中没有title，尝试从内容中提取第一个H1标题
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "# "))
		}
	}
	
	// 如果都没有，返回"无标题"
	return "无标题"
}

// generateSummary 生成文章摘要
func generateSummary(content string) string {
	// 移除Front Matter
	bodyContent := extractBodyContent(content)
	
	// 移除Markdown标记
	summary := removeMarkdownSyntax(bodyContent)
	
	// 截取前200个字符作为摘要
	runes := []rune(summary)
	if len(runes) <= 200 {
		return summary
	}
	
	// 截取前200个字符，并在最后添加省略号
	truncated := string(runes[:200])
	
	// 尝试在单词边界截断（对于英文）
	lastSpace := strings.LastIndex(truncated, " ")
	if lastSpace > 150 { // 如果最后一个空格位置合理
		truncated = truncated[:lastSpace]
	}
	
	return truncated + "..."
}

// removeMarkdownSyntax 移除Markdown语法标记
func removeMarkdownSyntax(content string) string {
	// 移除常见的Markdown语法
	patterns := []struct {
		pattern string
		replace string
	}{
		{`\*\*(.*?)\*\*`, "$1"},           // **bold**
		{`\*(.*?)\*`, "$1"},               // *italic*
		{`__(.*?)__`, "$1"},               // __bold__
		{`_(.*?)_`, "$1"},                 // _italic_
		{`~~(.*?)~~`, "$1"},               // ~~strikethrough~~
		{"`([^`]*)`", "$1"},               // `code`
		{`\[([^\]]*)\]\([^\)]*\)`, "$1"},  // [link](url)
		{`!\[([^\]]*)\]\([^\)]*\)`, "$1"}, // ![alt](image)
		{`#{1,6}\s*(.*)`, "$1"},           // # headers
		{`>\s*(.*)`, "$1"},                // > blockquote
		{`-\s*(.*)`, "$1"},                // - list item
		{`\*\s*(.*)`, "$1"},               // * list item
		{`\+\s*(.*)`, "$1"},               // + list item
		{`\d+\.\s*(.*)`, "$1"},            // 1. numbered list
		{`\|.*\|`, ""},                    // | table |
		{`---+`, ""},                      // horizontal rule
		{`\*\*\*+`, ""},                   // horizontal rule
		{`___+`, ""},                      // horizontal rule
	}
	
	result := content
	for _, p := range patterns {
		re := regexp.MustCompile(p.pattern)
		result = re.ReplaceAllString(result, p.replace)
	}
	
	// 清理多余的空白字符
	result = regexp.MustCompile(`\s+`).ReplaceAllString(result, " ")
	result = strings.TrimSpace(result)
	
	return result
}

// detectArticleIssues 检测文章问题
func detectArticleIssues(content, title string, categories, tags []string, url, date, filePath string) []string {
	issues := []string{}
	
	// 检查标题
	if title == "" || title == "无标题" {
		issues = append(issues, "缺少标题")
	}
	
	if containsSpecialChars(title) {
		issues = append(issues, "标题包含特殊字符")
	}
	
	// 检查日期
	if date == "" {
		issues = append(issues, "缺少日期")
	} else if !isValidHugoDate(date) {
		issues = append(issues, "日期格式无效")
	}
	
	// 检查分类
	if len(categories) == 0 {
		issues = append(issues, "缺少分类")
	}
	
	// 检查标签
	if len(tags) == 0 {
		issues = append(issues, "缺少标签")
	}
	
	// 检查内容长度
	bodyContent := extractBodyContent(content)
	if len(strings.TrimSpace(bodyContent)) < 100 {
		issues = append(issues, "内容过短")
	}
	
	// 检查是否有损坏的图片链接
	brokenImages := detectBrokenImages(content, filePath)
	if len(brokenImages) > 0 {
		issues = append(issues, "包含损坏的图片链接")
	}
	
	// 检查URL slug
	if url != "" {
		if strings.Contains(url, " ") {
			issues = append(issues, "URL包含空格")
		}
		// Check for Chinese characters using a pre-compiled regex or character range check
		containsChinese := false
		for _, r := range url {
			if r >= 0x4e00 && r <= 0x9fa5 {
				containsChinese = true
				break
			}
		}
		if strings.Contains(url, "中文") || containsChinese {
			issues = append(issues, "URL包含中文字符")
		}
	}
	
	return issues
}

// containsSpecialChars 检查标题是否包含特殊字符
func containsSpecialChars(title string) bool {
	// 检查是否包含可能导致URL或文件系统问题的字符
	specialChars := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|", "%"}
	for _, char := range specialChars {
		if strings.Contains(title, char) {
			return true
		}
	}
	return false
}

// detectBrokenImages 检测损坏的图片链接
func detectBrokenImages(content, filePath string) []string {
	brokenImages := []string{}
	
	// 匹配Markdown图片语法
	imagePattern := regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)
	matches := imagePattern.FindAllStringSubmatch(content, -1)
	
	for _, match := range matches {
		if len(match) >= 3 {
			imagePath := match[2]
			
			// 跳过外部链接
			if strings.HasPrefix(imagePath, "http://") || strings.HasPrefix(imagePath, "https://") {
				continue
			}
			
			// 检查相对路径的图片是否存在
			var fullImagePath string
			if strings.HasPrefix(imagePath, "/") {
				// 绝对路径（相对于站点根目录）
				fullImagePath = filepath.Join(config.GetHugoProjectPath(), "static", strings.TrimPrefix(imagePath, "/"))
			} else {
				// 相对路径（相对于当前文章）
				articleDir := filepath.Dir(filePath)
				fullImagePath = filepath.Join(articleDir, imagePath)
			}
			
			// 检查文件是否存在
			if _, err := os.Stat(fullImagePath); os.IsNotExist(err) {
				brokenImages = append(brokenImages, imagePath)
			}
		}
	}
	
	return brokenImages
}