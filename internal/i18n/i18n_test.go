package i18n

import (
	"os"
	"reflect"
	"testing"
)

func TestLocaleCompleteness(t *testing.T) {
	checkNonEmpty := func(lang string, val reflect.Value, path string) {
		for i := range val.NumField() {
			field := val.Field(i)
			fieldType := val.Type().Field(i)
			fieldPath := path + "." + fieldType.Name
			if field.Kind() == reflect.Struct {
				for j := range field.NumField() {
					subField := field.Field(j)
					if subField.Kind() == reflect.String && subField.String() == "" {
						t.Errorf("[%s] Field %s.%s is empty", lang, fieldPath, field.Type().Field(j).Name)
					}
				}
			} else if field.Kind() == reflect.String && field.String() == "" {
				t.Errorf("[%s] Field %s is empty", lang, fieldPath)
			}
		}
	}
	checkNonEmpty("En", reflect.ValueOf(En), "Messages")
	checkNonEmpty("Zh", reflect.ValueOf(Zh), "Messages")
}

func TestToggleAndSetLanguage(t *testing.T) {
	SetLanguage("en")
	if string(LanguageCode()) != "en" || T().Header.CoreOnline != "Online" {
		t.Fatalf("English locale not active")
	}
	if Toggle() != "zh" || string(LanguageCode()) != "zh" || T().Header.CoreOnline != "在线" {
		t.Fatalf("Chinese toggle failed")
	}
	if Toggle() != "en" || string(LanguageCode()) != "en" {
		t.Fatalf("English toggle failed")
	}
	SetLanguage("zh-CN")
	if string(LanguageCode()) != "zh" {
		t.Fatalf("zh-CN normalization failed")
	}
}

func TestDetect(t *testing.T) {
	oldAll, oldLang := os.Getenv("LC_ALL"), os.Getenv("LANG")
	defer os.Setenv("LC_ALL", oldAll)
	defer os.Setenv("LANG", oldLang)
	os.Setenv("LC_ALL", "")
	os.Setenv("LANG", "zh_CN.UTF-8")
	if Detect() != Chinese {
		t.Fatalf("Detect() = %q, want zh", Detect())
	}
	os.Setenv("LC_ALL", "C")
	os.Setenv("LANG", "en_US.UTF-8")
	if Detect() != English {
		t.Fatalf("Detect() = %q, want en", Detect())
	}
}
