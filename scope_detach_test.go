package do

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScopeShutdownDetachesChildFromParent(t *testing.T) {
	t.Parallel()

	root := New()
	child := root.Scope("child")
	assert.Len(t, root.Children(), 1)

	_ = child.Shutdown()

	assert.Empty(t, root.Children())
}

func TestScopeShutdownDetachesNestedChildFromParent(t *testing.T) {
	t.Parallel()

	root := New()
	parent := root.Scope("parent")
	child := parent.Scope("child")

	_ = child.Shutdown()

	assert.Empty(t, parent.Children())
	assert.Len(t, root.Children(), 1)
}

func TestScopeShutdownKeepsSameNamedSiblingCreatedLater(t *testing.T) {
	t.Parallel()

	root := New()
	first := root.Scope("same")
	_ = first.Shutdown()

	second := root.Scope("same")
	// A stale second shutdown of the first scope must not drop the live sibling.
	_ = first.Shutdown()

	children := root.Children()
	assert.Len(t, children, 1)
	assert.Same(t, second, children[0])
}

func TestScopeShutdownOfManyRequestScopesLeavesNoChildren(t *testing.T) {
	t.Parallel()

	root := New()
	for i := 0; i < 10_000; i++ {
		_ = root.Scope(fmt.Sprintf("request-%d", i)).Shutdown()
	}

	assert.Empty(t, root.Children())
}
