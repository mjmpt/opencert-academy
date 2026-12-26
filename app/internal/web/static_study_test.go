package web

import (
	"strings"
	"testing"
)

func TestCourseStudyUsesLessonMetadata(t *testing.T) {
	lib := staticEnv(t).lib
	for _, lang := range []string{"en", "pt-br"} {
		study := courseStudy(lib, "az-104", lang)
		count := 0
		for _, lesson := range lib.Course("az-104", lang).Lessons {
			got, ok := study[lesson.ID]
			if !ok || got.Min != lesson.Minutes || len(got.Objectives) == 0 || len(got.Labs) != strings.Count(string(lesson.HTML), `data-oca-widget="lab"`) {
				t.Fatalf("wrong study metadata for %s/%s: %+v", lang, lesson.ID, got)
			}
			for _, lab := range got.Labs {
				if lab[1] == "" || !strings.Contains(string(lesson.HTML), `data-wid="`+lab[0]+`"`) {
					t.Fatalf("invalid lab %v", lab)
				}
				count++
			}
		}
		if count == 0 {
			t.Fatal("expected rendered labs")
		}
	}
}
