package utils

import (
	"fmt"
	"hugo-editor-go/config"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

)

// Claude Prompt: 创建文章缓存管理器，支持启动时扫描、内存缓存和文件监听更新

// ArticleInfo 文章信息结构体（从controller包复制）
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

// ArticleCache 文章缓存管理器
type ArticleCache struct {
	mu       sync.RWMutex
	articles map[string]*ArticleInfo // key为相对路径
	stopCh   chan struct{}
}

var (
	globalArticleCache *ArticleCache
	articleCacheOnce   sync.Once
)

// GetArticleCache 获取全局文章缓存实例（单例模式）
func GetArticleCache() *ArticleCache {
	articleCacheOnce.Do(func() {
		globalArticleCache = &ArticleCache{
			articles: make(map[string]*ArticleInfo),
			stopCh:   make(chan struct{}),
		}
	})
	return globalArticleCache
}

// Initialize 初始化缓存系统
func (ac *ArticleCache) Initialize() error {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	log.Println("[ArticleCache] 开始初始化文章缓存系统...")

	// 1. 执行初始扫描
	if err := ac.initialScan(); err != nil {
		return fmt.Errorf("初始扫描失败: %v", err)
	}

	// 2. 文件监听功能暂时禁用（需要fsnotify依赖）
	// TODO: 后续添加文件监听功能

	log.Printf("[ArticleCache] 缓存系统初始化完成，已缓存 %d 篇文档", len(ac.articles))
	return nil
}

// initialScan 执行初始文档扫描
func (ac *ArticleCache) initialScan() error {
	contentDir := config.GetContentDir()
	if contentDir == "" {
		return fmt.Errorf("内容目录未配置")
	}

	log.Printf("[ArticleCache] 扫描内容目录: %s", contentDir)

	scanCount := 0
	err := filepath.WalkDir(contentDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Printf("[ArticleCache] 跳过错误路径 %s: %v", path, err)
			return nil
		}

		if !d.IsDir() && (strings.HasSuffix(path, ".md") || strings.HasSuffix(path, ".markdown")) {
			relativePath, _ := filepath.Rel(contentDir, path)
			
			fileInfo, err := d.Info()
			if err != nil {
				log.Printf("[ArticleCache] 获取文件信息失败 %s: %v", path, err)
				return nil
			}
			
			// 使用现有的文章解析逻辑
			article := ac.parseArticleFile(path, relativePath, fileInfo.ModTime(), fileInfo.Size())
			ac.articles[relativePath] = article
			
			scanCount++
		}
		return nil
	})

	log.Printf("[ArticleCache] 初始扫描完成，共处理 %d 个文档", scanCount)
	return err
}

// RefreshCache 手动刷新缓存（用于替代文件监听）
func (ac *ArticleCache) RefreshCache() error {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	log.Println("[ArticleCache] 开始手动刷新缓存...")
	
	// 清空现有缓存
	ac.articles = make(map[string]*ArticleInfo)
	
	// 重新扫描
	if err := ac.initialScan(); err != nil {
		return fmt.Errorf("重新扫描失败: %v", err)
	}
	
	log.Printf("[ArticleCache] 缓存刷新完成，共缓存 %d 篇文档", len(ac.articles))
	return nil
}

// GetAllArticles 获取所有文章（不包含内容）
func (ac *ArticleCache) GetAllArticles() []*ArticleInfo {
	ac.mu.RLock()
	defer ac.mu.RUnlock()
	
	articles := make([]*ArticleInfo, 0, len(ac.articles))
	for _, article := range ac.articles {
		// 创建副本，避免并发修改
		articleCopy := *article
		articleCopy.Content = "" // 不包含内容
		articles = append(articles, &articleCopy)
	}
	
	// 按修改时间降序排序
	sort.Slice(articles, func(i, j int) bool {
		return articles[i].Date.After(articles[j].Date)
	})
	
	return articles
}

// GetArticlesByType 根据内容类型获取文章
func (ac *ArticleCache) GetArticlesByType(contentType string) []*ArticleInfo {
	ac.mu.RLock()
	defer ac.mu.RUnlock()
	
	articles := make([]*ArticleInfo, 0)
	for _, article := range ac.articles {
		// 如果指定了内容类型，则只返回对应类型的内容
		if contentType != "" && article.ContentType != contentType {
			continue
		}
		
		// 创建副本
		articleCopy := *article
		articleCopy.Content = "" // 不包含内容
		articles = append(articles, &articleCopy)
	}
	
	// 按修改时间降序排序
	sort.Slice(articles, func(i, j int) bool {
		return articles[i].Date.After(articles[j].Date)
	})
	
	return articles
}

