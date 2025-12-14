package controller

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"hugo-editor-go/config"
	"io/fs"
	"io/ioutil"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Claude Prompt: Article date/time management - parsing, repairing, validation
// 文章日期时间管理相关功能

// parseArticleDate 解析文章日期
func parseArticleDate(dateStr string) (time.Time, error) {
	// Hugo支持的日期格式
	formats := []string{
		time.RFC3339,                    // 2006-01-02T15:04:05Z07:00
		"2006-01-02T15:04:05",          // 2006-01-02T15:04:05
		"2006-01-02 15:04:05",          // 2006-01-02 15:04:05
		"2006-01-02T15:04",             // 2006-01-02T15:04
		"2006-01-02 15:04",             // 2006-01-02 15:04
		"2006-01-02",                   // 2006-01-02
		"2006/01/02",                   // 2006/01/02
		"02/01/2006",                   // 02/01/2006
		"01/02/2006",                   // 01/02/2006
		"2006-1-2",                     // 2006-1-2
		"2006/1/2",                     // 2006/1/2
		"Jan 2, 2006",                  // Jan 2, 2006
		"January 2, 2006",              // January 2, 2006
		"2 Jan 2006",                   // 2 Jan 2006
		"2 January 2006",               // 2 January 2006
		"Mon Jan 2 15:04:05 MST 2006",  // Unix格式
		"2006-01-02T15:04:05.000Z",     // ISO 8601 with milliseconds
		"2006-01-02T15:04:05.000",      // ISO 8601 with milliseconds (no timezone)
	}

	for _, format := range formats {
		if parsed, err := time.Parse(format, dateStr); err == nil {
			return parsed, nil
		}
	}
	
	return time.Time{}, fmt.Errorf("无法解析日期格式: %s", dateStr)
}

// isValidHugoDate 检查日期格式是否有效
func isValidHugoDate(dateStr string) bool {
	_, err := parseArticleDate(dateStr)
	return err == nil
}

// fixDateFormat 修复日期格式
func fixDateFormat(dateStr string) (string, error) {
	parsed, err := parseArticleDate(dateStr)
	if err != nil {
		return "", err
	}
	
	// 转换为RFC3339格式
	return parsed.Format(time.RFC3339), nil
}

// repairArticleDate 修复单个文章的日期格式
func repairArticleDate(filePath string) error {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return err
	}
	
	content := string(data)
	
	// 提取当前日期
	_, _, _, _, _, _, currentDate, _ := extractArticleMetadata(content)
	
	if currentDate == "" {
		// 如果没有日期，尝试从文件名提取
		fileName := filepath.Base(filePath)
		extractedDate := extractDateFromFilename(fileName)
		if extractedDate != "" {
			// 从文件名成功提取日期，使用默认时间10:00
			parsedTime, err := time.Parse("2006-01-02", extractedDate)
			if err == nil {
				// 设置默认时间为10:00
				defaultTime := time.Date(parsedTime.Year(), parsedTime.Month(), parsedTime.Day(), 10, 0, 0, 0, parsedTime.Location())
				newDateStr := defaultTime.Format(time.RFC3339)
				newContent := replaceDateInFrontMatter(content, newDateStr)
				return ioutil.WriteFile(filePath, []byte(newContent), 0644)
			}
		}
		
		// 如果文件名也无法提取日期，使用文件修改时间
		fileInfo, err := os.Stat(filePath)
		if err != nil {
			return err
		}
		newDateStr := fileInfo.ModTime().Format(time.RFC3339)
		newContent := replaceDateInFrontMatter(content, newDateStr)
		return ioutil.WriteFile(filePath, []byte(newContent), 0644)
	}
	
	// 检查现有日期是否有效
	if !isValidHugoDate(currentDate) {
		// 尝试修复
		fixedDate, err := fixDateFormat(currentDate)
		if err != nil {
			// 修复失败，尝试从文件名提取
			fileName := filepath.Base(filePath)
			extractedDate := extractDateFromFilename(fileName)
			if extractedDate != "" {
				parsedTime, err := time.Parse("2006-01-02", extractedDate)
				if err == nil {
					defaultTime := time.Date(parsedTime.Year(), parsedTime.Month(), parsedTime.Day(), 10, 0, 0, 0, parsedTime.Location())
					fixedDate = defaultTime.Format(time.RFC3339)
				} else {
					// 使用文件修改时间
					fileInfo, err := os.Stat(filePath)
					if err != nil {
						return err
					}
					fixedDate = fileInfo.ModTime().Format(time.RFC3339)
				}
			} else {
				// 使用文件修改时间
				fileInfo, err := os.Stat(filePath)
				if err != nil {
					return err
				}
				fixedDate = fileInfo.ModTime().Format(time.RFC3339)
			}
		}
		
		// 替换日期
		newContent := replaceDateInFrontMatter(content, fixedDate)
		return ioutil.WriteFile(filePath, []byte(newContent), 0644)
	}
	
	return nil
}

