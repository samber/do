package do

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

type namedAsStringer string

func (v namedAsStringer) String() string { return string(v) }

func TestInvokeNamedAsSelectsNameAndScope(t *testing.T) {
	i := New()
	ProvideNamedValue(i, "first", namedAsStringer("root"))
	ProvideNamedValue(i, "second", namedAsStringer("second"))
	child := i.Scope("child")
	ProvideNamedValue(child, "first", namedAsStringer("child"))

	assert.Equal(t, "root", MustInvokeNamedAs[fmt.Stringer](i, "first").String())
	assert.Equal(t, "child", MustInvokeNamedAs[fmt.Stringer](child, "first").String())
	assert.Equal(t, "second", MustInvokeNamedAs[fmt.Stringer](child, "second").String())

	got, err := InvokeNamedAs[fmt.Stringer](child, "missing")
	assert.ErrorIs(t, err, ErrServiceNotFound)
	assert.Nil(t, got)
}

func TestInvokeNamedAsRejectsIncompatibleProviderBeforeCallingIt(t *testing.T) {
	i := New()
	ProvideNamedValue(i, "compatible", namedAsStringer("other"))
	called := false
	ProvideNamed(i, "wrong", func(Injector) (int, error) {
		called = true
		return 1, nil
	})
	got, err := InvokeNamedAs[fmt.Stringer](i, "wrong")
	assert.Error(t, err)
	assert.Nil(t, got)
	assert.False(t, called)
	assert.Panics(t, func() { MustInvokeNamedAs[fmt.Stringer](i, "wrong") })
	assert.False(t, called)
}

func TestInvokeNamedAsPreservesProviderErrorsAndNil(t *testing.T) {
	i := New()
	failure := errors.New("provider failed")
	ProvideNamed(i, "error", func(Injector) (namedAsStringer, error) {
		return "", failure
	})
	ProvideNamed(i, "nil", func(Injector) (fmt.Stringer, error) {
		return nil, nil
	})
	_, err := InvokeNamedAs[fmt.Stringer](i, "error")
	assert.ErrorIs(t, err, failure)
	got, err := InvokeNamedAs[fmt.Stringer](i, "nil")
	assert.NoError(t, err)
	assert.Nil(t, got)
}

func TestInvokeNamedAsSupportsAssignableTypes(t *testing.T) {
	type namedSlice []int
	i := New()
	ProvideNamedValue(i, "values", []int{1, 2})
	got, err := InvokeNamedAs[namedSlice](i, "values")
	assert.NoError(t, err)
	assert.Equal(t, namedSlice{1, 2}, got)
}
