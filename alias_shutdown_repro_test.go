package do

import (
	"context"
	"sync/atomic"
	"testing"
)

type eagerAliasShutdownCounter struct {
	count *int32
}

func (s *eagerAliasShutdownCounter) Shutdown() {
	atomic.AddInt32(s.count, 1)
}

func TestScopeShutdownDoesNotShutdownEagerTargetTwiceThroughAlias(t *testing.T) {
	var count int32
	i := New()
	ProvideNamedValue(i, "target", &eagerAliasShutdownCounter{count: &count})
	if err := AsNamed[*eagerAliasShutdownCounter, Shutdowner](i, "target", "shutdowner"); err != nil {
		t.Fatal(err)
	}
	if _, err := InvokeNamed[Shutdowner](i, "shutdowner"); err != nil {
		t.Fatal(err)
	}
	i.Shutdown()
	if got := atomic.LoadInt32(&count); got != 1 {
		t.Fatalf("shutdown count = %d, want 1", got)
	}
}

func TestEagerShutdownCancellationDoesNotConsumeShutdownState(t *testing.T) {
	var count int32
	i := New()
	ProvideNamedValue(i, "target", &eagerAliasShutdownCounter{count: &count})
	if err := AsNamed[*eagerAliasShutdownCounter, Shutdowner](i, "target", "shutdowner"); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ShutdownNamedWithContext(ctx, i, "shutdowner"); err == nil {
		t.Fatal("shutdown with canceled context succeeded")
	}
	if err := ShutdownNamed(i, "target"); err != nil {
		t.Fatal(err)
	}
	if got := atomic.LoadInt32(&count); got != 1 {
		t.Fatalf("shutdown count = %d, want 1", got)
	}
}
