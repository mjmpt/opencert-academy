package sim

import (
	"testing"

	"opencertacademy.com/oca/internal/content"
)

func TestScaleResult(t *testing.T) {
	aws := &content.Exam{Practice: content.Practice{ScaleMin: 100, ScaleMax: 1000, Pass: 700}}
	comptia := &content.Exam{Practice: content.Practice{ScaleMin: 100, ScaleMax: 900, Pass: 750}}
	hpe := &content.Exam{Practice: content.Practice{Percent: true, Pass: 67}}
	cases := []struct {
		e              *content.Exam
		correct, total int
		score, target  int
		passed         bool
	}{
		{aws, 50, 65, 792, 850, true},      // 100 + 900*50/65 = 792.3
		{aws, 30, 65, 515, 850, false},     // 100 + 900*30/65 = 515.4
		{comptia, 72, 90, 740, 830, false}, // 100 + 800*0.8 = 740; target 825 rounds to 830
		{comptia, 80, 90, 811, 830, true},
		{hpe, 40, 60, 67, 84, true}, // 66.7 rounds to 67, target 83.5 rounds to 84
		{hpe, 0, 0, 0, 84, false},
	}
	for _, c := range cases {
		r := ScaleResult(c.e, c.correct, c.total)
		if r.Score != c.score || r.Target != c.target || r.Passed != c.passed {
			t.Errorf("%d/%d on %+v: got score %d target %d passed %v, want %d %d %v",
				c.correct, c.total, c.e.Practice, r.Score, r.Target, r.Passed, c.score, c.target, c.passed)
		}
	}
	if r := ScaleResult(&content.Exam{Practice: content.Practice{Percent: true, Pass: 70, Estimated: []string{"pass"}}}, 1, 2); !r.PassEst {
		t.Error("estimated pass mark not flagged")
	}
}
