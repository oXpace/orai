package runtime

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/version"
)

// 시나리오: 실행 중 역할에 한 번 알린다 (#126)
func TestRunningRolesHearOnceWhenRulesChange(t *testing.T) {
	f := newFixture(t)
	saved := version.Version
	t.Cleanup(func() { version.Version = saved })
	version.Version = "0.12.0"
	root := mail.Root(f.p.MailRoot())
	if err := mail.Init(root, f.p.Config.Handles()); err != nil {
		t.Fatal(err)
	}
	skill := filepath.Join(f.p.Root, ".agents", "skills", "orai", "SKILL.md")
	write := func(text string) {
		if err := os.MkdirAll(filepath.Dir(skill), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(skill, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("v1")
	lock, err := state.RoleLock(f.p.RoleFiles("lead")) // lead runs; dev does not
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	notices := func(role string) int {
		ids, _ := root.Pending(role)
		return len(ids)
	}

	if err := AnnounceRules(f.p); err != nil || notices("lead") != 0 {
		t.Fatalf("first sighting only records: %v, %d", err, notices("lead"))
	}
	write("v2")
	if err := AnnounceRules(f.p); err != nil || notices("lead") != 1 || notices("dev") != 0 {
		t.Fatalf("after a change: %v lead=%d dev=%d", err, notices("lead"), notices("dev"))
	}
	ids, _ := root.Pending("lead")
	msg, _ := root.Original("lead", ids[0])
	h := msg.Header
	if h.Kind != "status" || h.Notify != mail.NotifyPassive || strings.Join(h.Labels, ",") != RulesChangedLabel ||
		!strings.HasPrefix(h.Subject, "Orai rules changed: 0.12.0+") || !strings.Contains(msg.Body, "orai lead") {
		t.Fatalf("notice %+v %q", h, msg.Body)
	}
	if AnnounceRules(f.p); notices("lead") != 1 {
		t.Fatalf("a repeat sent %d", notices("lead"))
	}

	// Concurrent triggers send one notice per version.
	write("v3")
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _ = AnnounceRules(f.p) }()
	}
	wg.Wait()
	if got := notices("lead"); got != 2 {
		t.Fatalf("concurrent triggers sent %d notices in all, want 2", got)
	}

	// A failed delivery is not recorded: the next trigger tries again. root writes
	// through 0500, so there the failure cannot be made this way.
	write("v4")
	if os.Geteuid() == 0 {
		t.Log("root: skipping the failed delivery")
	} else {
		inbox := filepath.Join(f.p.MailRoot(), "agents", "lead", "inbox", "new")
		if err := os.Chmod(inbox, 0o500); err != nil {
			t.Fatal(err)
		}
		if err := AnnounceRules(f.p); err == nil {
			t.Fatal("a failed delivery reported no error")
		}
		os.Chmod(inbox, 0o700)
	}
	if err := AnnounceRules(f.p); err != nil || notices("lead") != 3 {
		t.Fatalf("retry: %v %d", err, notices("lead"))
	}

	// A new conversation reads the rules: recorded, not announced.
	write("v5")
	if err := startRules(f.p, f.p.Config.Roles["lead"]); err != nil || notices("lead") != 3 {
		t.Fatalf("fresh start: %v %d", err, notices("lead"))
	}
	if AnnounceRules(f.p); notices("lead") != 3 {
		t.Fatalf("after a fresh start: %d", notices("lead"))
	}

	// A development build announces nothing.
	version.Version = ""
	write("v6")
	if AnnounceRules(f.p); notices("lead") != 3 {
		t.Fatalf("a dev build announced: %d", notices("lead"))
	}
}
