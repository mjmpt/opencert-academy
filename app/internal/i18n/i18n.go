// Package i18n holds the site's UI strings and picks a language per request.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

//go:embed locales/*.json
var files embed.FS

// Supported is the order shown in the language switcher: English, Spanish,
// Portuguese, French, German, Italian, Polish, then the remaining languages
// roughly by number of speakers.
var Supported = []string{"en", "es", "pt-br", "fr", "de", "it", "pl", "zh-hans", "hi", "ar", "bn", "ru", "ur", "id", "ja", "ko", "zh-hant"}

var rtl = map[string]bool{"ar": true, "ur": true}

// names are the languages' own names (endonyms), shown the same way in every
// UI language so people can find theirs.
var names = map[string]string{
	"en": "English", "zh-hans": "中文 (简体)", "zh-hant": "中文 (繁體)", "hi": "हिन्दी",
	"es": "Español", "ar": "العربية", "fr": "Français", "bn": "বাংলা",
	"pt-br": "Português (Brasil)", "ru": "Русский", "ur": "اردو",
	"ja": "日本語", "ko": "한국어", "de": "Deutsch", "id": "Bahasa Indonesia", "it": "Italiano", "pl": "Polski",
}

// shorts are the labels shown next to the flag in the header.
var shorts = map[string]string{
	"en": "EN", "zh-hans": "简", "zh-hant": "繁", "hi": "हि", "es": "ES", "ar": "ع",
	"fr": "FR", "bn": "বা", "pt-br": "PT", "ru": "RU", "ur": "ار",
	"ja": "JA", "ko": "KO", "de": "DE", "id": "ID", "it": "IT", "pl": "PL",
}

// Name returns a language's own name, or the code if unknown.
func Name(l string) string {
	if n, ok := names[l]; ok {
		return n
	}
	return l
}

// Short returns the header label for a language.
func Short(l string) string {
	if n, ok := shorts[l]; ok {
		return n
	}
	return strings.ToUpper(l)
}

type Catalog map[string]string

var catalogs = map[string]Catalog{}

func init() {
	// A launch language whose catalog file is not written yet is left out of
	// Supported (and so of the menu and detection) instead of stopping the
	// server. The completeness test in i18n_test.go requires all of them.
	var have []string
	for _, l := range Supported {
		raw, err := files.ReadFile("locales/" + l + ".json")
		if err != nil {
			if l == "en" {
				panic(err)
			}
			continue
		}
		have = append(have, l)
		c := Catalog{}
		if err := json.Unmarshal(raw, &c); err != nil {
			panic(fmt.Sprintf("locale %s: %v", l, err))
		}
		catalogs[l] = c
	}
	Supported = have
}

// Launch is the full launch language set (catalogs may still be missing).
var Launch = []string{"en", "es", "pt-br", "fr", "de", "it", "pl", "zh-hans", "hi", "ar", "bn", "ru", "ur", "id", "ja", "ko", "zh-hant"}

func IsSupported(l string) bool {
	_, ok := catalogs[l]
	return ok
}

