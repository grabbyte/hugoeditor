// Claude Prompt: 重构 utils/i18n.go 文件，拆分为多个模块以符合 800 行限制 - 翻译加载模块
package utils

import (
	"encoding/json"
	"fmt"
	"hugo-editor-go/config"
	"os"
	"path/filepath"
)

// LoadTranslations loads translations from JSON files
func (i *I18nManager) LoadTranslations() error {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	// 从配置中读取用户选择的语言
	configLang := config.GetLanguage()
	if configLang != "" {
		i.currentLang = configLang
	}

	// Create translations directory if it doesn't exist
	translationsDir := "translations"
	if _, err := os.Stat(translationsDir); os.IsNotExist(err) {
		if err := os.MkdirAll(translationsDir, 0755); err != nil {
			return fmt.Errorf("failed to create translations directory: %v", err)
		}
	}

	// Load translations for all supported languages
	for _, lang := range i.SupportedLanguages() {
		if err := i.loadTranslations(lang.Code); err != nil {
			fmt.Printf("Warning: Failed to load translations for %s: %v\n", lang.Code, err)
		}
	}

	return nil
}

// loadTranslations loads translations for a specific language
func (i *I18nManager) loadTranslations(langCode string) error {
	translationFile := filepath.Join("translations", langCode+".json")

	// Create default translation file if it doesn't exist
	if _, err := os.Stat(translationFile); os.IsNotExist(err) {
		if err := i.createDefaultTranslation(langCode); err != nil {
			return fmt.Errorf("failed to create default translation for %s: %v", langCode, err)
		}
	}

	// Read translation file
	data, err := os.ReadFile(translationFile)
	if err != nil {
		return fmt.Errorf("failed to read translation file %s: %v", translationFile, err)
	}

	// Parse JSON
	var translations map[string]string
	if err := json.Unmarshal(data, &translations); err != nil {
		return fmt.Errorf("failed to parse translation file %s: %v", translationFile, err)
	}

	// Store translations
	if i.translations == nil {
		i.translations = make(map[string]map[string]string)
	}
	i.translations[langCode] = translations

	return nil
}

// createDefaultTranslation creates a default translation file
func (i *I18nManager) createDefaultTranslation(langCode string) error {
	translations := i.getDefaultTranslations(langCode)

	data, err := json.MarshalIndent(translations, "", "    ")
	if err != nil {
		return err
	}

	translationFile := filepath.Join("translations", langCode+".json")
	return os.WriteFile(translationFile, data, 0644)
}
