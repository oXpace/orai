package mail

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// traceHeaderLimit bounds what ReadHeader reads of a message file.
const traceHeaderLimit = 64 * 1024

// ReadHeader reads only the header of a message file; the body is never returned (orai
// trace reads other handles' mailboxes, and their bodies are not its to show).
func ReadHeader(path string) (Header, error) {
	file, err := os.Open(path)
	if err != nil {
		return Header{}, err
	}
	defer file.Close()
	reader := bufio.NewReader(io.LimitReader(file, traceHeaderLimit))
	head := make([]byte, len(frontmatterHead))
	if _, err := io.ReadFull(reader, head); err != nil || string(head) != frontmatterHead {
		return Header{}, &MalformedError{Path: path, Err: errFrontmatter}
	}
	var header Header
	if err := json.NewDecoder(reader).Decode(&header); err != nil {
		return Header{}, &MalformedError{Path: path, Err: fmt.Errorf("parse frontmatter: %w", err)}
	}
	return header, nil
}

// Copy is one file of a message in a mailbox: whose, and where (outbox/sent,
// inbox/new, inbox/cur, dlq/new, dlq/cur).
type Copy struct {
	Handle string `json:"handle"`
	Leaf   string `json:"leaf"`
	Path   string `json:"path"`
	Header Header `json:"-"`
	// Err says why the header could not be read; the file is there all the same (a
	// dead-lettered copy is one that could not be parsed).
	Err string `json:"error,omitempty"`
}

// Receipt is a drained receipt: when the handle received the message.
type Receipt struct {
	Handle    string `json:"handle"`
	EmittedAt string `json:"emitted_at"`
	Path      string `json:"path"`
}

// Traced is the mailbox evidence about one message: its copies, the drained receipts and
// the messages whose refs name it. Errors lists the paths that could not be inspected.
type Traced struct {
	ID       string    `json:"id"`
	Copies   []Copy    `json:"copies"`
	Receipts []Receipt `json:"receipts"`
	Replies  []Copy    `json:"replies"`
	Errors   []string  `json:"errors,omitempty"`
	// Handles are the mailboxes looked in, each in TraceLeaves and its receipts.
	Handles []string `json:"handles"`
}

// TraceLeaves are the folders Trace looks in for each mailbox.
var TraceLeaves = traceLeaves

var traceLeaves = []string{"outbox/sent", "inbox/new", "inbox/cur", "dlq/new", "dlq/cur"}

// handlesOnDisk lists every handle with a mailbox folder (retired ones included).
func (r Root) handlesOnDisk() ([]string, error) {
	entries, err := os.ReadDir(r.Path("agents"))
	if err != nil {
		return nil, err
	}
	var handles []string
	for _, e := range entries {
		if e.IsDir() {
			handles = append(handles, e.Name())
		}
	}
	sort.Strings(handles)
	return handles, nil
}

// TraceID resolves a full or short ID against every mailbox.
func (r Root) TraceID(id string) (string, error) {
	id, err := validID(id)
	if err != nil {
		return "", err
	}
	if !shortPattern.MatchString(id) {
		return id, nil
	}
	handles, err := r.handlesOnDisk()
	if err != nil {
		return "", err
	}
	seen := map[string]bool{}
	var found []string
	for _, handle := range handles {
		full, err := r.resolve(handle, id, traceLeaves...)
		if err != nil {
			return "", err
		}
		if full != id && !seen[full] {
			seen[full] = true
			found = append(found, full)
		}
	}
	switch len(found) {
	case 0:
		return id, nil
	case 1:
		return found[0], nil
	}
	sort.Strings(found)
	return "", fmt.Errorf("%w: %s is %s; give the full ID", ErrAmbiguous, id, strings.Join(found, ", "))
}

// Trace gathers the mailbox evidence about id, reading headers only. It changes nothing.
func (r Root) Trace(id string) (Traced, error) {
	t := Traced{ID: id, Copies: []Copy{}, Receipts: []Receipt{}, Replies: []Copy{}}
	handles, err := r.handlesOnDisk()
	if err != nil {
		return t, err
	}
	t.Handles = handles
	for _, handle := range handles {
		for _, leaf := range traceLeaves {
			dir := r.box(handle, leaf)
			path := filepath.Join(dir, id+".md")
			if _, err := os.Lstat(path); err == nil {
				header, err := ReadHeader(path)
				c := Copy{Handle: handle, Leaf: leaf, Path: path, Header: header}
				if err != nil {
					c.Err = err.Error()
				}
				t.Copies = append(t.Copies, c)
			} else if !errors.Is(err, fs.ErrNotExist) {
				t.Errors = append(t.Errors, err.Error())
			}
			// Replies: any message here whose refs name id.
			if leaf == "dlq/new" || leaf == "dlq/cur" {
				continue
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				if !errors.Is(err, fs.ErrNotExist) {
					t.Errors = append(t.Errors, err.Error())
				}
				continue
			}
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || e.Name() == id+".md" {
					continue
				}
				header, err := ReadHeader(filepath.Join(dir, e.Name()))
				if err != nil {
					continue // another message's problem; drain reports it
				}
				for _, ref := range header.Refs {
					if ref == id {
						t.Replies = append(t.Replies, Copy{Handle: handle, Leaf: leaf, Path: filepath.Join(dir, e.Name()), Header: header})
						break
					}
				}
			}
		}
		path := r.receiptPath(handle, id)
		data, err := os.ReadFile(path)
		switch {
		case err == nil:
			var receipt struct {
				EmittedAt string `json:"emitted_at"`
			}
			_ = json.Unmarshal(data, &receipt)
			t.Receipts = append(t.Receipts, Receipt{Handle: handle, EmittedAt: receipt.EmittedAt, Path: path})
		case !errors.Is(err, fs.ErrNotExist):
			t.Errors = append(t.Errors, err.Error())
		}
	}
	return t, nil
}

// Unread is the header of me's unread message id, the zero Header when it cannot be read.
func (r Root) Unread(me, id string) Header {
	header, err := ReadHeader(filepath.Join(r.box(me, "inbox/new"), id+".md"))
	if err != nil {
		return Header{}
	}
	return header
}
