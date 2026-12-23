package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/oXpace/orai/internal/state"
)

var ErrNotFound = errors.New("message not found")

// validID rejects anything that could escape the mailbox directory.
func validID(id string) (string, error) {
	id = strings.TrimSuffix(id, ".md")
	if id == "" || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") || strings.HasPrefix(id, ".") {
		return "", fmt.Errorf("invalid message id %q", id)
	}
	return id, nil
}

// shortPattern is a short ID: the 8 random hex digits that end every ID NewID makes.
var shortPattern = regexp.MustCompile(`^[0-9a-f]{8}$`)

// ShortID is the part of id that notifications show: its last 8 random hex digits, or
// the whole id when it does not end that way.
func ShortID(id string) string {
	if i := strings.LastIndex(id, "_"); i >= 0 && shortPattern.MatchString(id[i+1:]) {
		return id[i+1:]
	}
	return id
}

// ErrAmbiguous is a short ID that more than one message in the mailbox ends with.
var ErrAmbiguous = errors.New("short message id matches more than one message")

// resolve turns a short ID into the one full ID in leaves (mailbox folders of handle)
// that ends with it. Anything else is returned as given.
func (r Root) resolve(handle, id string, leaves ...string) (string, error) {
	if !shortPattern.MatchString(id) {
		return id, nil
	}
	var found []string
	seen := map[string]bool{}
	for _, leaf := range leaves {
		matches, _ := filepath.Glob(filepath.Join(r.box(handle, leaf), "*_"+id+".md"))
		for _, m := range matches {
			full := strings.TrimSuffix(filepath.Base(m), ".md")
			if !seen[full] {
				seen[full] = true
				found = append(found, full)
			}
		}
	}
	switch len(found) {
	case 0:
		return id, nil // not found under the short form: the caller reports it as usual
	case 1:
		return found[0], nil
	}
	sort.Strings(found)
	return "", fmt.Errorf("%w: %s is %s; give the full ID", ErrAmbiguous, id, strings.Join(found, ", "))
}

func (r Root) session() string { return filepath.Base(string(r)) }

// UnknownMailboxError names the handles that have no complete mailbox.
type UnknownMailboxError struct{ Handles []string }

func (e *UnknownMailboxError) Error() string {
	return "unknown or incomplete mailbox: " + strings.Join(e.Handles, ", ")
}

func (r Root) requireHandles(handles ...string) error {
	if !r.Initialized() {
		return fmt.Errorf("mailboxes are not initialized at %s", r)
	}
	if missing := r.Missing(handles); len(missing) > 0 {
		return &UnknownMailboxError{Handles: missing}
	}
	return nil
}

// deliver publishes data as inbox/new/<name> without ever replacing an existing file.
func (r Root) deliver(handle, name string, data []byte) error {
	tmp := filepath.Join(r.box(handle, "inbox/tmp"), name+".tmp-"+randomHex(8))
	file, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	// link(2) fails if the target exists, so delivery is atomic and no-replace.
	if err := os.Link(tmp, filepath.Join(r.box(handle, "inbox/new"), name)); err != nil {
		return err
	}
	// The file's fsync does not cover its new directory entry.
	return state.SyncDir(r.box(handle, "inbox/new"))
}

type OutboxResult struct {
	Error   string `json:"error"`
	Written bool   `json:"written"`
}

type SendResult struct {
	ID         string       `json:"id"`
	InReplyTo  string       `json:"in_reply_to,omitempty"`
	OrigBox    string       `json:"original_box,omitempty"`
	Outbox     OutboxResult `json:"outbox"`
	Root       string       `json:"root"`
	Session    string       `json:"session"`
	SourceRoot string       `json:"source_root,omitempty"`
	Subject    string       `json:"subject"`
	Thread     string       `json:"thread"`
	To         []string     `json:"to"`
	Kind       string       `json:"kind,omitempty"`
	// Delivery is set when only some recipients got the message (AMQ's field).
	Delivery *Delivery `json:"delivery,omitempty"`
}

// Delivery reports a message delivered to some recipients only, as AMQ's send --json
// does: who got it, the one whose delivery failed, and who was not tried after that.
type Delivery struct {
	Delivered []string `json:"delivered"`
	Failed    string   `json:"failed,omitempty"`
	Pending   []string `json:"pending"`
	Error     string   `json:"error"`
}

