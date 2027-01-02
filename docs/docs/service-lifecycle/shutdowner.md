---
title: Services shutdown
description: Graceful service shutdown
sidebar_position: 2
---

# Graceful service shutdown

If your service maintains state such as a connection pool, a buffer, etc., you might want to close or flush it gracefully when the application exits.

Calling `injector.Shutdown()` shuts down child scopes first. Within each scope, services shut down before their dependencies. Services that are independent of one another can shut down in parallel.

Use `do.Shutdown[T](injector)` or `do.ShutdownNamed(injector, name)` to stop a single service.

## Trigger shutdown {#trigger-shutdown}

A shutdown can be triggered on a root scope:

```go
// on demand
injector.Shutdown() *do.ShutdownReport
injector.ShutdownWithContext(context.Context) *do.ShutdownReport

// on signal (helper methods on the root scope)
injector.ShutdownOnSignals(...os.Signal) (os.Signal, *do.ShutdownReport)
injector.ShutdownOnSignalsWithContext(context.Context, ...os.Signal) (os.Signal, *do.ShutdownReport)
```

...on a single service:

```go
// returns error on failure
do.Shutdown[T any](do.Injector) error
do.ShutdownWithContext[T any](context.Context, do.Injector) error
do.ShutdownNamed(do.Injector, string) error
do.ShutdownNamedWithContext(context.Context, do.Injector, string) error

// panics on failure
do.MustShutdown[T any](do.Injector)
do.MustShutdownWithContext[T any](context.Context, do.Injector)
do.MustShutdownNamed(do.Injector, string)
do.MustShutdownNamedWithContext(context.Context, do.Injector, string)
```

:::info

If no signal is passed to `injector.ShutdownOnSignals(...)`, both `syscall.SIGTERM` and `os.Interrupt` are handled by default.

:::

## Shutdowner interfaces {#shutdowner-interfaces}

Your service can implement one of the following signatures:

```go
type Shutdowner interface {
	Shutdown()
}

type ShutdownerWithError interface {
	Shutdown() error
}

type ShutdownerWithContext interface {
	Shutdown(context.Context)
}

type ShutdownerWithContextAndError interface {
	Shutdown(context.Context) error
}
```

### Example {#example}

The worker writes a final message when it stops. Its logger must stay open until then so it can flush the message to standard output.

```go
package main

import (
	"bufio"
	"context"
	"log"
	"os"
	"time"

	"github.com/samber/do/v2"
)

type Logger struct{ *bufio.Writer }

func (l *Logger) Shutdown() error { return l.Flush() }

type Worker struct{ logger *Logger }

func (w *Worker) Shutdown(context.Context) error {
	_, err := w.logger.WriteString("worker stopped\n")
	return err
}

func main() {
	root := do.New()
	do.ProvideValue(root, &Logger{bufio.NewWriter(os.Stdout)})
	do.Provide(root, func(i do.Injector) (*Worker, error) {
		logger, err := do.Invoke[*Logger](i)
		if err != nil {
			return nil, err
		}
		return &Worker{logger: logger}, nil
	})
	do.MustInvoke[*Worker](root)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if report := root.ShutdownWithContext(ctx); !report.Succeed {
		log.Print(report)
	}
}
```

The call to `do.Invoke[*Logger](i)` uses the injector passed to the provider. This records the dependency from `Worker` to `Logger`. Calling `do.Invoke[*Logger](root)` inside the provider would still find the logger, but the two services could shut down concurrently.

To check which dependencies were recorded, inspect the [dependency tree](../troubleshooting/service-dependencies.md) with `do.ExplainService[*Worker](root)` before shutdown.

For a database example, see the [Go Playground](https://go.dev/play/p/nkiBBYow2d5).
