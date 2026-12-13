package runtime

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/version"
)

// RulesChangedLabel marks the notice a running role gets when Orai or its rules change
// (AMQ's label, #2381).
const RulesChangedLabel = "rules-changed"

// RulesVersion is what a role works by now: the Orai version and a hash of the Orai
// skill and the role's guide as they are on disk. A development build has none: it does
// not announce (AMQ does the same).
var RulesVersion = func(p *project.Project, role config.Role) string {
	v := version.String()
	if v == "dev" {
		return ""
	}
	h := sha256.New()
	var files []string
	_ = filepath.WalkDir(filepath.Join(p.Root, ".agents", "skills", "orai"), func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if role.Guide != "" {
		files = append(files, filepath.Join(p.Root, role.Guide))
	}
	sort.Strings(files)
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		rel, _ := filepath.Rel(p.Root, f)
		fmt.Fprintf(h, "%s\x00%d\x00", rel, len(data))
		h.Write(data)
	}
	return v + "+" + hex.EncodeToString(h.Sum(nil))[:10]
}

func rulesRecord(p *project.Project, role string) string {
	return filepath.Join(p.RolesDir(), role+".rules.json")
}

// AnnounceRules tells each running role, once per rules version, that Orai or its rules
// changed: a passive status in its inbox. A role seen for the first time is only
// recorded (it started with these rules). A failed delivery is not recorded, so the next
// call tries again. Errors are returned, never fatal to the caller.
func AnnounceRules(p *project.Project) error {
	var errs []error
	names := make([]string, 0, len(p.Config.Roles))
	for name := range p.Config.Roles {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if state.Locked(p.RoleFiles(name)) {
			errs = append(errs, noteRules(p, p.Config.Roles[name], false))
		}
	}
	return errors.Join(errs...)
}

// noteRules compares role's recorded rules version with the current one under the
// role's rules lock: the same, nothing; none recorded, record it (and notify only if
// notifyFirst); different, deliver the notice and then record.
func noteRules(p *project.Project, role config.Role, notifyFirst bool) error {
	return checkRules(p, role, notifyFirst, false)
}

// startRules records the rules a new conversation of role starts with: it reads them.
func startRules(p *project.Project, role config.Role) error { return checkRules(p, role, false, true) }

func checkRules(p *project.Project, role config.Role, notifyFirst, fresh bool) error {
	current := RulesVersion(p, role)
	if current == "" {
		return nil
	}
	if err := state.PrivateDirs(p.RolesDir()); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(p.RolesDir(), role.Name+".rules.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	record, err := state.ReadJSON(rulesRecord(p, role.Name))
	if err != nil {
		record = nil // unreadable: treat as unseen, and write it again below
	}
	seen, _ := record["version"].(string)
	if seen == current {
		return nil
	}
	if !fresh && (seen != "" || notifyFirst) {
		if err := deliverRulesNotice(p, role.Name, seen, current); err != nil {
			return fmt.Errorf("rules notice to %s: %w", role.Name, err)
		}
	}
	return state.WriteJSON(rulesRecord(p, role.Name), map[string]any{"version": current, "at": time.Now().UTC().Format(time.RFC3339)})
}

func deliverRulesNotice(p *project.Project, role, seen, current string) error {
	root := mail.Root(p.MailRoot())
	if !root.Initialized() {
		return errors.New("no mailboxes yet")
	}
	now := time.Now()
	body := fmt.Sprintf("Orai나 이 역할이 따르는 지침이 바뀌었다 (%s → %s).\n\n"+
		"- 지금 턴을 마친 뒤 Orai 스킬(.agents/skills/orai/SKILL.md)과 역할 지침을 다시 읽는다.\n"+
		"- 이 세션의 역할 호스트는 끝날 때까지 시작할 때의 orai로 돈다. 새 기능이 필요하면 세션을 닫고 `orai %s`로 다시 연다.\n",
		orNone(seen), current, role)
	_, err := root.DeliverOnce(role, mail.Message{Header: mail.Header{
		Schema: 1, ID: mail.NewID(now), From: role, To: []string{role}, Thread: "orai/rules",
		Subject: "Orai rules changed: " + current, Created: now.UTC().Format(time.RFC3339Nano), Priority: "low",
		Kind: "status", Labels: []string{RulesChangedLabel}, Notify: mail.NotifyPassive,
		Context: map[string]any{"rules_version": current, "previous": seen},
	}, Body: body})
	return err
}

func orNone(s string) string {
	if s == "" {
		return "기록 없음"
	}
	return s
}