// Undelivered lists the recipients that did not get the message.
func (d *Delivery) Undelivered() []string {
	if d == nil {
		return nil
	}
	return append([]string{d.Failed}, d.Pending...)
}

// PartialDeliveryError is a send that reached some recipients but not all. Result is the
// message as sent, with its Delivery; nothing is sent again.
type PartialDeliveryError struct {
	Result SendResult
	Err    error
}

func (e *PartialDeliveryError) Error() string {
	d := e.Result.Delivery
	return fmt.Sprintf("deliver %s to %s: %v (already delivered to %s)", e.Result.ID, d.Failed, e.Err, strings.Join(d.Delivered, ", "))
}

func (e *PartialDeliveryError) Unwrap() error { return e.Err }

// deliverTo publishes one copy; a variable so tests can fail a recipient.
var deliverTo = Root.deliver

type SendOptions struct {
	Kind, Thread, Subject string
	Refs                  []string
	// Labels are AMQ's message labels.
	Labels []string
	// Notify is "passive" for a message that need not wake the recipient (AMQ's field);
	// "" wakes.
	Notify string
	// Context is AMQ's free-form context object (a settle marker's successor, say).
	Context map[string]any
}

func (r Root) Send(from string, to []string, body string, opt SendOptions) (SendResult, error) {
	if strings.TrimSpace(body) == "" {
		return SendResult{}, errors.New("message body must not be empty")
	}
	if !ValidKind(opt.Kind) {
		return SendResult{}, fmt.Errorf("invalid kind %q (valid: %s)", opt.Kind, strings.Join(Kinds, ", "))
	}
	if opt.Notify != "" && opt.Notify != NotifyPassive && opt.Notify != "wake" {
		return SendResult{}, fmt.Errorf("invalid notify %q (wake or passive)", opt.Notify)
	}
	if err := r.requireHandles(append([]string{from}, to...)...); err != nil {
		return SendResult{}, err
	}
	warnSecrets(body)
	thread := opt.Thread
	if thread == "" {
		if len(to) != 1 {
			return SendResult{}, errors.New("--thread is required for multiple recipients")
		}
		thread = canonicalP2P(from, to[0])
	}
	now := time.Now()
	msg := Message{Header: Header{
		Schema: schema, ID: NewID(now), From: from, To: to, Thread: thread, Subject: opt.Subject,
		Created: now.UTC().Format(time.RFC3339Nano), Refs: opt.Refs, Priority: defaultPriority(opt.Kind), Kind: opt.Kind,
		Notify: opt.Notify, Labels: opt.Labels, Context: opt.Context,
	}, Body: body}
	data, err := msg.Marshal()
	if err != nil {
		return SendResult{}, err
	}
	if len(data) > maxMessageSize {
		// Refuse here: delivered, it would fail to parse on the receiving side and be
		// moved aside unread (AMQ 0.222.0 checks the same before sending).
		return SendResult{}, fmt.Errorf("message is %d bytes, over the %d-byte limit; nothing was sent (put the large part in a file in the repository and send its path)", len(data), maxMessageSize)
	}
	name := msg.Header.ID + ".md"
	var delivered []string
	var failure error
	var delivery *Delivery
	for i, recipient := range to {
		if err := deliverTo(r, recipient, name, data); err != nil {
			if len(delivered) == 0 {
				return SendResult{}, fmt.Errorf("deliver %s to %s: %w", msg.Header.ID, recipient, err)
			}
			// Some got it: report who did and who did not, so one delivery is never
			// read as all of them, and keep the sender's copy below.
			failure = err
			delivery = &Delivery{Delivered: delivered, Failed: recipient, Pending: append([]string{}, to[i+1:]...), Error: err.Error()}
			break
		}
		delivered = append(delivered, recipient)
		if recipient == from {
			// A note to oneself is already read: no notification, nothing pending.
			path := filepath.Join(r.box(from, "inbox/new"), name)
			if _, err := r.consume(from, msg, path); err != nil {
				return SendResult{}, fmt.Errorf("file %s as received: %w", msg.Header.ID, err)
			}
		}
	}
	result := SendResult{ID: msg.Header.ID, Kind: msg.Header.Kind, Root: string(r), SourceRoot: string(r), Session: r.session(),
		Subject: opt.Subject, Thread: thread, To: to, Outbox: OutboxResult{Written: true}, Delivery: delivery}
	// Audit copy in the sender's outbox; delivery already succeeded, so report instead of
	// failing. A partial delivery keeps it too: the open-request list and a batch run
	// again read the sender's copies (AMQ writes none here).
	if err := state.AtomicWrite(filepath.Join(r.box(from, "outbox/sent"), name), data, 0o600); err != nil {
		result.Outbox = OutboxResult{Error: err.Error()}
	}
	if failure != nil {
		return result, &PartialDeliveryError{Result: result, Err: failure}
	}
	return result, nil
}

