package controller

import (
	"fmt"
	"hugo-editor-go/utils"
	"io/ioutil"
	"os"
	"regexp"
	"strings"
	"time"
)

// Claude Prompt: Article data processing - reading, parsing, metadata extraction
// 文章数据处理相关功能

// ArticleInfo 文章信息结构体
type ArticleInfo struct {
	Path          string    `json:"path"`
	Title         string    `json:"title"`
	Content       string    `json:"content,omitempty"`
	Summary       string    `json:"summary,omitempty"`
	Date          time.Time `json:"date"`
	FormattedTime string    `json:"formatted_time"`
	Size          int64     `json:"size"`
	IsDraft       bool      `json:"is_draft"`
	Categories    []string  `json:"categories"`
	Tags          []string  `json:"tags"`
	URL           string    `json:"url"`
	Issues        []string  `json:"issues,omitempty"`
	Author        string    `json:"author"`
	Type          string    `json:"type"`
	ContentType   string    `json:"content_type"` // "post" 或 "page"
}

// determineContentType 判断内容类型：根据路径判断是文章还是页面
func determineContentType(relativePath string) string {
	// 将路径转换为小写以便匹配，并统一使用正斜杠
	lowerPath := strings.ToLower(strings.ReplaceAll(relativePath, "\\", "/"))
	pathParts := strings.Split(lowerPath, "/")
	
	// 调试信息：打印路径分析过程
	fmt.Printf("[DEBUG] 分析路径: %s -> %s -> %v\n", relativePath, lowerPath, pathParts)
	
	// 检查路径中是否包含文章目录
	for _, part := range pathParts {
		if part == "posts" || part == "post" || part == "blogs" || part == "blog" {
			fmt.Printf("[DEBUG] 找到文章目录: %s -> 类型: post\n", part)
			return "post"
		}
	}
	
	// 其他都当作页面处理
	fmt.Printf("[DEBUG] 未找到文章目录 -> 类型: page\n")
	return "page"
}

// getAllArticles 获取所有文章信息（不包含内容）
func getAllArticles() ([]ArticleInfo, error) {
	cache := utils.GetArticleCache()
	articles := cache.GetAllArticles()
	
	// 转换为controller.ArticleInfo类型
	result := make([]ArticleInfo, len(articles))
	for i, article := range articles {
		result[i] = convertFromCacheArticle(article)
	}
	
	return result, nil
}

// getArticlesByType 根据内容类型获取文章信息
func getArticlesByType(contentType string) ([]ArticleInfo, error) {
	cache := utils.GetArticleCache()
	articles := cache.GetArticlesByType(contentType)
	
	// 转换为controller.ArticleInfo类型
	result := make([]ArticleInfo, len(articles))
	for i, article := range articles {
		result[i] = convertFromCacheArticle(article)
	}
	
	return result, nil
}

// convertFromCacheArticle 从缓存文章类型转换为控制器文章类型
func convertFromCacheArticle(cacheArticle *utils.ArticleInfo) ArticleInfo {
	return ArticleInfo{
		Path:          cacheArticle.Path,
		Title:         cacheArticle.Title,
		Content:       cacheArticle.Content,
		Summary:       cacheArticle.Summary,
		Date:          cacheArticle.Date,
		FormattedTime: cacheArticle.FormattedTime,
		Size:          cacheArticle.Size,
		IsDraft:       cacheArticle.IsDraft,
		Categories:    cacheArticle.Categories,
		Tags:          cacheArticle.Tags,
		URL:           cacheArticle.URL,
		Issues:        cacheArticle.Issues,
		Author:        cacheArticle.Author,
		Type:          cacheArticle.Type,
		ContentType:   cacheArticle.ContentType,
	}
}

