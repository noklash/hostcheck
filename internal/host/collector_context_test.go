package host

import (
	"context"
	"errors"
	"testing"
)

func TestCollectContextStopsForCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	snapshot := CollectContext(ctx, Config{})

	if snapshot.CPU != nil || snapshot.Memory != nil ||
		snapshot.Filesystem != nil || snapshot.Network != nil {
		t.Fatal("canceled collection produced subsystem observations")
	}

	if !errors.Is(snapshot.Errors[0].Err, context.Canceled) {
		t.Fatalf("collection error = %v, want context.Canceled", snapshot.Errors[0].Err)
	}
}

func TestCollectInitializesPartialErrors(t *testing.T) {
	snapshot := Collect(Config{})

	if snapshot.PartialErrors == nil {
		t.Fatal("PartialErrors is nil; callers cannot distinguish empty from uninitialized")
	}
}
