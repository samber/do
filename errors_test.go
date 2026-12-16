package do

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestShutdownReport_ErrorFormatting(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	desc := ServiceDescription{ScopeID: "sid", ScopeName: "sname", Service: "svc"}
	rep := ShutdownReport{
		Succeed:             false,
		Services:            []ServiceDescription{desc},
		Errors:              map[ServiceDescription]error{desc: assert.AnError},
		ShutdownTime:        0,
		ServiceShutdownTime: map[ServiceDescription]time.Duration{desc: time.Millisecond},
	}

	is.Len(rep.Services, 1)
	is.Len(rep.Errors, 1)
	is.Len(rep.ServiceShutdownTime, 1)
	msg := rep.Error()
	is.Contains(msg, "DI: shutdown errors:")
	is.Contains(msg, "sname > svc")
}

func TestShutdownReport_ErrorOrder(t *testing.T) {
	t.Parallel()
	report := ShutdownReport{Errors: map[ServiceDescription]error{
		{ScopeName: "worker", Service: "queue"}: assert.AnError,
		{ScopeName: "root", Service: "metrics"}: assert.AnError,
		{ScopeName: "root", Service: "cache"}:   assert.AnError,
		{ScopeName: "root", Service: "ignored"}: nil,
	}}
	want := "DI: shutdown errors:\n" +
		"  - root > cache: " + assert.AnError.Error() + "\n" +
		"  - root > metrics: " + assert.AnError.Error() + "\n" +
		"  - worker > queue: " + assert.AnError.Error()
	for i := 0; i < 32; i++ {
		if got := report.Error(); got != want {
			t.Fatalf("unexpected shutdown report:\n%s\nwant:\n%s", got, want)
		}
	}
}

func TestScope_Shutdown_ReportFields(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	i := New()

	// OK shutdowner
	ProvideNamedValue(i, "ok-svc", &lazyTestShutdownerOK{})
	// Failing shutdowner
	ProvideNamedValue(i, "ko-svc", &lazyTestShutdownerKO{})

	// Invoke both
	_, _ = InvokeNamed[*lazyTestShutdownerOK](i, "ok-svc")
	_, _ = InvokeNamed[*lazyTestShutdownerKO](i, "ko-svc")

	rep := i.Shutdown()

	is.NotNil(rep)
	is.False(rep.Succeed)
	is.Len(rep.Errors, 1)
	// Two services were shut down
	is.Len(rep.Services, 2)
	is.Len(rep.ServiceShutdownTime, 2)

	// Error should be attached to the failing service desc
	failing := ServiceDescription{ScopeID: i.self.id, ScopeName: i.self.name, Service: "ko-svc"}
	_, ok := rep.Errors[failing]
	is.True(ok)
}

func TestScope_ShutdownWithContext_ReportTimings(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	i := New()
	// Create a slow shutdowner (100ms)
	slow := newScopeTestSlowShutdowner(50 * time.Millisecond)
	ProvideNamedValue(i, "slow", slow)
	_, _ = InvokeNamed[*scopeTestSlowShutdowner](i, "slow")

	// Use a generous timeout to allow shutdown to complete
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	rep := i.ShutdownWithContext(ctx)

	is.NotNil(rep)
	is.True(rep.Succeed)
	// One service
	is.Len(rep.Services, 1)
	// Per-service timing should be recorded and > 0
	desc := ServiceDescription{ScopeID: i.self.id, ScopeName: i.self.name, Service: "slow"}
	dt, ok := rep.ServiceShutdownTime[desc]
	is.True(ok)
	is.Greater(dt, time.Duration(0))
}
