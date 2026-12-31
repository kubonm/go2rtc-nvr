package recent

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"testing"
)

func TestLog(t *testing.T) {
	var l Log
	logger := log.New(&l, "", 0)
	for n := range most + 5 {
		logger.Printf("line %d", n)
	}
	logger.Print(strings.Repeat("ž", longest))
	if got := l.Last(3, ""); len(got) != 3 || got[0] != fmt.Sprintf("line %d", most+3) || len(got[2]) != longest {
		t.Errorf("last = %q", got)
	}
	if got := l.Last(10, "LINE 40"); !slices.Equal(got, []string{"line 40", "line 400", "line 401", "line 402", "line 403", "line 404"}) {
		t.Errorf("found = %q", got)
	}
	if got := l.Last(most+10, "line"); len(got) != most-1 {
		t.Errorf("%d lines are kept", len(got))
	}
}