// getAllArticlesWithContent 获取所有文章信息（包含内容）
func getAllArticlesWithContent() ([]ArticleInfo, error) {
	cache := utils.GetArticleCache()
	cacheArticles := cache.GetAllArticles()
	
	// 转换为controller.ArticleInfo类型并获取内容
	result := make([]ArticleInfo, len(cacheArticles))
	for i, cacheArticle := range cacheArticles {
		// 获取包含内容的文章
		articleWithContent := cache.GetArticleContent(cacheArticle.Path)
		if articleWithContent != nil {
			result[i] = convertFromCacheArticle(articleWithContent)
		} else {
			result[i] = convertFromCacheArticle(cacheArticle)
		}
	}
	
	return result, nil
}

// readArticleContent 读取文章内容
func readArticleContent(filePath string) (content, title, summary string, isDraft bool) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", "", "", false
	}
	
	content = string(data)
	title = extractTitle(content)
	summary = generateSummary(content)
	isDraft = checkIfDraft(content)
	
	return
}

// readArticleContentWithAnalysis 读取文章内容并进行深度分析
func readArticleContentWithAnalysis(filePath, relativePath string, modTime time.Time, size int64) ArticleInfo {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return ArticleInfo{
			Path: relativePath,
			Date: modTime,
			Size: size,
		}
	}
	
	content := string(data)
	
	// 提取元数据
	title, author, articleType, categories, tags, url, date, isDraft := extractArticleMetadata(content)
	
	// 解析日期
	var articleDate time.Time
	if date != "" {
		if parsed, err := parseArticleDate(date); err == nil {
			articleDate = parsed
		} else {
			// 解析失败时使用文件修改时间
			articleDate = modTime
		}
	} else {
		articleDate = modTime
	}
	
	// 检测问题
	issues := detectArticleIssues(content, title, categories, tags, url, date, filePath)
	
	// 生成摘要
	summary := generateSummary(content)
	
	return ArticleInfo{
		Path:          relativePath,
		Title:         title,
		Summary:       summary,
		Date:          articleDate,
		FormattedTime: articleDate.Format("2006-01-02 15:04"),
		Size:          size,
		IsDraft:       isDraft,
		Categories:    categories,
		Tags:          tags,
		URL:           url,
		Issues:        issues,
		Author:        author,
		Type:          articleType,
	}
}

// extractArticleMetadata 从文章内容中提取元数据
func extractArticleMetadata(content string) (title, author, articleType string, categories, tags []string, url, date string, isDraft bool) {
	// 标准化行尾符号，将CRLF转换为LF
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")
	
	// 使用正则表达式匹配YAML front matter
	yamlPattern := regexp.MustCompile(`(?s)^---\n(.*?)\n---`)
	matches := yamlPattern.FindStringSubmatch(content)
	
	if len(matches) < 2 {
		// 如果没有找到YAML front matter，返回默认值
		return "", "", "", []string{}, []string{}, "", "", false
	}
	
	yamlContent := matches[1]
	lines := strings.Split(yamlContent, "\n")
	
	// 用于跟踪多行数组的状态
	var currentField string
	var isInArray bool
	var arrayItems []string
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		
		// 检查是否是数组项
		if strings.HasPrefix(line, "- ") && isInArray {
			item := strings.TrimSpace(strings.TrimPrefix(line, "- "))
			if item != "" {
				arrayItems = append(arrayItems, item)
			}
			continue
		}
		
		// 如果之前在处理数组，现在需要保存并重置
		if isInArray {
			switch currentField {
			case "categories":
				categories = append(categories, arrayItems...)
			case "tags":
				tags = append(tags, arrayItems...)
			}
			isInArray = false
			arrayItems = []string{}
			currentField = ""
		}
		
		// 解析字段
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) != 2 {
				continue
			}
			
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			
			switch key {
			case "title":
				title = strings.Trim(value, "\"'")
			case "author":
				author = strings.Trim(value, "\"'")
			case "type":
				articleType = strings.Trim(value, "\"'")
			case "url":
				url = strings.Trim(value, "\"'")
			case "date":
				date = strings.Trim(value, "\"'")
			case "draft":
				isDraft = strings.ToLower(strings.Trim(value, "\"'")) == "true"
			case "categories":
				if value == "" {
					// 空值，可能后面有数组项
					isInArray = true
					currentField = "categories"
				} else {
					// 行内格式：categories: [cat1, cat2] 或 categories: "cat1,cat2"
					categories = utils.ParseTagString(value)
				}
			case "tags":
				if value == "" {
					// 空值，可能后面有数组项
					isInArray = true
					currentField = "tags"
				} else {
					// 行内格式：tags: [tag1, tag2] 或 tags: "tag1,tag2"
					tags = utils.ParseTagString(value)
				}
			}
		}
	}
	
	// 处理最后的数组（如果文件结尾是数组）
	if isInArray {
		switch currentField {
		case "categories":
			categories = append(categories, arrayItems...)
		case "tags":
			tags = append(tags, arrayItems...)
		}
	}
	
	return
}

