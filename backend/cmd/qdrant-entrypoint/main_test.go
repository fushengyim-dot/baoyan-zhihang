package main

import (
	"reflect"
	"testing"
)

func TestRunWithRecoveryDisabledRunsOnce(t *testing.T) {
	calls := 0
	code := runWithRecovery([]string{"--config", "config/config.yaml"}, []string{"PATH=/bin"}, false, func() bool { return false }, func(args, env []string) int {
		calls++
		if !reflect.DeepEqual(args, []string{"--config", "config/config.yaml"}) || !reflect.DeepEqual(env, []string{"PATH=/bin"}) {
			t.Fatalf("unexpected child args/env: %v %v", args, env)
		}
		return 137
	})
	if code != 137 || calls != 1 {
		t.Fatalf("got code=%d calls=%d, want code=137 calls=1", code, calls)
	}
}

func TestRunWithRecoveryDoesNotRestartAfterInitialization(t *testing.T) {
	calls := 0
	code := runWithRecovery(nil, []string{"PATH=/bin"}, true, func() bool { return true }, func(_, _ []string) int {
		calls++
		return 137
	})
	if code != 137 || calls != 1 {
		t.Fatalf("got code=%d calls=%d, want code=137 calls=1", code, calls)
	}
}

func TestRunWithRecoveryRestartsAndSetsRecoveryMode(t *testing.T) {
	calls := 0
	code := runWithRecovery([]string{"--config", "config/config.yaml"}, []string{"PATH=/bin", recoveryModeEnv + "=old"}, true, func() bool { return false }, func(args, env []string) int {
		calls++
		if !reflect.DeepEqual(args, []string{"--config", "config/config.yaml"}) {
			t.Fatalf("unexpected args on attempt %d: %v", calls, args)
		}
		if calls == 1 {
			if reflect.DeepEqual(env, []string{"PATH=/bin", recoveryModeEnv + "=old"}) == false {
				t.Fatalf("first attempt environment changed: %v", env)
			}
			return 137
		}
		if got, want := env, []string{"PATH=/bin", recoveryModeEnv + "=" + recoveryModeNotice}; !reflect.DeepEqual(got, want) {
			t.Fatalf("recovery environment = %v, want %v", got, want)
		}
		return 0
	})
	if code != 0 || calls != 2 {
		t.Fatalf("got code=%d calls=%d, want code=0 calls=2", code, calls)
	}
}

func TestRunWithRecoveryDoesNotRestartOtherFailures(t *testing.T) {
	calls := 0
	code := runWithRecovery(nil, nil, true, func() bool { return false }, func(_, _ []string) int {
		calls++
		return 2
	})
	if code != 2 || calls != 1 {
		t.Fatalf("got code=%d calls=%d, want code=2 calls=1", code, calls)
	}
}