// find locates a message in the handle's inbox, preferring new/.
func (r Root) find(handle, id string) (string, string, error) {
	id, err := r.resolve(handle, id, "inbox/new", "inbox/cur")
	if err != nil {
		return "", "", err
	}
	id, err = validID(id)
	if err != nil {
		return "", "", err
	}
	for _, box := range []string{"new", "cur"} {
		path := filepath.Join(r.box(handle, "inbox/"+box), id+".md")
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
			return path, box, nil
		}
	}
	return "", "", fmt.Errorf("%w: %s", ErrNotFound, id)
}

// MalformedError is a message file that exists but cannot be parsed. It is a property
// of that one file, so it must never stop the messages behind it.
type MalformedError struct {
	Path string
	Err  error
}

func (e *MalformedError) Error() string { return fmt.Sprintf("%s: %v", e.Path, e.Err) }
func (e *MalformedError) Unwrap() error { return e.Err }

func readMessage(path string) (Message, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Message{}, err
	}
	msg, err := Parse(data)
	if err != nil {
		return Message{}, &MalformedError{Path: path, Err: err}
	}
	return msg, nil
}

// deadLetter moves an unreadable message from inbox/new to dlq/new, byte for byte, as
// AMQ does. The copy is linked and flushed before the source is removed, so a crash
// leaves the message in at least one place.
func (r Root) deadLetter(me, path string) (string, error) {
	dir := r.box(me, "dlq/new")
	target := filepath.Join(dir, filepath.Base(path))
	if err := os.Link(path, target); err != nil {
		// A move that was interrupted after the link leaves the same file in both
		// places; finish it. Any other file under that name is kept, not replaced.
		source, statErr := os.Stat(path)
		existing, existErr := os.Stat(target)
		if statErr != nil || existErr != nil || !os.SameFile(source, existing) {
			return "", err
		}
	}
	if err := state.SyncDir(dir); err != nil {
		return "", err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	return target, state.SyncDir(filepath.Dir(path))
}

func (r Root) Reply(me, id, body, kind string) (SendResult, error) {
	return r.ReplyNotify(me, id, body, kind, "")
}

// ReplyNotify is Reply with a notification intent for the answer (see SendOptions).
func (r Root) ReplyNotify(me, id, body, kind, notify string) (SendResult, error) {
	return r.ReplyWith(me, id, body, SendOptions{Kind: kind, Notify: notify})
}

// ReplyWith answers id like Reply; opt sets the kind, notification intent, labels and a
// subject of its own (the original's subject otherwise). Thread and refs come from the
// original.
func (r Root) ReplyWith(me, id, body string, opt SendOptions) (SendResult, error) {
	kind, notify := opt.Kind, opt.Notify
	path, box, err := r.find(me, id)
	if err != nil {
		return SendResult{}, err
	}
	original, err := readMessage(path)
	if err != nil {
		return SendResult{}, err
	}
	subject := "Re: (no subject)"
	if line := FirstLine(original.Body, 60); line != "" {
		subject = "Re: " + line
	}
	if s := original.Header.Subject; s != "" {
		subject = s
		if !strings.HasPrefix(strings.ToLower(s), "re:") {
			subject = "Re: " + s
		}
	}
	if kind == "" {
		switch original.Header.Kind {
		case "review_request":
			kind = "review_response"
		case "question":
			kind = "answer"
		case "todo":
			kind = "status" // AMQ 0.124.0: a reply to a todo reports on it
		default:
			kind = original.Header.Kind
		}
	}
	if opt.Subject != "" {
		subject = opt.Subject
	}
	result, err := r.Send(me, []string{original.Header.From}, body,
		SendOptions{Kind: kind, Thread: original.Header.Thread, Subject: subject, Refs: []string{original.Header.ID}, Notify: notify,
			Labels: opt.Labels, Context: opt.Context})
	if err != nil {
		return SendResult{}, err
	}
	result.InReplyTo, result.OrigBox, result.SourceRoot = original.Header.ID, box, ""
	return result, nil
}

type ListItem struct {
	ID       string    `json:"id"`
	From     string    `json:"from"`
	Subject  string    `json:"subject"`
	Thread   string    `json:"thread"`
	Created  string    `json:"created"`
	Box      string    `json:"box"`
	Path     string    `json:"path"`
	Priority string    `json:"priority,omitempty"`
	Kind     string    `json:"kind,omitempty"`
	sortKey  time.Time `json:"-"`
}

// ListNew lists unread messages oldest first without consuming them. A file that
// cannot be parsed is left out here and dead-lettered by the next drain.
func (r Root) ListNew(me string) ([]ListItem, error) {
	items, _, err := r.scanNew(me)
	return items, err
}

func (r Root) scanNew(me string) ([]ListItem, []*MalformedError, error) {
	dir := r.box(me, "inbox/new")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []ListItem{}, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	items := []ListItem{}
	var malformed []*MalformedError
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		msg, err := readMessage(path)
		var bad *MalformedError
		if errors.As(err, &bad) {
			malformed = append(malformed, bad)
			continue
		}
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue // consumed concurrently
			}
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		h := msg.Header
		key, _ := time.Parse(time.RFC3339Nano, h.Created)
		items = append(items, ListItem{ID: h.ID, From: h.From, Subject: h.Subject, Thread: h.Thread, Created: h.Created,
			Box: "new", Path: path, Priority: h.Priority, Kind: h.Kind, sortKey: key})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if !items[i].sortKey.Equal(items[j].sortKey) {
			return items[i].sortKey.Before(items[j].sortKey)
		}
		return items[i].ID < items[j].ID
	})
	return items, malformed, nil
}

