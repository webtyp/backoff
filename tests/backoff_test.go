package tests

import (
	"testing"

	"webtyp.com/backoff"
	"webtyp.com/time"
)

const second = time.Second

func newPolicy(t *testing.T, first, longest time.Duration) backoff.Policy {
	t.Helper()
	p, err := backoff.New(first, longest)
	if err != nil {
		t.Fatalf("New(%d, %d): %v", first, longest, err)
	}
	return p
}

func wantDelay(t *testing.T, p backoff.Policy, failures int64, want time.Duration) {
	t.Helper()
	got, err := p.DelayAfter(failures)
	if err != nil {
		t.Fatalf("DelayAfter(%d): %v", failures, err)
	}
	if got != want {
		t.Fatalf("DelayAfter(%d) = %d, want %d", failures, got, want)
	}
}

func TestPolicy_FirstFailureWaitsFirstDelay(t *testing.T) {
	p := newPolicy(t, second, 60*second)
	wantDelay(t, p, 1, second)
}

func TestPolicy_DoublesAfterEachFailure(t *testing.T) {
	p := newPolicy(t, second, 60*second)
	wantDelay(t, p, 1, second)
	wantDelay(t, p, 2, 2*second)
	wantDelay(t, p, 3, 4*second)
	wantDelay(t, p, 4, 8*second)
	wantDelay(t, p, 5, 16*second)
	wantDelay(t, p, 6, 32*second)
}

func TestPolicy_NeverExceedsLongest(t *testing.T) {
	p := newPolicy(t, second, 60*second)
	wantDelay(t, p, 7, 60*second)
	wantDelay(t, p, 8, 60*second)
	wantDelay(t, p, 100, 60*second)
}

func TestPolicy_HugeFailureCountDoesNotOverflow(t *testing.T) {
	p := newPolicy(t, second, 60*second)
	wantDelay(t, p, 63, 60*second)
	wantDelay(t, p, 64, 60*second)
	wantDelay(t, p, 65, 60*second)
	wantDelay(t, p, 9223372036854775807, 60*second)
}

func TestPolicy_ZeroOrNegativeFailuresWaitFirstDelay(t *testing.T) {
	p := newPolicy(t, second, 60*second)
	wantDelay(t, p, 0, second)
	wantDelay(t, p, -5, second)
}

func TestPolicy_FirstEqualsLongestNeverGrows(t *testing.T) {
	p := newPolicy(t, 5*second, 5*second)
	wantDelay(t, p, 1, 5*second)
	wantDelay(t, p, 2, 5*second)
	wantDelay(t, p, 10, 5*second)
}

func TestPolicy_LongestNotMultipleOfFirst(t *testing.T) {
	p := newPolicy(t, 3*second, 10*second)
	wantDelay(t, p, 1, 3*second)
	wantDelay(t, p, 2, 6*second)
	wantDelay(t, p, 3, 10*second)
	wantDelay(t, p, 4, 10*second)
}

func TestNew_RejectsNonPositiveFirst(t *testing.T) {
	p1, err1 := backoff.New(0, 60*second)
	if err1 != backoff.ErrFirstDelayNotPositive {
		t.Fatalf("expected ErrFirstDelayNotPositive, got %v", err1)
	}
	if p1 != (backoff.Policy{}) {
		t.Fatalf("expected zero policy, got %v", p1)
	}

	p2, err2 := backoff.New(-1, 60*second)
	if err2 != backoff.ErrFirstDelayNotPositive {
		t.Fatalf("expected ErrFirstDelayNotPositive, got %v", err2)
	}
	if p2 != (backoff.Policy{}) {
		t.Fatalf("expected zero policy, got %v", p2)
	}
}

func TestNew_RejectsLongestBelowFirst(t *testing.T) {
	_, err := backoff.New(2*second, second)
	if err != backoff.ErrLongestBelowFirst {
		t.Fatalf("expected ErrLongestBelowFirst, got %v", err)
	}
}

func TestPolicy_ZeroValueIsRejected(t *testing.T) {
	p := backoff.Policy{}
	got, err := p.DelayAfter(1)
	if err != backoff.ErrPolicyNotCreated {
		t.Fatalf("expected ErrPolicyNotCreated, got %v", err)
	}
	if got != 0 {
		t.Fatalf("expected 0 delay, got %v", got)
	}
}

func TestSpreadDelayAfter_StaysBetweenHalfAndAll(t *testing.T) {
	p := newPolicy(t, second, 60*second)
	if got, _ := p.SpreadDelayAfter(3, 0); got != 2*second {
		t.Fatalf("random 0 = %d, want 2 s", got)
	}
	if got, _ := p.SpreadDelayAfter(3, 0.5); got != 3*second {
		t.Fatalf("random 0.5 = %d, want 3 s", got)
	}
	if got, _ := p.SpreadDelayAfter(3, 0.999); got >= 4*second || got < 3*second {
		t.Fatalf("random 0.999 = %d, want in [3 s, 4 s)", got)
	}
}

func TestSpreadDelayAfter_RejectsRandomOutsideRange(t *testing.T) {
	p := newPolicy(t, second, 60*second)
	for _, r := range []float64{-0.1, 1, 2} {
		if _, err := p.SpreadDelayAfter(1, r); err != backoff.ErrRandomOutsideRange {
			t.Fatalf("random %v: err = %v, want ErrRandomOutsideRange", r, err)
		}
	}
}

func TestWaitBeforeCallingServerAgain_StaysInRange(t *testing.T) {
	for f := int64(1); f <= 8; f++ {
		base := second
		for step := int64(1); step < f; step++ {
			base *= 2
			if base > 30*second {
				base = 30 * second
				break
			}
		}
		minWait := base / 2
		var first time.Duration
		allSame := true
		for i := 0; i < 50; i++ {
			got := backoff.WaitBeforeCallingServerAgain(f)
			if got < minWait || got >= base {
				t.Fatalf("failures %d: got %d, want in [%d, %d)", f, got, minWait, base)
			}
			if i == 0 {
				first = got
			} else if got != first {
				allSame = false
			}
		}
		if f == 1 && allSame {
			t.Fatalf("failures 1: all 50 waits were identical (%d), expected jitter", first)
		}
	}
}
