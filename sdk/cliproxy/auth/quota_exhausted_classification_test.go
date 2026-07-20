package auth

import (
	"net/http"
	"testing"
	"time"
)

// The Claude account-quota 429 body must be classified as a deterministic
// quota wall (long cooldown, distinct reason, no retry burn), while a plain
// "Rate limited" 429 keeps the transient backoff-ladder behavior.
func TestQuotaExhausted429DistinctFromTransient429(t *testing.T) {
	now := time.Now()

	quotaErr := &Error{Message: "This request would exceed your account's rate limit. Please try again later.", HTTPStatus: http.StatusTooManyRequests}
	transientErr := &Error{Message: "Rate limited", HTTPStatus: http.StatusTooManyRequests}

	if !isQuotaExhaustedResultError(quotaErr) {
		t.Fatal("quota-exhaustion body not classified as quota-exhausted")
	}
	if isQuotaExhaustedResultError(transientErr) {
		t.Fatal("transient 429 wrongly classified as quota-exhausted")
	}

	quotaAuth := &Auth{}
	applyAuthFailureState(quotaAuth, quotaErr, nil, now, false)
	if quotaAuth.Quota.Reason != "quota_exhausted" {
		t.Fatalf("quota wall reason = %q, want quota_exhausted", quotaAuth.Quota.Reason)
	}
	if wait := quotaAuth.NextRetryAfter.Sub(now); wait < quotaExhaustedCooldown {
		t.Fatalf("quota wall cooldown = %v, want >= %v (must not use the 1s backoff ladder)", wait, quotaExhaustedCooldown)
	}

	transientAuth := &Auth{}
	applyAuthFailureState(transientAuth, transientErr, nil, now, false)
	if transientAuth.Quota.Reason != "quota" {
		t.Fatalf("transient reason = %q, want quota (ladder path)", transientAuth.Quota.Reason)
	}
	if wait := transientAuth.NextRetryAfter.Sub(now); wait >= quotaExhaustedCooldown {
		t.Fatalf("transient cooldown = %v, should be short ladder step, not the quota wall cooldown", wait)
	}

	// In-request retry gate: a quota-wall error must not earn a retry wait.
	if isQuotaExhaustedError(error(quotaErr)) != true {
		t.Fatal("isQuotaExhaustedError should match the quota body via the error interface")
	}
	if isQuotaExhaustedError(error(transientErr)) {
		t.Fatal("isQuotaExhaustedError must not match a transient 429")
	}
}
