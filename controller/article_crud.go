package controller

import (
	"github.com/gin-gonic/gin"
	"hugo-editor-go/config"
	"os"
	"path/filepath"
)

// Claude Prompt: Article CRUD operations - Edit, Save, List articles
// 文章的基本增删改查操作

// EditArticle 编辑文章页面
func EditArticle(c *gin.Context) {
	path := c.Query("path")
	fullPath := filepath.Join(config.GetContentDir(), path)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		c.String(500, "读取失败: %v", err)
		return
	}

	content := string(data)
	
	// 分离Front Matter和主体内容
	frontMatter, bodyContent := separateContentAndFrontMatter(content)
	
	// 解析Front Matter获取所有元数据
	title, author, articleType, categories, tags, url, date, isDraft := extractArticleMetadata(content)
	
	// 解析发布日期
	var publishDateStr string
	if date != "" {
		if parsed, err := parseArticleDate(date); err == nil {
			// 转换为HTML datetime-local格式，但保证后续保存时会转为RFC3339
			publishDateStr = parsed.Format("2006-01-02T15:04")
		} else {
			// 如果解析失败，尝试使用原始值
			publishDateStr = date
		}
	}

	// 获取文件创建时间
	fileInfo, _ := os.Stat(fullPath)
	var fileCreateTime string
	if fileInfo != nil {
		// 使用文件修改时间作为创建时间的备选（Linux下无法直接获取创建时间）
		fileCreateTime = fileInfo.ModTime().Format("2006-01-02T15:04")
	}

	c.HTML(200, "article/editor.html", gin.H{
		"Title":           "编辑文章",
		"Path":            path,
		"Content":         content,           // 完整内容，用于保存
		"BodyContent":     bodyContent,       // 主体内容，用于编辑
		"FrontMatter":     frontMatter,       // Front Matter，用于备份
		"IsDraft":         isDraft,
		"ArticleTitle":    title,
		"Author":          author,
		"Type":            articleType,
		"Categories":      categories,
		"Tags":            tags,
		"URL":             url,
		"PublishDate":     publishDateStr,
		"OriginalDate":    date,
		"FileCreateTime":  fileCreateTime,    // 文件创建时间
		"FileName":        filepath.Base(path), // 文件名
	})
}

// SaveArticle 保存文章
func SaveArticle(c *gin.Context) {
	path := c.PostForm("path")
	content := c.PostForm("content")
	fullPath := filepath.Join(config.GetContentDir(), path)

	// 前端JavaScript已经构建了完整的内容（包含正确的draft状态），
	// 所以这里不需要再调用updateDraftStatus函数
	
	os.MkdirAll(filepath.Dir(fullPath), os.ModePerm)
	os.WriteFile(fullPath, []byte(content), 0644)

	c.Redirect(302, "/articles")
}

// ArticleList 文章列表页面
func ArticleList(c *gin.Context) {
	contentType := c.DefaultQuery("type", "post") // 默认显示文章
	articles, err := getArticlesByType(contentType)
	if err != nil {
		c.String(500, "获取内容列表失败: %v", err)
		return
	}

	// 根据内容类型设置页面标题
	var title string
	if contentType == "page" {
		title = "页面管理"
	} else {
		title = "文章管理"  
	}

	c.HTML(200, "article/list.html", gin.H{
		"Title":       title,
		"Articles":    articles,
		"ContentType": contentType,
	})
}

// PageList 页面列表页面
func PageList(c *gin.Context) {
	pages, err := getArticlesByType("page")
	if err != nil {
		c.String(500, "获取页面列表失败: %v", err)
		return
	}

	c.HTML(200, "article/list.html", gin.H{
		"Title":       "页面管理",
		"Articles":    pages,
		"ContentType": "page",
	})
}