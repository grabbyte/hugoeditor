package utils

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/url"
	"regexp"
	"strings"
	"time"
	"golang.org/x/crypto/bcrypt"
)

// Claude Prompt: 创建安全工具集，提供输入验证、XSS防护、CSRF保护等安全功能

// SecurityConfig 安全配置
type SecurityConfig struct {
	EnableCSRF           bool
	CSRFTokenExpiry      time.Duration
	MaxUploadSize        int64
	AllowedFileTypes     []string
	AllowedImageTypes    []string
	RateLimitRequests    int
	RateLimitWindow      time.Duration
	EnableContentSecurity bool
}

// GetDefaultSecurityConfig 获取默认安全配置
func GetDefaultSecurityConfig() SecurityConfig {
	return SecurityConfig{
		EnableCSRF:        true,
		CSRFTokenExpiry:   time.Hour * 2,
		MaxUploadSize:     10 * 1024 * 1024, // 10MB
		AllowedFileTypes:  []string{".md", ".txt", ".json", ".yaml", ".yml", ".toml"},
		AllowedImageTypes: []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg"},
		RateLimitRequests: 100,
		RateLimitWindow:   time.Minute,
		EnableContentSecurity: true,
	}
}

// InputValidator 输入验证器
type InputValidator struct {
	config SecurityConfig
}

// NewInputValidator 创建输入验证器
func NewInputValidator(config SecurityConfig) *InputValidator {
	return &InputValidator{config: config}
}

// ValidateArticleTitle 验证文章标题
func (v *InputValidator) ValidateArticleTitle(title string) error {
	if len(title) == 0 {
		return fmt.Errorf("标题不能为空")
	}
	if len(title) > 200 {
		return fmt.Errorf("标题长度不能超过200个字符")
	}
	
	// 检查危险字符
	dangerousChars := []string{"<", ">", "\"", "'", "&", "javascript:", "data:", "vbscript:"}
	for _, char := range dangerousChars {
		if strings.Contains(strings.ToLower(title), strings.ToLower(char)) {
			return fmt.Errorf("标题包含不允许的字符: %s", char)
		}
	}
	
	return nil
}

// ValidateURL 验证URL安全性
func (v *InputValidator) ValidateURL(rawURL string) error {
	if rawURL == "" {
		return nil // 允许空URL
	}
	
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("无效的URL格式: %v", err)
	}
	
	// 只允许http和https协议
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("只允许http或https协议")
	}
	
	// 阻止本地地址访问（防止SSRF）
	if isLocalAddress(parsedURL.Host) {
		return fmt.Errorf("不允许访问本地地址")
	}
	
	return nil
}

// ValidateFilePath 验证文件路径安全性
func (v *InputValidator) ValidateFilePath(path string) error {
	// 防止路径遍历攻击
	if strings.Contains(path, "..") {
		return fmt.Errorf("文件路径包含非法字符")
	}
	
	// 防止绝对路径（除非明确允许）
	if strings.HasPrefix(path, "/") || strings.Contains(path, ":") {
		return fmt.Errorf("不允许绝对路径")
	}
	
	return nil
}

// ValidateFileType 验证文件类型
func (v *InputValidator) ValidateFileType(filename string, isImage bool) error {
	ext := strings.ToLower(getFileExtension(filename))
	
	var allowedTypes []string
	if isImage {
		allowedTypes = v.config.AllowedImageTypes
	} else {
		allowedTypes = v.config.AllowedFileTypes
	}
	
	for _, allowedType := range allowedTypes {
		if ext == allowedType {
			return nil
		}
	}
	
	return fmt.Errorf("不允许的文件类型: %s", ext)
}

// SanitizeHTML 清理HTML内容，防止XSS攻击
func SanitizeHTML(input string) string {
	// 简单的HTML标签清理
	re := regexp.MustCompile(`<[^>]*>`)
	cleaned := re.ReplaceAllString(input, "")
	
	// 转义特殊字符
	cleaned = template.HTMLEscapeString(cleaned)
	
	return cleaned
}

// SanitizeMarkdown 清理Markdown内容
func SanitizeMarkdown(input string) string {
	// 移除潜在的危险Markdown语法
	dangerous := []string{
		"javascript:",
		"data:",
		"vbscript:",
		"<script",
		"</script>",
		"<iframe",
		"</iframe>",
		"<object",
		"</object>",
		"<embed",
		"</embed>",
	}
	
	cleaned := input
	for _, danger := range dangerous {
		cleaned = strings.ReplaceAll(strings.ToLower(cleaned), danger, "")
	}
	
	return cleaned
}

// CSRFToken CSRF令牌管理
type CSRFToken struct {
	Value     string    `json:"value"`
	ExpiresAt time.Time `json:"expires_at"`
	UserID    string    `json:"user_id,omitempty"`
}

