package i18n

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

var verbRe = regexp.MustCompile(`%[%a-zA-Z]`)

// verbs lists a format string's placeholders in order ("%d", "%s", "%%").
func verbs(s string) string { return strings.Join(verbRe.FindAllString(s, -1), " ") }

// Every catalog has exactly the English keys, and the same placeholders in the
// same order per string, so a translation cannot break a format call.
func TestCatalogsComplete(t *testing.T) {
	en := catalogs["en"]
	if len(Supported) != 17 {
		t.Errorf("Supported has %d languages, the launch set has 17", len(Supported))
	}
	for _, l := range Supported {
		c := catalogs[l]
		if len(c) == 0 {
			t.Errorf("%s: catalog is empty", l)
		}
		for k, v := range en {
			tv, ok := c[k]
			if !ok {
				t.Errorf("%s: missing key %s", l, k)
				continue
			}
			if verbs(tv) != verbs(v) {
				t.Errorf("%s: %s has placeholders %q, English has %q", l, k, verbs(tv), verbs(v))
			}
			if strings.TrimSpace(tv) == "" && strings.TrimSpace(v) != "" {
				t.Errorf("%s: %s is empty", l, k)
			}
		}
		for k := range c {
			if _, ok := en[k]; !ok {
				t.Errorf("%s: extra key %s", l, k)
			}
		}
	}
}

// Site copy follows the style rules too.
func TestCatalogStyle(t *testing.T) {
	for _, l := range Supported {
		for k, v := range catalogs[l] {
			if strings.ContainsAny(v, "—–…") {
				t.Errorf("%s %s: dash or ellipsis character", l, k)
			}
			if strings.Contains(v, " - ") {
				t.Errorf("%s %s: spaced hyphen", l, k)
			}
			if strings.Contains(v, "!") {
				t.Errorf("%s %s: exclamation mark", l, k)
			}
		}
	}
}

func TestDetect(t *testing.T) {
	cases := []struct {
		cookie, accept, country, want string
	}{
		{"es", "pt-BR", "BR", "es"},                    // saved choice wins
		{"", "pt-BR,pt;q=0.9,en;q=0.8", "US", "pt-br"}, // then Accept-Language
		{"", "nl-NL,es;q=0.5", "", "es"},               // first supported tag by quality
		{"", "fr-FR,es;q=0.5", "", "fr"},               // French is a launch language
		{"", "de-DE", "MX", "de"},                      // supported tag wins over country
		{"", "", "BR", "pt-br"},
		{"", "", "", "en"},                    // then English
		{"xx", "en-GB", "", "en"},             // invalid cookie ignored
		{"", "es;q=0, pt;q=0.2", "", "pt-br"}, // q=0 means not acceptable
		{"", "zh-CN,zh;q=0.9", "", "zh-hans"},
		{"", "zh-SG", "", "zh-hans"},
		{"", "zh", "", "zh-hans"},
		{"", "zh-Hans-CN", "", "zh-hans"},
		{"", "zh-TW,en;q=0.5", "", "zh-hant"}, // Traditional Chinese is offered
		{"", "zh-Hant-HK", "", "zh-hant"},
		{"", "ja-JP", "", "ja"},
		{"", "ko-KR", "", "ko"},
		{"", "id-ID", "", "id"},
		{"", "it-IT", "", "it"},
		{"", "pl-PL", "", "pl"},
		{"", "pl", "", "pl"},
		{"", "nl-NL", "MX", "es"}, // unsupported tag, country decides
		{"", "hi-IN,en;q=0.8", "", "hi"},
		{"", "en-IN", "IN", "en"},
		{"", "", "IN", "en"}, // India stays English unless the browser asks
		{"", "ar-EG", "", "ar"},
		{"", "ar", "", "ar"},
		{"", "fr-CA,fr;q=0.9", "", "fr"},
		{"", "bn-BD", "", "bn"},
		{"", "ru-RU", "", "ru"},
		{"", "ur-PK", "", "ur"},
		{"", "nl-NL", "CN", "zh-hans"},
		{"", "", "SG", "zh-hans"},
		{"", "", "TW", "zh-hant"},
		{"", "", "BD", "bn"},
		{"", "", "PK", "ur"},
		{"", "", "RU", "ru"},
		{"", "", "KZ", "ru"},
		{"", "", "FR", "fr"},
		{"", "", "SN", "fr"},
		{"", "", "SA", "ar"},
		{"", "", "MA", "ar"},
		{"", "", "JP", "ja"},
		{"", "", "KR", "ko"},
		{"", "", "DE", "de"},
		{"", "", "ID", "id"},
		{"", "", "IT", "it"},
		{"", "", "PL", "pl"},
		{"", "", "AR", "es"}, // AR is Argentina
		{"ur", "en-US", "US", "ur"},
		{"zh-hans", "", "", "zh-hans"},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		if c.cookie != "" {
			r.Header.Set("Cookie", CookieName+"="+c.cookie)
		}
		if c.accept != "" {
			r.Header.Set("Accept-Language", c.accept)
		}
		if c.country != "" {
			r.Header.Set("CF-IPCountry", c.country)
		}
		if got := Detect(r); got != c.want {
			t.Errorf("Detect(cookie=%q accept=%q country=%q) = %q, want %q", c.cookie, c.accept, c.country, got, c.want)
		}
	}
}

func TestLangMeta(t *testing.T) {
	cases := map[string][2]string{ // code: html lang, dir
		"en": {"en", "ltr"}, "pt-br": {"pt-BR", "ltr"}, "zh-hans": {"zh-Hans", "ltr"},
		"zh-hant": {"zh-Hant", "ltr"}, "ja": {"ja", "ltr"}, "ko": {"ko", "ltr"},
		"de": {"de", "ltr"}, "id": {"id", "ltr"}, "it": {"it", "ltr"}, "pl": {"pl", "ltr"},
		"ar": {"ar", "rtl"}, "ur": {"ur", "rtl"}, "hi": {"hi", "ltr"}, "ru": {"ru", "ltr"},
	}
	for code, want := range cases {
		if got := HTMLLang(code); got != want[0] {
			t.Errorf("HTMLLang(%s) = %s, want %s", code, got, want[0])
		}
		if got := Dir(code); got != want[1] {
			t.Errorf("Dir(%s) = %s, want %s", code, got, want[1])
		}
	}
	for _, l := range Supported {
		if Name(l) == l || Short(l) == "" {
			t.Errorf("%s: no native name or short label", l)
		}
	}
}

func TestPolishLanguageRegistration(t *testing.T) {
	if got, want := len(Supported), 17; got != want {
		t.Fatalf("Supported has %d languages, want %d", got, want)
	}
	if Supported[6] != "pl" {
		t.Fatalf("Polish should immediately follow Italian, got %q at index 6", Supported[6])
	}
	if !IsSupported("pl") || Name("pl") != "Polski" || Short("pl") != "PL" {
		t.Fatal("Polish UI language metadata is not registered")
	}
	if !Has("pl", "home.title") || T("pl", "home.title") == T("en", "home.title") {
		t.Fatal("Polish UI strings are missing or falling back to English")
	}
	if T("pl", "no.such.key") != "no.such.key" {
		t.Fatal("missing Polish key should use the existing key fallback")
	}
}

func TestTFallback(t *testing.T) {
	if T("pt-br", "no.such.key") != "no.such.key" {
		t.Error("missing key should return the key")
	}
	if T("pt-br", "exam.minutes", 45) != "45 minutos" {
		t.Errorf("format: %q", T("pt-br", "exam.minutes", 45))
	}
}
