package utils

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Claude Prompt: 创建内存缓存系统，提高系统性能，减少重复计算和文件读取

// CacheItem 缓存项结构
type CacheItem struct {
	Value      interface{} `json:"value"`
	Expiry     time.Time   `json:"expiry"`
	CreatedAt  time.Time   `json:"created_at"`
	AccessCount int        `json:"access_count"`
}

// MemoryCache 内存缓存管理器
type MemoryCache struct {
	items map[string]*CacheItem
	mutex sync.RWMutex
	stats CacheStats
}

// CacheStats 缓存统计信息
type CacheStats struct {
	TotalRequests int64  `json:"total_requests"`
	HitCount      int64  `json:"hit_count"`
	MissCount     int64  `json:"miss_count"`
	TotalItems    int    `json:"total_items"`
	HitRate       float64 `json:"hit_rate"`
}

var (
	globalCache *MemoryCache
	once        sync.Once
)

// GetCache 获取全局缓存实例
func GetCache() *MemoryCache {
	once.Do(func() {
		globalCache = &MemoryCache{
			items: make(map[string]*CacheItem),
		}
		// 启动定期清理过期项
		go globalCache.startCleanupRoutine()
	})
	return globalCache
}

// Set 设置缓存项
func (c *MemoryCache) Set(key string, value interface{}, ttl time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	expiry := time.Now().Add(ttl)
	if ttl == 0 {
		// TTL为0表示永不过期
		expiry = time.Now().Add(time.Hour * 24 * 365) // 1年后过期
	}

	c.items[key] = &CacheItem{
		Value:      value,
		Expiry:     expiry,
		CreatedAt:  time.Now(),
		AccessCount: 0,
	}
	c.stats.TotalItems = len(c.items)
}

// Get 获取缓存项
func (c *MemoryCache) Get(key string) (interface{}, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	c.stats.TotalRequests++

	item, exists := c.items[key]
	if !exists || time.Now().After(item.Expiry) {
		c.stats.MissCount++
		c.updateHitRate()
		return nil, false
	}

	item.AccessCount++
	c.stats.HitCount++
	c.updateHitRate()
	return item.Value, true
}

// GetWithCallback 获取缓存项，如果不存在则执行回调函数并缓存结果
func (c *MemoryCache) GetWithCallback(key string, callback func() (interface{}, error), ttl time.Duration) (interface{}, error) {
	// 先尝试从缓存获取
	if value, exists := c.Get(key); exists {
		return value, nil
	}

	// 缓存未命中，执行回调函数
	value, err := callback()
	if err != nil {
		return nil, err
	}

	// 将结果存入缓存
	c.Set(key, value, ttl)
	return value, nil
}

// Delete 删除缓存项
func (c *MemoryCache) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.items, key)
	c.stats.TotalItems = len(c.items)
}

// Clear 清空所有缓存
func (c *MemoryCache) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.items = make(map[string]*CacheItem)
	c.stats.TotalItems = 0
}

// GetStats 获取缓存统计信息
func (c *MemoryCache) GetStats() CacheStats {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	stats := c.stats
	stats.TotalItems = len(c.items)
	return stats
}

// updateHitRate 更新命中率（内部方法，调用时需要已获得锁）
func (c *MemoryCache) updateHitRate() {
	if c.stats.TotalRequests > 0 {
		c.stats.HitRate = float64(c.stats.HitCount) / float64(c.stats.TotalRequests)
	}
}

// startCleanupRoutine 启动定期清理过期项的例程
func (c *MemoryCache) startCleanupRoutine() {
	ticker := time.NewTicker(time.Minute * 5) // 每5分钟清理一次
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.cleanupExpiredItems()
		}
	}
}

// cleanupExpiredItems 清理过期项
func (c *MemoryCache) cleanupExpiredItems() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	now := time.Now()
	for key, item := range c.items {
		if now.After(item.Expiry) {
			delete(c.items, key)
		}
	}
	c.stats.TotalItems = len(c.items)
}

// GenerateCacheKey 生成缓存键
func GenerateCacheKey(prefix string, params ...interface{}) string {
	data, _ := json.Marshal(params)
	hash := md5.Sum(data)
	return fmt.Sprintf("%s:%x", prefix, hash)
}

// CacheMiddleware 用于缓存HTTP响应的中间件结构
type CacheMiddleware struct {
	cache *MemoryCache
	ttl   time.Duration
}

// NewCacheMiddleware 创建新的缓存中间件
func NewCacheMiddleware(ttl time.Duration) *CacheMiddleware {
	return &CacheMiddleware{
		cache: GetCache(),
		ttl:   ttl,
	}
}

// 一些常用的缓存函数

// CacheArticleList 缓存文章列表
func CacheArticleList(key string, callback func() (interface{}, error)) (interface{}, error) {
	return GetCache().GetWithCallback(key, callback, time.Minute*5)
}

// CacheFileInfo 缓存文件信息
func CacheFileInfo(filePath string, callback func() (interface{}, error)) (interface{}, error) {
	key := GenerateCacheKey("fileinfo", filePath)
	return GetCache().GetWithCallback(key, callback, time.Minute*2)
}

// CacheTranslation 缓存翻译数据
func CacheTranslation(lang string, callback func() (interface{}, error)) (interface{}, error) {
	key := GenerateCacheKey("translation", lang)
	return GetCache().GetWithCallback(key, callback, time.Hour) // 翻译缓存1小时
}

// CacheCollectionData 缓存收藏数据
func CacheCollectionData(moduleType string, callback func() (interface{}, error)) (interface{}, error) {
	key := GenerateCacheKey("collection", moduleType)
	return GetCache().GetWithCallback(key, callback, time.Minute*3)
}

// InvalidateCache 使相关缓存失效
func InvalidateCache(pattern string) {
	cache := GetCache()
	cache.mutex.Lock()
	defer cache.mutex.Unlock()

	keysToDelete := make([]string, 0)
	for key := range cache.items {
		if containsPattern(key, pattern) {
			keysToDelete = append(keysToDelete, key)
		}
	}

	for _, key := range keysToDelete {
		delete(cache.items, key)
	}
	cache.stats.TotalItems = len(cache.items)
}

// containsPattern 检查键是否包含指定模式
func containsPattern(key, pattern string) bool {
	// 简单的模式匹配，可以根据需要扩展
	return len(key) >= len(pattern) && key[:len(pattern)] == pattern
}