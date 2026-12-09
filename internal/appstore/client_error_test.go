package openapi

import "testing"

func TestFormatErrorMessageIncludesAppleErrors(t *testing.T) {
	response := &ErrorResponse{Errors: []ErrorResponseErrorsInner{{
		Status: "403",
		Code:   "FORBIDDEN.REQUIRED_AGREEMENTS_MISSING_OR_EXPIRED",
		Title:  "A required agreement is missing or has expired.",
		Detail: "This request requires an in-effect agreement.",
	}}}

	got := formatErrorMessage("403 Forbidden", response)
	want := "403 Forbidden: FORBIDDEN.REQUIRED_AGREEMENTS_MISSING_OR_EXPIRED: A required agreement is missing or has expired. (This request requires an in-effect agreement.)"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFormatErrorMessageWithoutErrors(t *testing.T) {
	if got := formatErrorMessage("401 Unauthorized", &ErrorResponse{}); got != "401 Unauthorized" {
		t.Fatalf("got %q", got)
	}
}
