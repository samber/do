package do

import (
	"strings"
	"testing"
)

type invalidInvokeStructOutput interface {
	Run()
}

func TestInvokeStructReturnsErrorForInterfaceOutput(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("InvokeStruct panicked: %v", r)
		}
	}()
	_, err := InvokeStruct[invalidInvokeStructOutput](New())
	if err == nil || !strings.Contains(err.Error(), "must be a struct or a pointer to a struct") {
		t.Fatalf("unexpected error: %v", err)
	}
}
