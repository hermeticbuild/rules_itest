package main

import (
	"errors"
	"fmt"
	"os/exec"
	"testing"

	"rules_itest/runner"
)

func TestServiceExitCode(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		want int
	}{
		{"clean exit", fmt.Errorf("//:svc %w", runner.ErrExitedCleanly), 0},
		{"clean exit with output still open", fmt.Errorf("//:svc exited with error: %w", exec.ErrWaitDelay), 0},
		{"not an exit status", fmt.Errorf("//:svc exited with error: %w", errors.New("wait failed")), 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := serviceExitCode(test.err); got != test.want {
				t.Fatalf("serviceExitCode(%q) = %d, want %d", test.err, got, test.want)
			}
		})
	}
}