// GetArticleContent 获取指定文章的完整内容
func (ac *ArticleCache) GetArticleContent(relativePath string) *ArticleInfo {
	ac.mu.RLock()
	defer ac.mu.RUnlock()
	
	article, exists := ac.articles[relativePath]
	if !exists {
		return nil
	}
	
	// 如果缓存中没有内容，重新读取文件
	if article.Content == "" {
		contentDir := config.GetContentDir()
		fullPath := filepath.Join(contentDir, relativePath)
		
		data, err := os.ReadFile(fullPath)
		if err != nil {
			log.Printf("[ArticleCache] 读取文件内容失败 %s: %v", fullPath, err)
			return article
		}
		
		// 更新内容到缓存
		article.Content = string(data)
	}
	
	return article
}

// GetCacheStats 获取缓存统计信息
func (ac *ArticleCache) GetCacheStats() map[string]interface{} {
	ac.mu.RLock()
	defer ac.mu.RUnlock()
	
	stats := make(map[string]interface{})
	stats["total_articles"] = len(ac.articles)
	
	postCount := 0
	pageCount := 0
	draftCount := 0
	issueCount := 0
	
	for _, article := range ac.articles {
		if article.ContentType == "post" {
			postCount++
		} else if article.ContentType == "page" {
			pageCount++
		}
		
		if article.IsDraft {
			draftCount++
		}
		
		if len(article.Issues) > 0 {
			issueCount++
		}
	}
	
	stats["posts"] = postCount
	stats["pages"] = pageCount
	stats["drafts"] = draftCount
	stats["issues"] = issueCount
	
	return stats
}

// Stop 停止缓存系统
func (ac *ArticleCache) Stop() {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	
	close(ac.stopCh)
	log.Println("[ArticleCache] 文章缓存系统已停止")
}

// parseArticleFile 解析文章文件（复用现有逻辑）
func (ac *ArticleCache) parseArticleFile(fullPath, relativePath string, modTime time.Time, size int64) *ArticleInfo {
	// 这里需要复用 controller/article_data.go 中的解析逻辑
	// 为了避免循环依赖，我们需要将解析逻辑移到 utils 包中或创建接口
	
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return &ArticleInfo{
			Path: relativePath,
			Date: modTime,
			Size: size,
		}
	}
	
	content := string(data)
	
	// 简化版本的元数据提取（需要后续完善）
	title := extractTitleFromContent(content)
	summary := generateSummaryFromContent(content)
	isDraft := checkIfDraftFromContent(content)
	contentType := determineContentTypeFromPath(relativePath)
	
	return &ArticleInfo{
		Path:          relativePath,
		Title:         title,
		Summary:       summary,
		Date:          modTime,
		FormattedTime: modTime.Format("2006-01-02 15:04"),
		Size:          size,
		IsDraft:       isDraft,
		Categories:    []string{},
		Tags:          []string{},
		URL:           "",
		Issues:        []string{},
		Author:        "",
		Type:          "",
		ContentType:   contentType,
	}
}

// 临时的简化版本解析函数，后续需要优化
func extractTitleFromContent(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
		if strings.HasPrefix(line, "title:") {
			title := strings.TrimSpace(strings.TrimPrefix(line, "title:"))
			return strings.Trim(title, "\"'")
		}
	}
	return "无标题"
}

func generateSummaryFromContent(content string) string {
	// 简化版本摘要生成
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") && !strings.Contains(line, ":") {
			if len(line) > 100 {
				return line[:100] + "..."
			}
			return line
		}
	}
	return ""
}

func checkIfDraftFromContent(content string) bool {
	return strings.Contains(content, "draft: true")
}

func determineContentTypeFromPath(relativePath string) string {
	lowerPath := strings.ToLower(strings.ReplaceAll(relativePath, "\\", "/"))
	pathParts := strings.Split(lowerPath, "/")
	
	for _, part := range pathParts {
		if part == "posts" || part == "post" || part == "blogs" || part == "blog" {
			return "post"
		}
	}
	return "page"
}