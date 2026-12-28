package job

import (
	"time"

	"github.com/oXpace/orai/internal/project"
)

// DefaultWait limits `orai job wait`: a wait without a limit is how one was once left
// open for 29 hours (#212).
var DefaultWait = 60 * time.Minute

// Wait returns the job as read once it has ended, or ended = false with the job as it
// is when limit passes; the job itself is never touched. The end is read from the
// record and its Orai's lock, never from the log: a job whose Orai died is interrupted,
// as Show says it.
func Wait(p *project.Project, id string, limit time.Duration) (v View, ended bool, err error) {
	if _, err := Load(p, id); err != nil {
		return View{}, false, err
	}
	deadline := time.Now().Add(limit)
	// The lock, not the status: the result is recorded before the summary task runs, and
	// the lock is let go after both.
	for held(aliveLock(p, id)) {
		left := time.Until(deadline)
		if left <= 0 {
			v, err := Show(p, id)
			return v, err == nil && Terminal(v.Status), err
		}
		time.Sleep(min(left, Poll))
	}
	v, err = Show(p, id)
	return v, err == nil, err
}
