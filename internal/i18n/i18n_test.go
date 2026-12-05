package i18n

import "testing"

func TestAllKeysTranslated(t *testing.T) {
	for _, lang := range AvailableLanguages {
		m, ok := translations[lang.ID]
		if !ok {
			t.Errorf("no translations for %s", lang.ID)
			continue
		}
		for key := Key(0); key < KeyCount; key++ {
			if s, ok := m[key]; !ok || s == "" {
				t.Errorf("missing translation: lang=%s key=%d", lang.ID, key)
			}
		}
	}
}

func TestSetLanguageFallback(t *testing.T) {
	SetLanguage("xx")
	if Current() != LangEN {
		t.Errorf("expected fallback EN, got %s", Current())
	}
	SetLanguage(LangRU)
	if Current() != LangRU {
		t.Errorf("expected RU, got %s", Current())
	}
	SetLanguage(LangEN)
}