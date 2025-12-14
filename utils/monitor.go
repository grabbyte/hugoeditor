package utils

import (
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Claude Prompt: 创建系统监控功能，监控性能指标、资源使用情况和系统健康状态

// SystemMonitor 系统监控器
type SystemMonitor struct {
	startTime    time.Time
	mutex        sync.RWMutex
	metrics      *SystemMetrics
	alertRules   []AlertRule
	alertHistory []Alert
}

// SystemMetrics 系统指标
type SystemMetrics struct {
	Timestamp time.Time `json:"timestamp"`
	Uptime    string    `json:"uptime"`

	// 内存指标
	MemoryUsed      uint64  `json:"memory_used"`      // 已使用内存(字节)
	MemoryTotal     uint64  `json:"memory_total"`     // 总内存(字节)
	MemoryPercent   float64 `json:"memory_percent"`   // 内存使用率
	MemoryAvailable uint64  `json:"memory_available"` // 可用内存(字节)

	// Go运行时指标
	GoMemoryUsed      uint64 `json:"go_memory_used"`      // Go程序使用内存
	GoMemoryAllocated uint64 `json:"go_memory_allocated"` // Go程序分配内存
	GoGCCount         uint32 `json:"go_gc_count"`         // GC次数
	GoGoroutines      int    `json:"go_goroutines"`       // Goroutine数量

	// CPU指标
	CPUPercent  float64 `json:"cpu_percent"`  // CPU使用率
	LoadAverage float64 `json:"load_average"` // 负载平均值

	// 磁盘指标
	DiskUsed    uint64  `json:"disk_used"`    // 已使用磁盘空间
	DiskTotal   uint64  `json:"disk_total"`   // 总磁盘空间
	DiskPercent float64 `json:"disk_percent"` // 磁盘使用率

	// 应用指标
	RequestCount      int64   `json:"request_count"`      // 总请求数
	ErrorCount        int64   `json:"error_count"`        // 错误数
	ResponseTime      float64 `json:"response_time"`      // 平均响应时间(ms)
	ActiveConnections int     `json:"active_connections"` // 活跃连接数

	// 缓存指标
	CacheHitRate float64 `json:"cache_hit_rate"` // 缓存命中率
	CacheSize    int     `json:"cache_size"`     // 缓存大小

	// 数据库指标（如果有）
	DBConnections int     `json:"db_connections"` // 数据库连接数
	DBQueryTime   float64 `json:"db_query_time"`  // 平均查询时间
}

// AlertRule 告警规则
type AlertRule struct {
	Name          string        `json:"name"`
	Metric        string        `json:"metric"`    // 指标名称
	Operator      string        `json:"operator"`  // 操作符: >, <, >=, <=, ==
	Threshold     float64       `json:"threshold"` // 阈值
	Duration      time.Duration `json:"duration"`  // 持续时间
	Severity      string        `json:"severity"`  // 严重性: low, medium, high, critical
	Enabled       bool          `json:"enabled"`
	LastTriggered *time.Time    `json:"last_triggered,omitempty"`
}

// Alert 告警信息
type Alert struct {
	ID         string     `json:"id"`
	RuleName   string     `json:"rule_name"`
	Metric     string     `json:"metric"`
	Value      float64    `json:"value"`
	Threshold  float64    `json:"threshold"`
	Severity   string     `json:"severity"`
	Message    string     `json:"message"`
	Timestamp  time.Time  `json:"timestamp"`
	Resolved   bool       `json:"resolved"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}

// NewSystemMonitor 创建系统监控器
func NewSystemMonitor() *SystemMonitor {
	monitor := &SystemMonitor{
		startTime:    time.Now(),
		metrics:      &SystemMetrics{},
		alertRules:   getDefaultAlertRules(),
		alertHistory: make([]Alert, 0),
	}

	// 启动监控goroutine
	go monitor.startMonitoring()

	return monitor
}

// startMonitoring 启动监控循环
func (m *SystemMonitor) startMonitoring() {
	ticker := time.NewTicker(time.Minute) // 每分钟收集一次指标
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.collectMetrics()
			m.checkAlerts()
		}
	}
}

// collectMetrics 收集系统指标
func (m *SystemMonitor) collectMetrics() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	now := time.Now()

	// 基本信息
	m.metrics.Timestamp = now
	m.metrics.Uptime = formatDuration(now.Sub(m.startTime))

	// Go运行时指标
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	m.metrics.GoMemoryUsed = memStats.Sys
	m.metrics.GoMemoryAllocated = memStats.Alloc
	m.metrics.GoGCCount = memStats.NumGC
	m.metrics.GoGoroutines = runtime.NumGoroutine()

	// 系统内存指标（简化实现）
	m.collectSystemMemory()

	// 磁盘指标
	m.collectDiskUsage()

	// 缓存指标
	if cache := GetCache(); cache != nil {
		stats := cache.GetStats()
		m.metrics.CacheHitRate = stats.HitRate
		m.metrics.CacheSize = stats.TotalItems
	}
}

// collectSystemMemory 收集系统内存信息
func (m *SystemMonitor) collectSystemMemory() {
	// 这里使用简化的方法，实际生产环境应该使用更精确的系统调用
	if runtime.GOOS == "linux" {
		// 在Linux上可以读取/proc/meminfo
		// 这里简化处理
		m.metrics.MemoryTotal = 8 * 1024 * 1024 * 1024 // 假设8GB
		m.metrics.MemoryUsed = m.metrics.GoMemoryUsed
		if m.metrics.MemoryTotal > 0 {
			m.metrics.MemoryPercent = float64(m.metrics.MemoryUsed) / float64(m.metrics.MemoryTotal) * 100
			m.metrics.MemoryAvailable = m.metrics.MemoryTotal - m.metrics.MemoryUsed
		}
	}
}

// collectDiskUsage 收集磁盘使用信息

func (m *SystemMonitor) collectDiskUsage() {
	total, used, err := getDiskUsage(".")
	if err == nil && total > 0 {
		m.metrics.DiskTotal = total
		m.metrics.DiskUsed = used
		m.metrics.DiskPercent = float64(used) / float64(total) * 100
	}
}

// getDiskUsage 获取磁盘使用情况 (Windows 专用)
func getDiskUsage(path string) (total, used uint64, err error) {
	// 非Windows系统返回模拟数据
	return 100 * 1024 * 1024 * 1024, 50 * 1024 * 1024 * 1024, nil // 模拟100GB总容量，50GB已使用
}

// GetMetrics 获取当前指标
func (m *SystemMonitor) GetMetrics() *SystemMetrics {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	// 返回指标的副本
	metrics := *m.metrics
	return &metrics
}

// GetMetricsJSON 获取JSON格式的指标
func (m *SystemMonitor) GetMetricsJSON() ([]byte, error) {
	metrics := m.GetMetrics()
	return json.MarshalIndent(metrics, "", "  ")
}

// checkAlerts 检查告警规则
func (m *SystemMonitor) checkAlerts() {
	metrics := m.GetMetrics()

	for i := range m.alertRules {
		rule := &m.alertRules[i]
		if !rule.Enabled {
			continue
		}

		value := m.getMetricValue(metrics, rule.Metric)
		if m.evaluateRule(rule, value) {
			alert := Alert{
				ID:        generateAlertID(),
				RuleName:  rule.Name,
				Metric:    rule.Metric,
				Value:     value,
				Threshold: rule.Threshold,
				Severity:  rule.Severity,
				Message:   fmt.Sprintf("%s: %s %s %.2f (threshold: %.2f)", rule.Name, rule.Metric, rule.Operator, value, rule.Threshold),
				Timestamp: time.Now(),
				Resolved:  false,
			}

			m.triggerAlert(alert)
			rule.LastTriggered = &alert.Timestamp
		}
	}
}

// getMetricValue 获取指标值
func (m *SystemMonitor) getMetricValue(metrics *SystemMetrics, metricName string) float64 {
	switch metricName {
	case "memory_percent":
		return metrics.MemoryPercent
	case "disk_percent":
		return metrics.DiskPercent
	case "cpu_percent":
		return metrics.CPUPercent
	case "go_goroutines":
		return float64(metrics.GoGoroutines)
	case "cache_hit_rate":
		return metrics.CacheHitRate
	case "response_time":
		return metrics.ResponseTime
	case "error_count":
		return float64(metrics.ErrorCount)
	default:
		return 0.0
	}
}

// evaluateRule 评估告警规则
func (m *SystemMonitor) evaluateRule(rule *AlertRule, value float64) bool {
	switch rule.Operator {
	case ">":
		return value > rule.Threshold
	case "<":
		return value < rule.Threshold
	case ">=":
		return value >= rule.Threshold
	case "<=":
		return value <= rule.Threshold
	case "==":
		return value == rule.Threshold
	default:
		return false
	}
}

// triggerAlert 触发告警
func (m *SystemMonitor) triggerAlert(alert Alert) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 添加到告警历史
	m.alertHistory = append(m.alertHistory, alert)

	// 保持告警历史长度在合理范围内
	if len(m.alertHistory) > 1000 {
		m.alertHistory = m.alertHistory[len(m.alertHistory)-1000:]
	}

	// 输出告警信息（实际生产环境应该发送到告警系统）
	fmt.Printf("ALERT [%s]: %s\n", alert.Severity, alert.Message)
}

// GetAlerts 获取告警历史
func (m *SystemMonitor) GetAlerts(limit int) []Alert {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if limit <= 0 || limit > len(m.alertHistory) {
		limit = len(m.alertHistory)
	}

	// 返回最新的告警
	start := len(m.alertHistory) - limit
	alerts := make([]Alert, limit)
	copy(alerts, m.alertHistory[start:])

	return alerts
}

// GetActiveAlerts 获取活跃的告警
func (m *SystemMonitor) GetActiveAlerts() []Alert {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	activeAlerts := make([]Alert, 0)
	for _, alert := range m.alertHistory {
		if !alert.Resolved {
			activeAlerts = append(activeAlerts, alert)
		}
	}

	return activeAlerts
}

// AddAlertRule 添加告警规则
func (m *SystemMonitor) AddAlertRule(rule AlertRule) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.alertRules = append(m.alertRules, rule)
}

// UpdateApplicationMetrics 更新应用指标
func (m *SystemMonitor) UpdateApplicationMetrics(requestCount, errorCount int64, responseTime float64, activeConnections int) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.metrics.RequestCount = requestCount
	m.metrics.ErrorCount = errorCount
	m.metrics.ResponseTime = responseTime
	m.metrics.ActiveConnections = activeConnections
}

// getDefaultAlertRules 获取默认告警规则
func getDefaultAlertRules() []AlertRule {
	return []AlertRule{
		{
			Name:      "高内存使用率",
			Metric:    "memory_percent",
			Operator:  ">",
			Threshold: 90.0,
			Duration:  time.Minute * 5,
			Severity:  "high",
			Enabled:   true,
		},
		{
			Name:      "高磁盘使用率",
			Metric:    "disk_percent",
			Operator:  ">",
			Threshold: 85.0,
			Duration:  time.Minute * 10,
			Severity:  "medium",
			Enabled:   true,
		},
		{
			Name:      "Goroutine泄露",
			Metric:    "go_goroutines",
			Operator:  ">",
			Threshold: 1000.0,
			Duration:  time.Minute * 5,
			Severity:  "high",
			Enabled:   true,
		},
		{
			Name:      "缓存命中率过低",
			Metric:    "cache_hit_rate",
			Operator:  "<",
			Threshold: 0.5,
			Duration:  time.Minute * 10,
			Severity:  "medium",
			Enabled:   true,
		},
		{
			Name:      "响应时间过长",
			Metric:    "response_time",
			Operator:  ">",
			Threshold: 5000.0, // 5秒
			Duration:  time.Minute * 3,
			Severity:  "high",
			Enabled:   true,
		},
	}
}

// 辅助函数

// formatDuration 格式化持续时间
func formatDuration(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	if days > 0 {
		return fmt.Sprintf("%d天%d小时%d分钟", days, hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%d小时%d分钟", hours, minutes)
	}
	return fmt.Sprintf("%d分钟", minutes)
}

// generateAlertID 生成告警ID
func generateAlertID() string {
	return fmt.Sprintf("alert_%d", time.Now().UnixNano())
}

// 全局监控实例
var globalMonitor *SystemMonitor
var monitorOnce sync.Once

// GetSystemMonitor 获取全局系统监控实例
func GetSystemMonitor() *SystemMonitor {
	monitorOnce.Do(func() {
		globalMonitor = NewSystemMonitor()
	})
	return globalMonitor
}
