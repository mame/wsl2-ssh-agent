package main

import (
	"reflect"
	"testing"
	"time"
)

func TestPowershellWaitTimesDefault(t *testing.T) {
	defaults := []time.Duration{3 * time.Second, 6 * time.Second, 10 * time.Second}

	got := powershellWaitTimes(defaults, 0)
	if !reflect.DeepEqual(got, defaults) {
		t.Errorf("without a timeout, got %v, want the defaults %v", got, defaults)
	}
}

func TestPowershellWaitTimesTimeout(t *testing.T) {
	defaults := []time.Duration{3 * time.Second, 6 * time.Second, 10 * time.Second}

	got := powershellWaitTimes(defaults, 30*time.Second)
	want := []time.Duration{30 * time.Second, 30 * time.Second, 30 * time.Second}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("with -powershell-timeout 30s, got %v, want %v", got, want)
	}
	if defaults[0] != 3*time.Second {
		t.Errorf("the defaults were modified: %v", defaults)
	}
}
