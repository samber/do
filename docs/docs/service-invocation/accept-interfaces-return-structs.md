---
title: Interface binding
description: Bind and invoke Go interfaces with samber/do using implicit aliasing (do.InvokeAs) or explicit binding (do.As), following "accept interfaces, return structs".
sidebar_position: 2
---

# Interface binding

Interface binding in `samber/do` lets you register a concrete struct and invoke it through an interface it implements, either implicitly (`do.InvokeAs`) or explicitly (`do.As`). You have probably already heard the Go proverb "Accept interfaces, return structs". The basic idea is to let the consumer define the interfaces it uses while the producer returns concrete types.

This library offers a great API for assembling a large number of modules with loose coupling and a clear separation of concerns.

Aliases must be Go interfaces. It can be declared explicitly on injection using `do.As()`, or invoked implicitly using `do.InvokeAs()`.

1. **Implicit alias invocation**:
   - provide struct, invoke interface
   - `do.InvokeAs()`
2. **Explicit alias injection**:
   - provide struct, bind interface, invoke interface
   - `do.As()`

## Implicit invocation (preferred) {#implicit-invocation-preferred}

These methods are available for implicit invocation:

- `do.InvokeAs`
- `do.MustInvokeAs`
- `do.InvokeNamedAs`
- `do.MustInvokeNamedAs`

Implicit aliasing is recommended for production.

```go
type Metric interface {
    Inc()
}

type RequestPerSecond struct {
    counter int
}

func (r *RequestPerSecond) Inc() {
    r.counter++
}

i := do.New()

// inject the struct
do.Provide(i, func(i do.Injector) (*RequestPerSecond, error) {
    return &RequestPerSecond{}, nil
})

// invoke using the Metric interface
metric := do.MustInvokeAs[Metric](injector)
metric.Inc()    // <- r.counter will be incremented
```

**Play: https://go.dev/play/p/29gb2TJG4m5**

:::info

Without a name, the first matching service in the scope tree is returned.

:::

:::warning

Invoking an implicit alias with a very simple interface signature might lead to loading the wrong service.

Eg: `fmt.Stringer` might match dozens of services in a container.

:::

### Select an implementation by name

If several registered services implement the same interface, use
`do.InvokeNamedAs[T](i, name)` to select the one named in configuration. It
matches the name before checking the service type and does not fall back to
another registration.

```go
do.ProvideNamedValue(i, "requests", &RequestPerSecond{})
do.ProvideNamedValue(i, "errors", &RequestPerSecond{})

metric := do.MustInvokeNamedAs[Metric](i, "errors")
metric.Inc()
```

### InvokeStruct and implicit aliasing {#invokestruct-and-implicit-aliasing}

When using `do.InvokeStruct`, if a field is tagged with an empty tag (eg: `` `do:""` ``) and the inferred name does not match a registered service, the injector will fall back to the first registered service that is assignable to the field type, equivalent to `do.InvokeAs[T]` resolution. Prefer explicit names when multiple assignable services exist.

## Explicit injection {#explicit-injection}

Explicit injection will be used in rare cases when you need to adapt to legacy code or change the catalog of services at runtime.

If you rely a lot on `do.Scope`, explicit injection might be used to define custom aliases in the scope tree branches.

4 methods are available for explicit aliasing:

- `do.As`
- `do.MustAs`
- `do.AsNamed`
- `do.MustAsNamed`

```go
type Metric interface {
    Inc()
}

type RequestPerSecond struct {
    counter int
}

func (r *RequestPerSecond) Inc() {
    r.counter++
}

i := do.New()

// inject the struct
do.Provide(i, func(i do.Injector) (*RequestPerSecond, error) {
    return &RequestPerSecond{}, nil
})

// explicit aliasing
err := do.As[*RequestPerSecond, Metric](injector)
if err != nil {
    // ...
}

// invoke using the explicit alias
metric := do.MustInvoke[Metric](injector)
metric.Inc()    // <- r.counter will be incremented
```

**Play: https://go.dev/play/p/_wGjnRJfwV8**

:::danger

Explicit aliasing can lead to brittle designs and should be used very carefully. You've been warned. 😁

:::
