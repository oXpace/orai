package cli

import (
	"testing"

	"github.com/oXpace/orai/internal/job"
)

func TestWaitingTextNamesWhatHoldsTheWait(t *testing.T) {
	view := func(reason string, on job.WaitingOn) job.View {
		return job.View{Record: job.Record{Status: job.Waiting, WaitingReason: reason, WaitingOn: &on}}
	}
	for _, c := range []struct {
		v    job.View
		want string
	}{
		{view(job.WaitResource, job.WaitingOn{Resource: "gradle", Job: "J1", PID: 4312, Command: "java"}), "resource gradle (job J1, pid 4312 java)"},
		{view(job.WaitLane, job.WaitingOn{Lane: "build", Job: "J2"}), "lane build (job J2)"},
		{view(job.WaitYield, job.WaitingOn{Resource: "gradle", Job: "J3"}), "yield: resource gradle is kept for job J3, which has waited longer"},
		{view(job.WaitStale, job.WaitingOn{Lane: "default", PID: 7, Command: "sleep"}), "stale: lane default, held by no running job (pid 7 sleep)"},
		{job.View{Record: job.Record{Status: job.Running}}, ""},
	} {
		if got := waitingText(c.v); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}
