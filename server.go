package backoff

import (
	"webtyp.com/crypto/rand"
	"webtyp.com/time"
)

const (
	firstWaitForServer   = time.Second
	longestWaitForServer = 30 * time.Second
	middleOfRange        = 0.5 // used only if the platform gives no random bytes
)

// WaitBeforeCallingServerAgain is how long a browser waits, after failures failed attempts, before calling the
// app's server again: 1 s doubling up to 30 s, spread at random between half and all of it so that every tab
// that lost the server at the same moment does not come back at the same moment. sse and rpc use it; there is
// no other retry policy towards the server and none can be configured.
//
// Example: wait := backoff.WaitBeforeCallingServerAgain(3) // between 2 s and 4 s
func WaitBeforeCallingServerAgain(failures int64) time.Duration {
	policy := Policy{first: firstWaitForServer, longest: longestWaitForServer}
	wait, _ := policy.SpreadDelayAfter(failures, randomFraction()) // valid constants and a fraction in [0, 1): no error
	return wait
}

// randomFraction answers a random number in [0, 1).
func randomFraction() float64 {
	var b [2]byte
	if rand.Read(b[:]) != nil {
		return middleOfRange
	}
	return float64(uint16(b[0])<<8|uint16(b[1])) / 65536
}
