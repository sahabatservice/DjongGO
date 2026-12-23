package djonggo

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// I18n manages multi-locale translation catalogs with {{var}} interpolation.
type I18n struct {
	defaultLocale string
	catalogs      map[string]map[string]string
	mu            sync.RWMutex
}

// NewI18n creates a localization helper with defaultLocale (defaults to "en").
func NewI18n(defaultLocale string) *I18n {
	if defaultLocale == "" {
		defaultLocale = "en"
	}
	return &I18n{
		defaultLocale: strings.ToLower(defaultLocale),
		catalogs:      make(map[string]map[string]string),
	}
}

// Add merges message translations for a locale.
func (i *I18n) Add(locale string, messages map[string]string) *I18n {
	loc := strings.ToLower(strings.TrimSpace(locale))
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.catalogs[loc] == nil {
		i.catalogs[loc] = make(map[string]string, len(messages))
	}
	for k, v := range messages {
		i.catalogs[loc][k] = v
	}
	return i
}

// T translates key in locale, falling back to the base language tag, then
// defaultLocale, then the key itself. Optional vars replace {{name}} tokens.
func (i *I18n) T(locale, key string, vars ...map[string]any) string {
	loc := strings.ToLower(strings.TrimSpace(locale))
	i.mu.RLock()
	msg, ok := i.lookupLocked(loc, key)
	if !ok {
		if base, _, found := strings.Cut(loc, "-"); found {
			msg, ok = i.lookupLocked(base, key)
		}
	}
	if !ok {
		msg, ok = i.lookupLocked(i.defaultLocale, key)
	}
	i.mu.RUnlock()

	if !ok {
		msg = key
	}
	if len(vars) > 0 && vars[0] != nil {
		for k, v := range vars[0] {
			msg = strings.ReplaceAll(msg, "{{"+k+"}}", fmt.Sprint(v))
		}
	}
	return msg
}

// lookupLocked fetches a translation key from a locale catalog. Caller must hold i.mu.
func (i *I18n) lookupLocked(locale, key string) (string, bool) {
	cat, ok := i.catalogs[locale]
	if !ok {
		return "", false
	}
	v, ok := cat[key]
	return v, ok
}

// LocaleFromRequest extracts the preferred locale from the "lang" query
// parameter or the Accept-Language header, falling back to defaultLocale.
func (i *I18n) LocaleFromRequest(r *http.Request) string {
	if r == nil {
		return i.defaultLocale
	}
	if q := strings.TrimSpace(r.URL.Query().Get("lang")); q != "" {
		return strings.ToLower(q)
	}
	if al := r.Header.Get("Accept-Language"); al != "" {
		first := strings.Split(al, ",")[0]
		tag := strings.Split(first, ";")[0]
		if clean := strings.ToLower(strings.TrimSpace(tag)); clean != "" {
			return clean
		}
	}
	return i.defaultLocale
}
