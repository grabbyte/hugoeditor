package utils

import (
	"strings"
)

// CleanQuotedString 清理带引号和转义字符的字符串
func CleanQuotedString(s string) string {
    // 移除首尾的引号
    for strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") {
        s = s[1 : len(s)-1]
    }
    for strings.HasPrefix(s, "'") && strings.HasSuffix(s, "'") {
        s = s[1 : len(s)-1]
    }
    
    // 处理转义字符
    s = strings.ReplaceAll(s, "\\\"", "\"")
    s = strings.ReplaceAll(s, "\\'", "'")
    s = strings.ReplaceAll(s, "\\\\", "\\")
    
    return s
}