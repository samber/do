package do

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type blockingHealthcheckerForPoolLockTest struct {
	started chan struct{}
	release chan struct{}
}

func (h *blockingHealthcheckerForPoolLockTest) HealthCheck() error {
	select {
	case <-h.started:
	default:
		close(h.started)
	}
	<-h.release
	return nil
}

func TestHealthCheckPoolDoesNotHoldScopeLockWhileQueueing(t *testing.T) {
	testWithTimeout(t, 5*time.Second)

	i := NewWithOpts(&InjectorOpts{HealthCheckParallelism: 1})
	defer i.Shutdown() //nolint:errcheck
	hc := &blockingHealthcheckerForPoolLockTest{started: make(chan struct{}), release: make(chan struct{})}
	ProvideValue(i, hc)
	_, err := Invoke[*blockingHealthcheckerForPoolLockTest](i)
	if err != nil {
		t.Fatal(err)
	}

	const checks = 1001 // one more than the bounded pool queue capacity
	var wg sync.WaitGroup
	wg.Add(checks + 1)
	go func() {
		defer wg.Done()
		_ = i.HealthCheck()
	}()
	select {
	case <-hc.started:
	case <-time.After(time.Second):
		t.Fatal("health check did not start")
	}
	for n := 0; n < checks; n++ {
		go func() {
			defer wg.Done()
			_ = i.HealthCheck()
		}()
	}
	// Wait for the extra sender to enter the full queue before stopping it.
	if !assert.Eventually(t, func() bool {
		i.healthCheckMu.Lock()
		defer i.healthCheckMu.Unlock()
		return len(i.healthCheckPool.jobs) == cap(i.healthCheckPool.jobs) && i.healthCheckSubmitters > 0
	}, time.Second, time.Millisecond) {
		close(hc.release)
		wg.Wait()
		return
	}

	registered := make(chan struct{})
	go func() {
		ProvideValue(i, "registration-must-not-wait-for-health-queue")
		close(registered)
	}()

	select {
	case <-registered:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("service registration blocked while health checks were queued")
	}

	i.Shutdown()
	close(hc.release)
	wg.Wait()
}

func TestNew(t *testing.T) {
	t.Parallel()
	testWithTimeout(t, 100*time.Millisecond)
	is := assert.New(t)

	i := New()
	is.NotNil(i)

	is.NotNil(i.opts.Logf)
	is.Empty(i.opts.HookBeforeRegistration)
	is.Empty(i.opts.HookAfterRegistration)
	is.Empty(i.opts.HookBeforeInvocation)
	is.Empty(i.opts.HookAfterInvocation)
	is.Empty(i.opts.HookBeforeShutdown)
	is.Empty(i.opts.HookAfterShutdown)
	is.Empty(i.opts.HealthCheckParallelism)
	is.Empty(i.opts.HealthCheckGlobalTimeout)
	is.Empty(i.opts.HealthCheckTimeout)

	is.Nil(i.healthCheckPool)
	is.NotNil(i.self)
	is.Equal("[root]", i.self.name)
	is.Equal(i.self.rootScope, i)
	is.Nil(i.self.parentScope)
}

func TestNewWithOpts(t *testing.T) {
	t.Parallel()
	testWithTimeout(t, 100*time.Millisecond)
	is := assert.New(t)

	i := NewWithOpts(&InjectorOpts{
		HookBeforeRegistration: []func(*Scope, string){},
		HookAfterRegistration:  []func(*Scope, string){},
		HookBeforeInvocation:   []func(*Scope, string){},
		HookAfterInvocation:    []func(*Scope, string, error){},
		HookBeforeShutdown:     []func(*Scope, string){},
		HookAfterShutdown:      []func(*Scope, string, error){},

		Logf: func(format string, args ...any) {},

		HealthCheckParallelism:   42,
		HealthCheckGlobalTimeout: 42 * time.Second,
		HealthCheckTimeout:       42 * time.Second,
	})
	defer i.Shutdown() //nolint: errcheck

	is.NotNil(i)

	is.NotNil(i.opts.Logf)
	is.Empty(i.opts.HookBeforeRegistration)
	is.Empty(i.opts.HookAfterRegistration)
	is.Empty(i.opts.HookBeforeInvocation)
	is.Empty(i.opts.HookAfterInvocation)
	is.Empty(i.opts.HookBeforeShutdown)
	is.Empty(i.opts.HookAfterShutdown)
	is.EqualValues(42, i.opts.HealthCheckParallelism)
	is.Equal(42*time.Second, i.opts.HealthCheckGlobalTimeout)
	is.Equal(42*time.Second, i.opts.HealthCheckTimeout)

	is.NotNil(i.healthCheckPool)
	is.NotNil(i.self)
	is.Equal("[root]", i.self.name)
	is.Equal(i.self.rootScope, i)
	is.Nil(i.self.parentScope)
}

