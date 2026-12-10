package intercept

import (
	"strings"
	"testing"
)

// The switch is off unless something explicitly turns it on: an unset or
// unrecognized ARTEX_AUTO_APPROVE must fall through to the saved setting.
func TestAutoApproveEnvOverride(t *testing.T) {
	cases := []struct {
		value string
		on    bool
		ok    bool
	}{
		{"", false, false},
		{"   ", false, false},
		{"maybe", false, false},
		{"1", true, true},
		{"TRUE", true, true},
		{" On ", true, true},
		{"yes", true, true},
		{"0", false, true},
		{" false ", false, true},
		{"off", false, true},
	}
	for _, c := range cases {
		on, ok := autoApproveEnvOverride(c.value)
		if on != c.on || ok != c.ok {
			t.Fatalf("autoApproveEnvOverride(%q) = (%v, %v), want (%v, %v)", c.value, on, ok, c.on, c.ok)
		}
	}
}

// An automatic approval has to stay readable in the approval history: the rule
// or model verdict is kept and the record states why nobody was asked.
func TestAutoApproveReason(t *testing.T) {
	if got := autoApproveReason(""); got != reasonAutoApprove {
		t.Fatalf("empty verdict reason = %q, want %q", got, reasonAutoApprove)
	}
	got := autoApproveReason("셸 명령 실행")
	if !strings.HasPrefix(got, "셸 명령 실행") || !strings.HasSuffix(got, reasonAutoApprove) {
		t.Fatalf("reason %q must keep the verdict and state the automatic approval", got)
	}
}
