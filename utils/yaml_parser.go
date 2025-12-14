package utils

import (
	"strings"
)

// Claude Prompt: 创建YAML解析工具类，用于解析分类和标签
// ParseInlineArray 解析内联数组格式 [item1, item2] 或 ["item1", "item2"]
func ParseInlineArray(arrayStr string) []string {
	var result []string
	if arrayStr == "" || arrayStr == "[]" {
		return result
	}
	
	// 处理数组格式
	arrayStr = strings.Trim(arrayStr, "[]")
	for _, item := range strings.Split(arrayStr, ",") {
		item = strings.TrimSpace(item)
		item = CleanQuotedString(item)
		if item != "" {
			result = append(result, item)
		}
	}
	
	return result
}

// ParseYAMLArray 解析YAML数组格式（多行，带短横线）
func ParseYAMLArray(lines []string, startIndex int, inArray *bool) []string {
	var result []string
	
	for i := startIndex; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		
		if strings.HasPrefix(line, "- ") {
			// 是数组项
			item := strings.TrimSpace(strings.TrimPrefix(line, "- "))
			item = CleanQuotedString(item)
			if item != "" {
				result = append(result, item)
			}
		} else if line != "" && !strings.HasPrefix(line, "#") {
			// 遇到其他非空行（非注释），结束数组解析
			*inArray = false
			break
		}
	}
	
	return result
}

// ParseYAMLStringArray 解析YAML字符串中的数组（支持内联和多行格式）
func ParseYAMLStringArray(content string, fieldName string) []string {
	lines := strings.Split(content, "\n")
	inFrontMatter := false
	
	for i, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		
		// 检查 front matter
		if trimmedLine == "---" || trimmedLine == "+++" {
			if !inFrontMatter {
				inFrontMatter = true
				continue
			} else {
				break
			}
		}
		
		if inFrontMatter && strings.HasPrefix(trimmedLine, fieldName+":") {
			valueStr := strings.TrimSpace(strings.TrimPrefix(trimmedLine, fieldName+":"))
			if valueStr != "" && valueStr != "[]" {
				// 处理内联数组格式
				return ParseInlineArray(valueStr)
			} else {
				// 处理多行YAML数组格式
				inArray := true
				return ParseYAMLArray(lines, i+1, &inArray)
			}
		}
	}
	
	return []string{}
}

// ExtractYAMLField 从YAML front matter中提取单个字段值
func ExtractYAMLField(content string, fieldName string) string {
	lines := strings.Split(content, "\n")
	inFrontMatter := false
	
	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		
		// 检查 front matter
		if trimmedLine == "---" || trimmedLine == "+++" {
			if !inFrontMatter {
				inFrontMatter = true
				continue
			} else {
				break
			}
		}
		
		if inFrontMatter && strings.HasPrefix(trimmedLine, fieldName+":") {
			value := strings.TrimSpace(strings.TrimPrefix(trimmedLine, fieldName+":"))
			return CleanQuotedString(value)
		}
	}
	
	return ""
}

// Claude Prompt: 解析标签字符串，支持逗号分隔、空格分隔和数组格式
// ParseTagString 解析标签字符串，支持多种格式
func ParseTagString(tagStr string) []string {
	if tagStr == "" {
		return []string{}
	}
	
	tagStr = strings.TrimSpace(tagStr)
	
	// 如果是数组格式 [tag1, tag2]
	if strings.HasPrefix(tagStr, "[") && strings.HasSuffix(tagStr, "]") {
		return ParseInlineArray(tagStr)
	}
	
	// 尝试按逗号分割
	var tags []string
	if strings.Contains(tagStr, ",") {
		parts := strings.Split(tagStr, ",")
		for _, part := range parts {
			tag := strings.TrimSpace(part)
			tag = CleanQuotedString(tag)
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	} else {
		// 按空格分割
		parts := strings.Fields(tagStr)
		for _, part := range parts {
			tag := CleanQuotedString(part)
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}
	
	return tags
}