func TestRootScope_RootScope(t *testing.T) {
	t.Parallel()
	testWithTimeout(t, 100*time.Millisecond)
	is := assert.New(t)

	i := New()
	is.Equal(i, i.RootScope())
}

func TestRootScope_Ancestors(t *testing.T) {
	t.Parallel()
	testWithTimeout(t, 100*time.Millisecond)
	is := assert.New(t)

	i := New()
	is.Empty(i.Ancestors())
}

func TestRootScope_queueServiceHealthcheck(t *testing.T) {
	testWithTimeout(t, 200*time.Millisecond)
	is := assert.New(t)

	// no timeout
	i := New()
	ProvideValue(i, &lazyTestHeathcheckerOKTimeout{foobar: "foobar"})
	ProvideValue(i, &lazyTestHeathcheckerOK{})

	err1 := i.queueServiceHealthcheck(context.Background(), i.self, NameOf[*lazyTestHeathcheckerOKTimeout]())
	err2 := i.queueServiceHealthcheck(context.Background(), i.self, NameOf[*lazyTestHeathcheckerOK]())
	is.NoError(<-err1)
	is.NoError(<-err2)

	// with 10ms individual timeout
	i = NewWithOpts(&InjectorOpts{
		HealthCheckTimeout: 10 * time.Millisecond,
	})
	ProvideValue(i, &lazyTestHeathcheckerOKTimeout{})
	ProvideValue(i, &lazyTestHeathcheckerOK{})

	err1 = i.queueServiceHealthcheck(context.Background(), i.self, NameOf[*lazyTestHeathcheckerOKTimeout]())
	err2 = i.queueServiceHealthcheck(context.Background(), i.self, NameOf[*lazyTestHeathcheckerOK]())
	is.EqualError(<-err1, "DI: health check timeout: context deadline exceeded")
	is.NoError(<-err2)

	// with 10ms global timeout
	i = NewWithOpts(&InjectorOpts{
		HealthCheckGlobalTimeout: 10 * time.Millisecond,
	})
	ProvideValue(i, &lazyTestHeathcheckerOKTimeout{})
	ProvideValue(i, &lazyTestHeathcheckerOK{})

	errAll := i.HealthCheckWithContext(context.Background())
	is.Len(errAll, 2)
	is.EqualError(errAll[NameOf[*lazyTestHeathcheckerOKTimeout]()], "DI: health check timeout: context deadline exceeded")
	is.NoError(errAll[NameOf[*lazyTestHeathcheckerOK]()])

	// with 10ms global timeout with sequential healthchecks
	i = NewWithOpts(&InjectorOpts{
		HealthCheckParallelism:   1,
		HealthCheckGlobalTimeout: 50 * time.Millisecond,
	})
	defer i.Shutdown() //nolint: errcheck

	ProvideNamedValue(i, "a", &lazyTestHeathcheckerOKTimeout{})
	ProvideNamedValue(i, "b", &lazyTestHeathcheckerOKTimeout{})
	ProvideNamedValue(i, "c", &lazyTestHeathcheckerOKTimeout{})
	ProvideNamedValue(i, "d", &lazyTestHeathcheckerOKTimeout{})
	ProvideValue(i, &lazyTestHeathcheckerOK{})

	errAll = i.HealthCheckWithContext(context.Background())
	errors := []error{}
	for _, err := range errAll {
		if err != nil {
			errors = append(errors, err)
		}
	}

	is.Len(errAll, 5)
	// i do not check the exact number of errors due to sleep randomness
	is.NotEmpty(errors)
	is.Less(len(errors), 5)
	if len(errors) == 3 {
		is.EqualError(errors[0], "DI: health check timeout: context deadline exceeded")
	}
	// because executed last
	// is.EqualError(errAll[NameOf[*lazyTestHeathcheckerOK]()], "DI: health check timeout: context deadline exceeded")
}