// Pending returns unread message IDs, sorted. Notifiers call it on every change and
// every fallback tick, and need only the IDs, so it reads file names (AMQ names each
// file <id>.md) and never parses: one bad file cannot silence the others.
func (r Root) Pending(me string) ([]string, error) {
	entries, err := os.ReadDir(r.box(me, "inbox/new"))
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || !strings.HasSuffix(name, ".md") {
			continue
		}
		if id, err := validID(name); err == nil {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids, nil
}

// NotifyPassive is the notify value of a message that does not wake its recipient.
const NotifyPassive = "passive"

// headerLimit is how much of a pending file Head reads: the header, never the body.
const headerLimit = 4 * 1024

// Head is what a notifier reads of an unread message: its kind and notify intent.
type Head struct {
	Kind, Notify string
}

// Head reads the kind and notify of the unread message id. It reads only the head of
// the file, up to headerLimit, and decodes only the header; a file it cannot read or
// whose header does not fit gives the zero Head, so a broken message still wakes.
func (r Root) Head(me, id string) Head {
	file, err := os.Open(filepath.Join(r.box(me, "inbox/new"), id+".md"))
	if err != nil {
		return Head{}
	}
	defer file.Close()
	head := make([]byte, headerLimit)
	n, _ := io.ReadFull(file, head)
	head = bytes.ReplaceAll(head[:n], []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(head, []byte(frontmatterHead)) {
		return Head{}
	}
	var header struct {
		Kind   string `json:"kind"`
		Notify string `json:"notify"`
	}
	if err := json.NewDecoder(bytes.NewReader(head[len(frontmatterHead):])).Decode(&header); err != nil {
		return Head{}
	}
	return Head{Kind: header.Kind, Notify: header.Notify}
}

// Passive reports whether the unread message id carries notify: passive (see Head).
func (r Root) Passive(me, id string) bool { return r.Head(me, id).Notify == NotifyPassive }

func (r Root) receiptPath(me, id string) string {
	return filepath.Join(r.box(me, "receipts"), id+"__"+me+"__drained.json")
}

func (r Root) writeReceipt(me string, h Header) error {
	receipt := map[string]any{"schema": schema, "msg_id": h.ID, "thread": h.Thread,
		"sender": h.From, "consumer": me, "stage": "drained", "emitted_at": time.Now().UTC().Format(time.RFC3339Nano)}
	return state.AtomicWrite(r.receiptPath(me, h.ID), state.JSONBytes(receipt), 0o600)
}

// consume moves a new message to cur/ and records a drained receipt (AMQ semantics).
// The move is what receives the message. A receipt that cannot be written comes back
// as receiptErr: the caller still gets the message, and the next read writes it
// (AMQ 0.133.0), instead of the message sitting in cur/ unseen.
func (r Root) consume(me string, msg Message, path string) (receiptErr, err error) {
	dir := r.box(me, "inbox/cur")
	if err := os.Rename(path, filepath.Join(dir, filepath.Base(path))); err != nil {
		return nil, err
	}
	if err := state.SyncDir(dir); err != nil {
		return err, nil
	}
	return r.writeReceipt(me, msg.Header), nil
}

type DrainedItem struct {
	ID         string   `json:"id"`
	From       string   `json:"from"`
	To         []string `json:"to"`
	Thread     string   `json:"thread"`
	Subject    string   `json:"subject"`
	Created    string   `json:"created"`
	Body       *string  `json:"body,omitempty"`
	Priority   string   `json:"priority,omitempty"`
	Kind       string   `json:"kind,omitempty"`
	MovedToCur bool     `json:"moved_to_cur"`
	// ReceiptError is set when the message was received but its receipt could not be
	// written yet.
	ReceiptError string `json:"receipt_error,omitempty"`
}

// DeadLetter is an unreadable message that a drain moved out of the inbox.
type DeadLetter struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
	Path   string `json:"path,omitempty"`
	// Error is set when the move itself failed; the file then stays in inbox/new but
	// is still skipped.
	Error string `json:"error,omitempty"`
}

type DrainResult struct {
	Drained      []DrainedItem `json:"drained"`
	Count        int           `json:"count"`
	DeadLettered []DeadLetter  `json:"dead_lettered,omitempty"`
}

func (r Root) quarantine(me string, bad *MalformedError) DeadLetter {
	id, _ := validID(filepath.Base(bad.Path))
	letter := DeadLetter{ID: id, Reason: bad.Err.Error()}
	if moved, err := r.deadLetter(me, bad.Path); err != nil {
		letter.Error = err.Error()
	} else {
		letter.Path = moved
	}
	return letter
}

// Drain receives up to limit messages (0 = all), oldest first.
func (r Root) Drain(me string, limit int, includeBody bool) (DrainResult, error) {
	if err := r.requireHandles(me); err != nil {
		return DrainResult{}, err
	}
	items, malformed, err := r.scanNew(me)
	if err != nil {
		return DrainResult{}, err
	}
	result := DrainResult{Drained: []DrainedItem{}}
	for _, bad := range malformed {
		result.DeadLettered = append(result.DeadLettered, r.quarantine(me, bad))
	}
	for _, item := range items {
		if limit > 0 && result.Count >= limit {
			break
		}
		msg, err := readMessage(item.Path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		var bad *MalformedError
		if errors.As(err, &bad) {
			result.DeadLettered = append(result.DeadLettered, r.quarantine(me, bad))
			continue
		}
		if err != nil {
			return result, err
		}
		receiptErr, err := r.consume(me, msg, item.Path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue // another reader took it
			}
			return result, err
		}
		h := msg.Header
		drained := DrainedItem{ID: h.ID, From: h.From, To: h.To, Thread: h.Thread, Subject: h.Subject, Created: h.Created,
			Priority: h.Priority, Kind: h.Kind, MovedToCur: true}
		if receiptErr != nil {
			drained.ReceiptError = receiptErr.Error()
		}
		if includeBody {
			body := msg.Body
			drained.Body = &body
		}
		result.Drained = append(result.Drained, drained)
		result.Count++
	}
	return result, nil
}

type ReadResult struct {
	Body   string `json:"body"`
	Header Header `json:"header"`
	// AlreadyReceived marks a message that had been received before this call (by an
	// earlier read or drain). A notification can arrive after the message it names was
	// drained, so a caller following notifications must be able to tell a first read
	// from a repeat.
	AlreadyReceived bool   `json:"already_received,omitempty"`
	ReceivedAt      string `json:"received_at,omitempty"`
}

// receivedAt returns when the handle received the message, from its drained receipt;
// empty when no receipt is readable.
func (r Root) receivedAt(me, id string) string {
	receipt, _ := state.ReadJSON(r.receiptPath(me, id))
	at, _ := receipt["emitted_at"].(string)
	return at
}

// Read returns one message by ID and receives it if it was still new. A message that
// was already received is returned too, flagged as such.
func (r Root) Read(me, id string) (ReadResult, error) {
	path, box, err := r.find(me, id)
	if err != nil {
		return ReadResult{}, err
	}
	msg, err := readMessage(path)
	var bad *MalformedError
	if box == "new" && errors.As(err, &bad) {
		letter := r.quarantine(me, bad)
		if letter.Error != "" {
			return ReadResult{}, fmt.Errorf("message %s is unreadable (%s) and could not be moved to dlq: %s", letter.ID, letter.Reason, letter.Error)
		}
		return ReadResult{}, fmt.Errorf("message %s is unreadable (%s); moved to %s", letter.ID, letter.Reason, letter.Path)
	}
	if err != nil {
		return ReadResult{}, err
	}
	if box == "new" {
		// A receipt failure leaves no receipt; the next read of this message writes it.
		if _, err := r.consume(me, msg, path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return ReadResult{}, err
		}
	}
	result := ReadResult{Body: msg.Body, Header: msg.Header}
	if box == "cur" {
		result.AlreadyReceived, result.ReceivedAt = true, r.receivedAt(me, msg.Header.ID)
		if result.ReceivedAt == "" {
			// Received earlier without a receipt (its write failed): write it now.
			_ = r.writeReceipt(me, msg.Header)
		}
	}
	return result, nil
}

// Watch calls wake whenever the handle's inbox/new changes, and at least every
// fallback interval so a missed event only delays, never loses, a notification.
func (r Root) Watch(ctx context.Context, me string, fallback time.Duration, wake func()) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()
	if err := watcher.Add(r.box(me, "inbox/new")); err != nil {
		return err
	}
	ticker := time.NewTicker(fallback)
	defer ticker.Stop()
	wake()
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if event.Op&(fsnotify.Create|fsnotify.Rename|fsnotify.Remove) != 0 {
				wake()
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			_ = err // fall back to the ticker
		case <-ticker.C:
			wake()
		}
	}
}