// separateContentAndFrontMatter 分离Front Matter和内容
func separateContentAndFrontMatter(content string) (frontMatter, bodyContent string) {
	// 标准化行尾符号，将CRLF转换为LF
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")
	
	// 检查是否以---开头
	if !strings.HasPrefix(content, "---\n") {
		// 如果没有front matter，整个内容作为body
		frontMatter = ""
		bodyContent = strings.TrimSpace(content)
		return
	}
	
	// 寻找第二个---的位置
	lines := strings.Split(content, "\n")
	var frontMatterEndLine int = -1
	
	// 从第二行开始查找（第一行是开始的---）
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			frontMatterEndLine = i
			break
		}
	}
	
	if frontMatterEndLine == -1 {
		// 没有找到结束的---，当作普通内容处理
		frontMatter = ""
		bodyContent = strings.TrimSpace(content)
		return
	}
	
	// 分离front matter和body content
	frontMatterLines := lines[0:frontMatterEndLine+1]
	frontMatter = strings.TrimSpace(strings.Join(frontMatterLines, "\n"))
	
	if frontMatterEndLine+1 < len(lines) {
		bodyLines := lines[frontMatterEndLine+1:]
		bodyContent = strings.TrimSpace(strings.Join(bodyLines, "\n"))
	} else {
		bodyContent = ""
	}
	
	return
}

// updateDraftStatus 更新文章内容中的draft状态
func updateDraftStatus(content string, isDraft bool) string {
	// 正则表达式匹配YAML front matter
	yamlPattern := regexp.MustCompile(`(?s)^(---\n)(.*?)(\n---)`)
	matches := yamlPattern.FindStringSubmatch(content)
	
	if len(matches) < 4 {
		// 如果没有找到front matter，添加一个新的
		draftStatus := "false"
		if isDraft {
			draftStatus = "true"
		}
		newFrontMatter := fmt.Sprintf("---\ndraft: %s\n---\n", draftStatus)
		return newFrontMatter + content
	}
	
	frontMatterContent := matches[2]
	lines := strings.Split(frontMatterContent, "\n")
	
	// 检查是否已经有draft字段
	draftFound := false
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "draft:") {
			draftStatus := "false"
			if isDraft {
				draftStatus = "true"
			}
			lines[i] = "draft: " + draftStatus
			draftFound = true
			break
		}
	}
	
	// 如果没有找到draft字段，添加一个
	if !draftFound {
		draftStatus := "false"
		if isDraft {
			draftStatus = "true"
		}
		lines = append(lines, "draft: "+draftStatus)
	}
	
	// 重构front matter
	newFrontMatter := matches[1] + strings.Join(lines, "\n") + matches[3]
	
	// 获取front matter后面的内容
	restContent := content[len(matches[0]):]
	
	return newFrontMatter + restContent
}

// extractBodyContent 提取文章正文内容（去除Front Matter）
func extractBodyContent(content string) string {
	// 匹配YAML front matter
	yamlPattern := regexp.MustCompile(`(?s)^---\n.*?\n---\n`)
	
	// 去除front matter
	bodyContent := yamlPattern.ReplaceAllString(content, "")
	
	return strings.TrimSpace(bodyContent)
}