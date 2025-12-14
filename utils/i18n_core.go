// Claude Prompt: 重构 utils/i18n.go 文件，拆分为多个模块以符合 800 行限制 - 核心管理模块
package utils

import (
	"fmt"
	"hugo-editor-go/config"
	"strings"
	"sync"
)

// Language represents a language configuration
type Language struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// I18nManager manages translations
type I18nManager struct {
	currentLang  string
	translations map[string]map[string]string
	mutex        sync.RWMutex
}

var i18nManager = &I18nManager{
	currentLang:  "en-US", // 默认语言，会在LoadTranslations中更新
	translations: make(map[string]map[string]string),
}

// GetI18nManager returns the singleton instance
func GetI18nManager() *I18nManager {
	return i18nManager
}

// SupportedLanguages returns the list of supported languages
func (i *I18nManager) SupportedLanguages() []Language {
	return []Language{
		{Code: "zh-CN", Name: "简体中文"},
		{Code: "zh-TW", Name: "繁體中文"},
		{Code: "ja-JP", Name: "日本語"},
		{Code: "en-US", Name: "English"},
		{Code: "ru-RU", Name: "Русский"},
		{Code: "ko-KR", Name: "한국어"},
	}
}

// SetLanguage sets the current language
func (i *I18nManager) SetLanguage(langCode string) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	// Validate language code
	supported := false
	for _, lang := range i.SupportedLanguages() {
		if lang.Code == langCode {
			supported = true
			break
		}
	}

	if !supported {
		return fmt.Errorf("unsupported language: %s", langCode)
	}

	i.currentLang = langCode

	// 保存到配置文件
	config.SetLanguage(langCode)

	return i.loadTranslations(langCode)
}

// SetLanguageInternal sets the current language internally without marking as user-set
func (i *I18nManager) SetLanguageInternal(langCode string) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	// Validate language code
	supported := false
	for _, lang := range i.SupportedLanguages() {
		if lang.Code == langCode {
			supported = true
			break
		}
	}

	if !supported {
		return fmt.Errorf("unsupported language: %s", langCode)
	}

	i.currentLang = langCode
	// 注意：不保存到配置文件，不标记为用户设置

	return i.loadTranslations(langCode)
}

// GetCurrentLanguage returns the current language code
func (i *I18nManager) GetCurrentLanguage() string {
	i.mutex.RLock()
	defer i.mutex.RUnlock()
	return i.currentLang
}

// T translates a key to the current language
func (i *I18nManager) T(key string) string {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	if translations, exists := i.translations[i.currentLang]; exists {
		if translation, exists := translations[key]; exists {
			return translation
		}
	}

	// Fallback to English if current language translation doesn't exist
	if i.currentLang != "en-US" {
		if translations, exists := i.translations["en-US"]; exists {
			if translation, exists := translations[key]; exists {
				return translation
			}
		}
	}

	// Fallback to Chinese if English doesn't exist
	if i.currentLang != "zh-CN" {
		if translations, exists := i.translations["zh-CN"]; exists {
			if translation, exists := translations[key]; exists {
				return translation
			}
		}
	}

	// Return the key itself if no translation found
	return key
}

// TWithVars translates a key with variable substitution
func (i *I18nManager) TWithVars(key string, vars map[string]interface{}) string {
	template := i.T(key)
	result := template

	for k, v := range vars {
		placeholder := fmt.Sprintf("{{%s}}", k)
		replacement := fmt.Sprintf("%v", v)
		result = strings.ReplaceAll(result, placeholder, replacement)
	}

	return result
}