// extractDateFromFilename 从文件名提取日期
func extractDateFromFilename(filename string) string {
	// 移除文件扩展名
	nameWithoutExt := strings.TrimSuffix(filename, filepath.Ext(filename))
	
	// 使用正则表达式匹配日期格式 YYYY-MM-DD
	datePattern := regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})`)
	matches := datePattern.FindStringSubmatch(nameWithoutExt)
	
	if len(matches) >= 2 {
		// 验证日期是否有效
		dateStr := matches[1]
		_, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			return dateStr
		}
	}
	
	return ""
}

// extractPartialDateInfo 从不完整的日期字符串中提取部分信息
func extractPartialDateInfo(dateStr string, fallbackTime time.Time) (time.Time, int, time.Month, int, string) {
	year := fallbackTime.Year()
	month := fallbackTime.Month()
	day := fallbackTime.Day()
	timeZone := fallbackTime.Format("-07:00")
	
	// 尝试提取年份
	yearPattern := regexp.MustCompile(`(\d{4})`)
	if matches := yearPattern.FindStringSubmatch(dateStr); len(matches) > 1 {
		if y, err := strconv.Atoi(matches[1]); err == nil && y >= 1900 && y <= 2100 {
			year = y
		}
	}
	
	// 尝试提取月份（数字格式）
	monthPattern := regexp.MustCompile(`[-/\s](\d{1,2})[-/\s]`)
	if matches := monthPattern.FindStringSubmatch(dateStr); len(matches) > 1 {
		if m, err := strconv.Atoi(matches[1]); err == nil && m >= 1 && m <= 12 {
			month = time.Month(m)
		}
	}
	
	// 尝试提取日期
	dayPattern := regexp.MustCompile(`[-/\s](\d{1,2})(?:[-/\s]|$)`)
	if matches := dayPattern.FindStringSubmatch(dateStr); len(matches) > 1 {
		if d, err := strconv.Atoi(matches[1]); err == nil && d >= 1 && d <= 31 {
			day = d
		}
	}
	
	// 尝试提取时区信息
	timezonePattern := regexp.MustCompile(`([+-]\d{2}:?\d{2}|Z)`)
	if matches := timezonePattern.FindStringSubmatch(dateStr); len(matches) > 1 {
		timeZone = matches[1]
		if timeZone == "Z" {
			timeZone = "+00:00"
		}
		// 确保时区格式正确
		if !strings.Contains(timeZone, ":") && len(timeZone) == 5 {
			timeZone = timeZone[:3] + ":" + timeZone[3:]
		}
	}
	
	// 构建修复后的时间
	repairedTime := time.Date(year, month, day, 10, 0, 0, 0, time.UTC)
	
	return repairedTime, year, month, day, timeZone
}

// replaceDateInFrontMatter 在Front Matter中替换日期
func replaceDateInFrontMatter(content, newDate string) string {
	// 正则表达式匹配YAML front matter
	yamlPattern := regexp.MustCompile(`(?s)^(---\n)(.*?)(\n---)`)
	matches := yamlPattern.FindStringSubmatch(content)
	
	if len(matches) < 4 {
		// 如果没有找到front matter，添加一个新的
		newFrontMatter := fmt.Sprintf("---\ndate: %s\n---\n", newDate)
		return newFrontMatter + content
	}
	
	frontMatterContent := matches[2]
	lines := strings.Split(frontMatterContent, "\n")
	
	// 检查是否已经有date字段
	dateFound := false
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "date:") {
			lines[i] = "date: " + newDate
			dateFound = true
			break
		}
	}
	
	// 如果没有找到date字段，添加一个
	if !dateFound {
		lines = append(lines, "date: "+newDate)
	}
	
	// 重构front matter
	newFrontMatter := matches[1] + strings.Join(lines, "\n") + matches[3]
	
	// 获取front matter后面的内容
	restContent := content[len(matches[0]):]
	
	return newFrontMatter + restContent
}

// RepairAllArticleDates 批量修复所有文章日期
func RepairAllArticleDates(c *gin.Context) {
	contentDir := config.GetContentDir()
	
	var results []map[string]interface{}
	var successCount, errorCount int
	
	err := filepath.WalkDir(contentDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		
		if !d.IsDir() && (strings.HasSuffix(path, ".md") || strings.HasSuffix(path, ".markdown")) {
			relativePath, _ := filepath.Rel(contentDir, path)
			
			// 修复日期
			repairErr := repairArticleDate(path)
			
			result := map[string]interface{}{
				"file": relativePath,
			}
			
			if repairErr != nil {
				result["status"] = "error"
				result["error"] = repairErr.Error()
				errorCount++
			} else {
				result["status"] = "success"
				successCount++
			}
			
			results = append(results, result)
		}
		
		return nil
	})
	
	if err != nil {
		c.JSON(500, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	c.JSON(200, gin.H{
		"success":      true,
		"total":        len(results),
		"success_count": successCount,
		"error_count":  errorCount,
		"results":      results,
	})
}

// RepairSingleArticleDate 修复单个文章日期
func RepairSingleArticleDate(c *gin.Context) {
	path := c.PostForm("path")
	if path == "" {
		c.JSON(400, gin.H{
			"success": false,
			"error":   "缺少文件路径参数",
		})
		return
	}
	
	fullPath := filepath.Join(config.GetContentDir(), path)
	
	// 检查文件是否存在
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		c.JSON(404, gin.H{
			"success": false,
			"error":   "文件不存在",
		})
		return
	}
	
	// 修复日期
	err := repairArticleDate(fullPath)
	if err != nil {
		c.JSON(500, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	c.JSON(200, gin.H{
		"success": true,
		"message": "日期修复成功",
	})
}

// CheckDateFormats 检查所有文章的日期格式
func CheckDateFormats(c *gin.Context) {
	contentDir := config.GetContentDir()
	
	var results []map[string]interface{}
	var validCount, invalidCount, missingCount, errorCount int
	
	err := filepath.WalkDir(contentDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		
		if !d.IsDir() && (strings.HasSuffix(path, ".md") || strings.HasSuffix(path, ".markdown")) {
			relativePath, _ := filepath.Rel(contentDir, path)
			
			// 读取文件内容
			data, readErr := ioutil.ReadFile(path)
			if readErr != nil {
				results = append(results, map[string]interface{}{
					"file":   relativePath,
					"status": "error",
					"error":  readErr.Error(),
				})
				errorCount++
				return nil
			}
			
			content := string(data)
			
			// 提取日期
			_, _, _, _, _, _, date, _ := extractArticleMetadata(content)
			
			result := map[string]interface{}{
				"file": relativePath,
				"date": date,
			}
			
			if date == "" {
				result["status"] = "missing"
				result["message"] = "缺少日期字段"
				missingCount++
			} else if isValidHugoDate(date) {
				result["status"] = "valid"
				result["message"] = "日期格式正确"
				validCount++
			} else {
				result["status"] = "invalid"
				result["message"] = "日期格式无效"
				invalidCount++
				
				// 尝试修复预览
				if fixedDate, fixErr := fixDateFormat(date); fixErr == nil {
					result["suggested_fix"] = fixedDate
				} else {
					// 尝试从文件名提取
					fileName := filepath.Base(path)
					if extractedDate := extractDateFromFilename(fileName); extractedDate != "" {
						if parsedTime, parseErr := time.Parse("2006-01-02", extractedDate); parseErr == nil {
							defaultTime := time.Date(parsedTime.Year(), parsedTime.Month(), parsedTime.Day(), 10, 0, 0, 0, parsedTime.Location())
							result["suggested_fix"] = defaultTime.Format(time.RFC3339)
							result["source"] = "filename"
						}
					}
				}
			}
			
			results = append(results, result)
		}
		
		return nil
	})
	
	if err != nil {
		c.JSON(500, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	
	c.JSON(200, gin.H{
		"success":       true,
		"total":         len(results),
		"valid_count":   validCount,
		"invalid_count": invalidCount,
		"missing_count": missingCount,
		"results":       results,
		"summary": gin.H{
			"total_files":      len(results),
			"valid_dates":      validCount,
			"invalid_dates":    invalidCount,
			"missing_dates":    missingCount,
			"needs_repair":     invalidCount + missingCount,
		},
	})
}