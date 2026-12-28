package measured

import (
	"math"
	"testing"
)

// FR-042: a book's degrees are turned into those of Celsius, those of today are left.
func TestBook(t *testing.T) {
	t.Parallel()
	const near = 1e-9
	old := &Book{Fahrenheit: true, Rows: []Stage{{Name: "Soft ball", Low: 239, High: 248}}}
	s, has := old.Called("soft Ball")
	if low, high := old.Celsius(s); !has || math.Abs(low-115) > near || math.Abs(high-120) > near {
		t.Errorf("it is %v to %v, %v", low, high, has)
	}
	if low, high := (&Book{}).Celsius(Stage{Low: 112, High: 116}); low != 112 || high != 116 {
		t.Errorf("it is %v to %v", low, high)
	}
	if _, has := old.Called("crack"); has {
		t.Error("it has a stage it does not name")
	}
}
