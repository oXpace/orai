package providers

import "testing"

// Which values turn Claude Code's channels off, as Claude Code 2.1.358 reads them (seen in
// a run of each with a fake model; the code.claude.com env-vars page says the same).
func TestChannelsOffBy(t *testing.T) {
	for _, tc := range []struct {
		env  []string
		want string
	}{
		{nil, ""},
		{[]string{"PATH=/bin", "TERM"}, ""},
		{[]string{"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1"}, "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC"},
		{[]string{"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=0"}, "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC"},
		{[]string{"DISABLE_TELEMETRY=0"}, "DISABLE_TELEMETRY"},
		{[]string{"DISABLE_TELEMETRY="}, ""},
		{[]string{"DO_NOT_TRACK=1"}, "DO_NOT_TRACK"},
		{[]string{"DO_NOT_TRACK=0"}, ""},
		{[]string{"CLAUDE_CODE_DISABLE_FEATURE_FLAGS=True"}, "CLAUDE_CODE_DISABLE_FEATURE_FLAGS"},
		{[]string{"CLAUDE_CODE_DISABLE_FEATURE_FLAGS=0"}, ""},
		{[]string{"DISABLE_GROWTHBOOK=1"}, "DISABLE_GROWTHBOOK"},
		{[]string{"DISABLE_TELEMETRY=1", "DISABLE_TELEMETRY="}, ""}, // the last one counts
		{[]string{"DO_NOT_TRACK=1", "DISABLE_TELEMETRY=1"}, "DISABLE_TELEMETRY, DO_NOT_TRACK"},
	} {
		if got := ChannelsOffBy(tc.env); got != tc.want {
			t.Errorf("%q: %q, want %q", tc.env, got, tc.want)
		}
	}
}