func TestRootScope_Clone(t *testing.T) {
	t.Parallel()
	testWithTimeout(t, 100*time.Millisecond)
	is := assert.New(t)

	opts := &InjectorOpts{
		HookBeforeRegistration: []func(*Scope, string){},
		HookAfterRegistration:  []func(*Scope, string){},
		HookBeforeInvocation:   []func(*Scope, string){},
		HookAfterInvocation:    []func(*Scope, string, error){},
		HookBeforeShutdown:     []func(*Scope, string){},
		HookAfterShutdown:      []func(*Scope, string, error){},

		Logf: func(format string, args ...any) {},

		HealthCheckParallelism:   42,
		HealthCheckGlobalTimeout: 42 * time.Second,
		HealthCheckTimeout:       42 * time.Second,
	}

	i := NewWithOpts(opts)
	clone := i.Clone()

	defer i.Shutdown()     //nolint: errcheck
	defer clone.Shutdown() //nolint: errcheck

	is.NotEqual(i.opts, clone.opts) // copy

	is.Empty(i.opts.HookBeforeRegistration)
	is.Empty(i.opts.HookAfterRegistration)
	is.Empty(i.opts.HookBeforeInvocation)
	is.Empty(i.opts.HookAfterInvocation)
	is.Empty(i.opts.HookBeforeShutdown)
	is.Empty(i.opts.HookAfterShutdown)
	is.NotNil(i.opts.Logf)
	is.NotNil(i.opts.HealthCheckParallelism)
	is.NotNil(i.opts.HealthCheckGlobalTimeout)
	is.NotNil(i.opts.HealthCheckTimeout)

	is.Empty(clone.opts.HookBeforeRegistration)
	is.Empty(clone.opts.HookAfterRegistration)
	is.Empty(clone.opts.HookBeforeInvocation)
	is.Empty(clone.opts.HookAfterInvocation)
	is.Empty(clone.opts.HookBeforeShutdown)
	is.Empty(clone.opts.HookAfterShutdown)
	is.NotNil(clone.opts.Logf)
	is.NotNil(clone.opts.HealthCheckParallelism)
	is.NotNil(clone.opts.HealthCheckGlobalTimeout)
	is.NotNil(clone.opts.HealthCheckTimeout)

	is.EqualValues(42, clone.opts.HealthCheckParallelism)
	is.Equal(42*time.Second, clone.opts.HealthCheckGlobalTimeout)
	is.Equal(42*time.Second, clone.opts.HealthCheckTimeout)
	is.Equal(i.opts.HealthCheckParallelism, clone.opts.HealthCheckParallelism)
	is.Equal(i.opts.HealthCheckGlobalTimeout, clone.opts.HealthCheckGlobalTimeout)
	is.Equal(i.opts.HealthCheckTimeout, clone.opts.HealthCheckTimeout)
}

func TestRootScope_CloneWithOpts(t *testing.T) {
	t.Parallel()
	testWithTimeout(t, 100*time.Millisecond)
	is := assert.New(t)

	i := New()
	clone := i.CloneWithOpts(&InjectorOpts{
		HookBeforeRegistration: []func(*Scope, string){},
		HookAfterRegistration:  []func(*Scope, string){},
		HookBeforeInvocation:   []func(*Scope, string){},
		HookAfterInvocation:    []func(*Scope, string, error){},
		HookBeforeShutdown:     []func(*Scope, string){},
		HookAfterShutdown:      []func(*Scope, string, error){},

		Logf: func(format string, args ...any) {},

		HealthCheckParallelism:   42,
		HealthCheckGlobalTimeout: 42 * time.Second,
		HealthCheckTimeout:       42 * time.Second,
	})

	defer i.Shutdown()     //nolint: errcheck
	defer clone.Shutdown() //nolint: errcheck

	is.Empty(i.opts.HookBeforeRegistration)
	is.Empty(i.opts.HookAfterRegistration)
	is.Empty(i.opts.HookBeforeInvocation)
	is.Empty(i.opts.HookAfterInvocation)
	is.Empty(i.opts.HookBeforeShutdown)
	is.Empty(i.opts.HookAfterShutdown)
	is.NotNil(i.opts.Logf)
	is.Empty(i.opts.HealthCheckParallelism)
	is.Empty(i.opts.HealthCheckGlobalTimeout)
	is.Empty(i.opts.HealthCheckTimeout)

	is.Empty(clone.opts.HookBeforeRegistration)
	is.Empty(clone.opts.HookAfterRegistration)
	is.Empty(clone.opts.HookBeforeInvocation)
	is.Empty(clone.opts.HookAfterInvocation)
	is.Empty(clone.opts.HookBeforeShutdown)
	is.Empty(clone.opts.HookAfterShutdown)
	is.NotNil(clone.opts.Logf)
	is.Equal(uint(42), clone.opts.HealthCheckParallelism)
	is.Equal(42*time.Second, clone.opts.HealthCheckGlobalTimeout)
	is.Equal(42*time.Second, clone.opts.HealthCheckTimeout)

	// scope must be added only to initial scope
	i.Scope("foobar")
	is.Len(i.Children(), 1)
	is.Empty(clone.Children())

	is.Nil(i.healthCheckPool)
	is.NotNil(clone.healthCheckPool)
}

func TestRootScope_ShutdownOnSignals(t *testing.T) {
	t.Parallel()
	testWithTimeout(t, 100*time.Millisecond)
	// Note: This test cannot be fully automated because it waits for OS signals (SIGINT, SIGTERM)
	// which require user input or external process termination. In a real scenario, this method
	// would block until the application receives a termination signal from the OS.
}

func TestRootScope_ShutdownOnSignalsWithContext(t *testing.T) {
	t.Parallel()
	testWithTimeout(t, 100*time.Millisecond)
	// Note: This test cannot be fully automated because it waits for OS signals (SIGINT, SIGTERM)
	// which require user input or external process termination. In a real scenario, this method
	// would block until the application receives a termination signal from the OS or the context
	// is canceled.
}
