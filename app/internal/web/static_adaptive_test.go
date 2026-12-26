package web

import (
	"strings"
	"testing"
)

func TestObjectiveLessonLinks(t *testing.T) {
	lib := staticEnv(t).lib
	for _, tc := range []struct{ lang, want string }{{"es", "es"}, {"ur", "en"}} {
		links := objectiveLessonLinks(lib, "az-900", tc.lang, "/academy")
		got := links["az900-1.1"]
		if got[0] == "" || !strings.HasPrefix(got[1], "/academy/"+tc.want+"/exams/az-900/lessons/az900-l-1.1/") {
			t.Errorf("%s: wrong lesson or fallback: %v", tc.lang, got)
		}
	}
}