// CSRFManager CSRF令牌管理器
type CSRFManager struct {
	tokens map[string]*CSRFToken
	config SecurityConfig
}

var csrfManager *CSRFManager

// GetCSRFManager 获取CSRF管理器实例
func GetCSRFManager() *CSRFManager {
	if csrfManager == nil {
		csrfManager = &CSRFManager{
			tokens: make(map[string]*CSRFToken),
			config: GetDefaultSecurityConfig(),
		}
	}
	return csrfManager
}

// GenerateCSRFToken 生成CSRF令牌
func (c *CSRFManager) GenerateCSRFToken(userID string) string {
	tokenBytes := make([]byte, 32)
	rand.Read(tokenBytes)
	token := base64.URLEncoding.EncodeToString(tokenBytes)
	
	c.tokens[token] = &CSRFToken{
		Value:     token,
		ExpiresAt: time.Now().Add(c.config.CSRFTokenExpiry),
		UserID:    userID,
	}
	
	// 清理过期令牌
	go c.cleanupExpiredTokens()
	
	return token
}

// ValidateCSRFToken 验证CSRF令牌
func (c *CSRFManager) ValidateCSRFToken(token, userID string) bool {
	csrfToken, exists := c.tokens[token]
	if !exists {
		return false
	}
	
	// 检查是否过期
	if time.Now().After(csrfToken.ExpiresAt) {
		delete(c.tokens, token)
		return false
	}
	
	// 检查用户ID（如果需要）
	if userID != "" && csrfToken.UserID != "" {
		return subtle.ConstantTimeCompare([]byte(csrfToken.UserID), []byte(userID)) == 1
	}
	
	return true
}

// cleanupExpiredTokens 清理过期令牌
func (c *CSRFManager) cleanupExpiredTokens() {
	now := time.Now()
	for token, csrfToken := range c.tokens {
		if now.After(csrfToken.ExpiresAt) {
			delete(c.tokens, token)
		}
	}
}

// RateLimiter 速率限制器
type RateLimiter struct {
	requests map[string][]time.Time
	config   SecurityConfig
}

var rateLimiter *RateLimiter

// GetRateLimiter 获取速率限制器实例
func GetRateLimiter() *RateLimiter {
	if rateLimiter == nil {
		rateLimiter = &RateLimiter{
			requests: make(map[string][]time.Time),
			config:   GetDefaultSecurityConfig(),
		}
	}
	return rateLimiter
}

// IsRateLimited 检查是否超出速率限制
func (r *RateLimiter) IsRateLimited(clientID string) bool {
	now := time.Now()
	windowStart := now.Add(-r.config.RateLimitWindow)
	
	// 清理过期请求
	requests := r.requests[clientID]
	validRequests := make([]time.Time, 0)
	for _, reqTime := range requests {
		if reqTime.After(windowStart) {
			validRequests = append(validRequests, reqTime)
		}
	}
	
	// 检查是否超出限制
	if len(validRequests) >= r.config.RateLimitRequests {
		return true
	}
	
	// 记录新请求
	validRequests = append(validRequests, now)
	r.requests[clientID] = validRequests
	
	return false
}

// 辅助函数

// isLocalAddress 检查是否为本地地址
func isLocalAddress(host string) bool {
	localAddresses := []string{
		"localhost",
		"127.0.0.1",
		"0.0.0.0",
		"::1",
		"[::1]",
	}
	
	for _, local := range localAddresses {
		if host == local || strings.HasPrefix(host, local+":") {
			return true
		}
	}
	
	// 检查私有IP范围
	privateRanges := []string{
		"10.",
		"172.16.", "172.17.", "172.18.", "172.19.", "172.20.", "172.21.", "172.22.", "172.23.",
		"172.24.", "172.25.", "172.26.", "172.27.", "172.28.", "172.29.", "172.30.", "172.31.",
		"192.168.",
	}
	
	for _, private := range privateRanges {
		if strings.HasPrefix(host, private) {
			return true
		}
	}
	
	return false
}

// getFileExtension 获取文件扩展名
func getFileExtension(filename string) string {
	parts := strings.Split(filename, ".")
	if len(parts) < 2 {
		return ""
	}
	return "." + parts[len(parts)-1]
}

// HashPassword 使用bcrypt哈希密码
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 验证密码
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateSecureToken 生成安全令牌
func GenerateSecureToken(length int) string {
	bytes := make([]byte, length)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)
}

// SecureHeaders HTTP安全头
func GetSecurityHeaders() map[string]string {
	return map[string]string{
		"X-Frame-Options":         "DENY",
		"X-Content-Type-Options":  "nosniff",
		"X-XSS-Protection":        "1; mode=block",
		"Referrer-Policy":         "strict-origin-when-cross-origin",
		"Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; img-src 'self' data: https:; font-src 'self' https://cdn.jsdelivr.net;",
	}
}