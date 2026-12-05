package i18n

import (
	"fmt"
	"os"
	"strings"
)

type Lang string

const (
	LangEN Lang = "en"
	LangRU Lang = "ru"
	LangZH Lang = "zh"
)

type LangInfo struct {
	ID   Lang
	Name string // native name
}

var AvailableLanguages = []LangInfo{
	{LangEN, "English"},
	{LangRU, "Русский"},
	{LangZH, "中文"},
}

type Key int

const (
	// Tabs
	TabEditor Key = iota
	TabPreview

	// Toolbar
	CodeLanguageLabel
	ThemeLabel
	CopyButton
	CopyNoClipboardButton
	SaveButton

	// Sidebar — Presets
	PresetsHeader
	LoadPresetButton
	SaveAsPresetButton
	DeletePresetButton

	// Sidebar — Appearance
	AppearanceHeader
	PaddingLabel
	FontSizeLabel
	CornerRadiusLabel
	LineNumbersCheck
	WindowDotsCheck
	ShadowCheck
	GradientCheck
	TransparentCheck

	// Sidebar — Settings
	SettingsHeader
	UILanguageLabel

	// Status & dialogs
	Ready
	EnterCodeForPreview
	SelectPresetMessage
	PresetNameEmptyMessage
	DeletePresetDialogTitle
	PresetNameLabel
	PresetNamePlaceholder
	SavePresetDialogTitle
	SaveAction
	CancelAction
	DeleteAction
	ClipboardUnavailable
	ImageCopied

	// Форматируемые строки
	RenderErrorFormat
	StatusFormat
	PresetSavedFormat
	PresetLoadedFormat
	PresetDeletedFormat
	SavedFormat
	DeletePresetConfirmFormat

	KeyCount // должно быть последним — для теста
)

var current Lang = LangEN

func SetLanguage(l Lang) {
	if _, ok := translations[l]; ok {
		current = l
	} else {
		current = LangEN
	}
}

func Current() Lang { return current }

func T(k Key) string {
	if m, ok := translations[current]; ok {
		if s, ok := m[k]; ok && s != "" {
			return s
		}
	}
	if s, ok := translations[LangEN][k]; ok {
		return s
	}
	return fmt.Sprintf("<i18n:%d>", k)
}

func Tf(k Key, args ...interface{}) string {
	return fmt.Sprintf(T(k), args...)
}

// DetectSystem пытается определить язык системы по переменным окружения.
// Возвращает LangEN, если ничего не найдено.
func DetectSystem() Lang {
	for _, envVar := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		val := strings.ToLower(os.Getenv(envVar))
		if val == "" {
			continue
		}
		// LANGUAGE может содержать "ru:en:zh" — проверяем каждую часть
		for _, part := range strings.Split(val, ":") {
			if strings.HasPrefix(part, "ru") {
				return LangRU
			}
			if strings.HasPrefix(part, "zh") {
				return LangZH
			}
		}
	}
	return LangEN
}