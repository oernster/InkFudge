// Package yields is what is left of a batch once it is cooked (REQUIREMENTS.md FR-087, FR-088).
package yields

const hundred = 100

// Yield is the share left, in percent; also the mass lost, in grams.
type Yield struct{ Share, Lost float64 }

// Of is the yield of a batch by its mass before and after. It is false where more came out than went in or
// nothing went in: one of the figures needs another look.
func Of(before, after float64) (Yield, bool) {
	if before <= 0 || after > before {
		return Yield{}, false
	}
	return Yield{Share: hundred * after / before, Lost: before - after}, true
}
