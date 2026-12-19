package do

import "testing"

type nilAsHealthchecker interface {
	HealthCheck() error
}

func TestInvokeAsReturnsZeroForNilInterface(t *testing.T) {
	i := New()
	Provide(i, func(Injector) (Healthchecker, error) { return nil, nil })
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("InvokeAs panicked: %v", r)
		}
	}()
	got, err := InvokeAs[nilAsHealthchecker](i)
	if err != nil || got != nil {
		t.Fatalf("got %v, %v", got, err)
	}
}
