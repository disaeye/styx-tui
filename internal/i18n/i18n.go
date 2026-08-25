package i18n

import (
	"os"
	"strings"
	"sync"
)

type Language string

const (
	English Language = "en"
	Chinese Language = "zh"
)

type Messages struct {
	Header  HeaderMessages
	Tabs    TabMessages
	Proxies ProxiesMessages
	Footer  FooterMessages
	Toasts  ToastMessages
	Banner  BannerMessages
	Common  CommonMessages
}
type HeaderMessages struct{ CoreOnline, CoreOffline, EnvOn, EnvOff, ModeRule, ModeGlobal, ModeDirect, Up, Down string }
type TabMessages struct{ Proxies, Health, Connections, Logs string }
type ProxiesMessages struct{ GroupsTitle, NodesTitle, FilterPrompt, Active, Avail, Timeout, Fixed, Testing, NoNodes, NoGroups, LatencyMs string }
type FooterMessages struct{ Nav, Select, Filter, Test, TestGroup, Subshell, Help, Quit, Lang string }
type ToastMessages struct{ SwitchedTo, Unpinned, Tested, CoreOffline, AuthFailed, Unauthorized, CopySuccess, EnvToggled string }
type BannerMessages struct{ AuthRequired, Offline, TermTooSmall string }
type CommonMessages struct{ HelpTitle, Close, Version string }

var mu sync.RWMutex
var currentLang Language = English
var currentMsgs = En

func T() Messages            { mu.RLock(); defer mu.RUnlock(); return currentMsgs }
func LanguageCode() Language { mu.RLock(); defer mu.RUnlock(); return currentLang }
func SetLanguage(lang string) string {
	l := normalize(lang)
	mu.Lock()
	currentLang = l
	if l == Chinese {
		currentMsgs = Zh
	} else {
		currentMsgs = En
	}
	mu.Unlock()
	return string(l)
}
func Toggle() string {
	mu.Lock()
	if currentLang == English {
		currentLang, currentMsgs = Chinese, Zh
	} else {
		currentLang, currentMsgs = English, En
	}
	l := currentLang
	mu.Unlock()
	return string(l)
}
func Detect() Language {
	for _, env := range []string{"LC_ALL", "LANG"} {
		if strings.HasPrefix(strings.ToLower(os.Getenv(env)), "zh") {
			return Chinese
		}
	}
	return English
}
func normalize(lang string) Language {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "auto" || lang == "" {
		return Detect()
	}
	if strings.HasPrefix(lang, "zh") {
		return Chinese
	}
	return English
}
