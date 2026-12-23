package annotate

import (
	"strings"
	"testing"
)

func TestLengthOverTheLimitOnly(t *testing.T) {
	at := strings.Repeat("word ", 34) + "end."
	over := strings.Repeat("word ", 35) + "end."
	code := strings.Repeat("word ", 34) + "`go test ./...` end."
	got := Length("s1", scene(at, over, code))
	if len(got) != 1 || got[0].Sentence != over || got[0].Message != "long sentence: 36 words" {
		t.Errorf("got %+v", got)
	}
}