// FirstLine is the first non-empty line of body, cut to max runes with "…".
func FirstLine(body string, max int) string {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if runes := []rune(line); len(runes) > max {
			return string(runes[:max]) + "…"
		}
		return line
	}
	return ""
}

// LatestInThread returns the most recent message in the handle's inbox (received or
// not) on thread that someone else sent.
func (r Root) LatestInThread(me, thread string) (string, error) {
	received, _, err := r.Mailbox(me)
	if err != nil {
		return "", err
	}
	latest := ""
	for _, m := range received {
		if m.Header.Thread == thread && m.Header.From != me && m.Header.ID > latest {
			latest = m.Header.ID // IDs start with the UTC time
		}
	}
	if latest == "" {
		return "", fmt.Errorf("%w: nothing received on thread %s", ErrNotFound, thread)
	}
	return latest, nil
}

// Original reads a message in the handle's inbox, unread or received, without
// receiving it.
func (r Root) Original(me, id string) (Message, error) {
	path, _, err := r.find(me, id)
	if err != nil {
		return Message{}, err
	}
	return readMessage(path)
}

// Mailbox returns the handle's messages without changing anything: everything in its
// inbox (unread and received) and everything it sent. Unreadable files are skipped.
func (r Root) Mailbox(me string) (received, sent []Message, err error) {
	received, sent, _, err = r.MailboxCounted(me)
	return received, sent, err
}

// MailboxCounted is Mailbox that also says how many files it skipped as unreadable.
func (r Root) MailboxCounted(me string) (received, sent []Message, malformed int, err error) {
	for _, leaf := range []string{"inbox/new", "inbox/cur", "outbox/sent"} {
		messages, bad, err := r.readIn(r.box(me, leaf))
		if err != nil {
			return nil, nil, 0, err
		}
		malformed += bad
		if leaf == "outbox/sent" {
			sent = messages
		} else {
			received = append(received, messages...)
		}
	}
	return received, sent, malformed, nil
}

// DeliverOnce publishes msg into handle's inbox/new unless a message with its ID is
// already there or already received; it reports whether it delivered. A fixed ID makes
// a notice that two processes produce at once arrive once.
func (r Root) DeliverOnce(handle string, msg Message) (bool, error) {
	name := msg.Header.ID + ".md"
	for _, leaf := range []string{"inbox/new", "inbox/cur"} {
		if _, err := os.Lstat(filepath.Join(r.box(handle, leaf), name)); err == nil {
			return false, nil
		}
	}
	data, err := msg.Marshal()
	if err != nil {
		return false, err
	}
	if err := r.deliver(handle, name, data); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
