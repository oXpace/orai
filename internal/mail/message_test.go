package mail

import (
	"sort"
	"strings"
	"testing"
	"time"
)

func TestNewIDSortsInCallOrder(t *testing.T) {
	now := time.Now()
	var ids []string
	for i := 0; i < 50; i++ {
		ids = append(ids, NewID(now))
	}
	ids = append(ids, NewID(now.Add(-time.Second)))
	if !sort.StringsAreSorted(ids) {
		t.Fatalf("IDs made at the same or an earlier time must sort in call order: %v", ids)
	}
	if late := IDAt(now.Add(time.Hour)); !strings.HasPrefix(late, now.Add(time.Hour).UTC().Format("2006-01-02T15-04-05.000Z")) {
		t.Fatalf("IDAt must stamp the given time: %s", late)
	}
}
