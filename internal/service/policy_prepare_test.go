package service

import (
	"errors"
	"testing"

	"dataarchiving/internal/policycheck"
)

func TestOptionalPolicyValidatorLeavesNoPartialCache(t *testing.T) {
	preparer := NewPolicyPreparer()
	err := preparer.Prepare("nightly", "source-a", true)
	if !errors.Is(err, policycheck.ErrValidatorUnavailable) {
		t.Fatalf("optional validator returned the wrong failure: %v", err)
	}
	if cached := preparer.Cached(); len(cached) != 0 {
		t.Fatalf("failed policy preparation leaked partial cache: %#v", cached)
	}
	if err := preparer.Prepare("daily", "archive-source", false); err != nil {
		t.Fatalf("valid policy after failure was polluted: %v", err)
	}
}