// T returns the string for key in lang, falling back to English, then to the
// key itself so a missing string is visible instead of blank.
func T(lang, key string, args ...any) string {
	s, ok := catalogs[lang][key]
	if !ok {
		s, ok = catalogs["en"][key]
	}
	if !ok {
		return key
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

// Has reports whether lang's own catalog has key (no English fallback).
func Has(lang, key string) bool {
	_, ok := catalogs[lang][key]
	return ok
}

// Dir returns "rtl" for right-to-left languages.
func Dir(lang string) string {
	if rtl[lang] {
		return "rtl"
	}
	return "ltr"
}

// HTMLLang maps our URL code to a BCP 47 tag for <html lang>.
func HTMLLang(l string) string {
	switch l {
	case "pt-br":
		return "pt-BR"
	case "zh-hans":
		return "zh-Hans"
	case "zh-hant":
		return "zh-Hant"
	}
	return l
}

// Keys lists every key of a catalog (used by the completeness test).
func Keys(lang string) []string {
	var out []string
	for k := range catalogs[lang] {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// CookieName stores the visitor's explicit language choice.
const CookieName = "lang"

// Detect picks a language: the saved choice, then Accept-Language, then the
// Cloudflare CF-IPCountry header, then English. The IP address itself is never
// read or stored here.
func Detect(r *http.Request) string {
	// The hosted site sets the choice as a __Host- cookie; cookies from
	// before that carry the plain name. The prefixed one wins if both exist.
	for _, name := range []string{"__Host-" + CookieName, CookieName} {
		if c, err := r.Cookie(name); err == nil && IsSupported(c.Value) {
			return c.Value
		}
	}
	if l := fromAcceptLanguage(r.Header.Get("Accept-Language")); l != "" {
		return l
	}
	if l := fromCountry(r.Header.Get("CF-IPCountry")); l != "" {
		return l
	}
	return "en"
}

func fromAcceptLanguage(h string) string {
	type tag struct {
		lang string
		q    float64
	}
	var tags []tag
	for _, part := range strings.Split(h, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, params, _ := strings.Cut(part, ";")
		q := 1.0
		if v, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				q = f
			}
		}
		if q > 0 {
			tags = append(tags, tag{strings.ToLower(strings.TrimSpace(name)), q})
		}
	}
	sort.SliceStable(tags, func(i, j int) bool { return tags[i].q > tags[j].q })
	for _, t := range tags {
		if l := match(t.lang); l != "" {
			return l
		}
	}
	return ""
}

// match maps a browser tag (already lower case) to a supported language. Any
// Portuguese tag maps to pt-br, since that is the only Portuguese catalog for
// now. Chinese maps to Traditional for Taiwan, Hong Kong and Macau, and to
// Simplified everywhere else.
func match(tag string) string {
	tag = strings.ReplaceAll(tag, "_", "-")
	if IsSupported(tag) {
		return tag
	}
	base, rest, _ := strings.Cut(tag, "-")
	switch base {
	case "pt":
		return "pt-br"
	case "zh":
		for _, sub := range strings.Split(rest, "-") {
			switch sub {
			case "hant", "tw", "hk", "mo":
				return "zh-hant"
			}
		}
		return "zh-hans"
	case "en", "es", "hi", "ar", "fr", "bn", "ru", "ur", "ja", "ko", "de", "id", "it", "pl":
		return base
	}
	return ""
}

// countryLang maps a CF-IPCountry code to a language, only where one of our
// languages is clearly the main language of the web in that country. India
// is left out on purpose: many Indian visitors browse in English, so they get
// Hindi only when the browser asks for it.
var countryLang = map[string]string{
	"BR": "pt-br", "PT": "pt-br", "AO": "pt-br", "MZ": "pt-br", "CV": "pt-br", "GW": "pt-br", "ST": "pt-br", "TL": "pt-br",
	"ES": "es", "MX": "es", "AR": "es", "CO": "es", "CL": "es", "PE": "es", "VE": "es", "EC": "es", "GT": "es", "CU": "es",
	"BO": "es", "DO": "es", "HN": "es", "PY": "es", "SV": "es", "NI": "es", "CR": "es", "PA": "es", "UY": "es", "GQ": "es", "PR": "es",
	"CN": "zh-hans", "SG": "zh-hans", "TW": "zh-hant", "HK": "zh-hant", "MO": "zh-hant",
	"BD": "bn",
	"PK": "ur",
	"RU": "ru", "BY": "ru", "KZ": "ru", "KG": "ru",
	"FR": "fr", "BE": "fr", "LU": "fr", "MC": "fr", "SN": "fr", "CI": "fr", "ML": "fr", "BF": "fr", "NE": "fr", "GN": "fr",
	"BJ": "fr", "TG": "fr", "CM": "fr", "GA": "fr", "CG": "fr", "CD": "fr", "MG": "fr", "HT": "fr", "TD": "fr", "CF": "fr",
	"SA": "ar", "EG": "ar", "AE": "ar", "MA": "ar", "DZ": "ar", "TN": "ar", "LY": "ar", "SD": "ar", "IQ": "ar", "SY": "ar",
	"JO": "ar", "LB": "ar", "PS": "ar", "KW": "ar", "QA": "ar", "BH": "ar", "OM": "ar", "YE": "ar", "MR": "ar",
	"JP": "ja", "KR": "ko", "DE": "de", "AT": "de", "ID": "id", "IT": "it",
	"PL": "pl",
}

func fromCountry(cc string) string { return countryLang[strings.ToUpper(strings.TrimSpace(cc))] }

// Exam facts are keyed by the exact registry value so changing the source
// invalidates old translations. "*" holds compact dates, codes and numbers
// shared across locales. English retains the full source wording.
//
//go:embed exam_facts.json
var examFactsJSON []byte

var examFacts map[string]Catalog

func init() {
	if err := json.Unmarshal(examFactsJSON, &examFacts); err != nil {
		panic(err)
	}
}

func ExamFact(lang, value string) string {
	if lang != "en" {
		labels := examFacts[value]
		if s := labels[lang]; s != "" {
			return s
		}
		if s := labels["*"]; s != "" {
			return s
		}
	}
	return value
}
