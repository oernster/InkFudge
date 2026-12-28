// Package measured is what others measured of sugar, syrup, fudge and pans, as they printed it; also what old
// books call the stages of boiled sugar (REQUIREMENTS.md FR-040 to FR-058).
package measured

import (
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/kitchen"
)

// Line is one series of points.
type Line struct {
	Name   string
	Points [][2]float64
}

// Cooked is the fudge of one study taken to a temperature: the share of crystal its authors reckon and what
// it did under the press.
type Cooked struct {
	Celsius, Share float64
	Does           string
}

// Caramel is one cooked to a temperature: the water left in it, in percent; also how free that water is, from
// 0 to 1; 0 where that was not measured.
type Caramel struct {
	Name        string
	Water, Free float64
}

// Metal is how well one conducts heat, in watts for a metre and a kelvin.
type Metal struct {
	Name     string
	Conducts float64
}

// Sets are the measurements.
type Sets struct {
	// Dissolves is how much sugar water holds: the temperature, the grams in 100 g of water and the share of
	// the syrup in percent. Observers are those who measured it before.
	Dissolves [][3]float64
	Observers []Line
	// WithInvert is how much a water holds with invert sugar in it, by its temperature.
	WithInvert []Line
	// Rise is how far above water a syrup boils, by the grams of sugar in 100 g of water.
	Rise [][2]float64
	// Growth is how fast a crystal grows by how far the syrup is beyond full, by its temperature.
	Growth []Line
	// Inversion is how fast an acid splits sugar: the temperature, the constant of the speed and the hours in which
	// 99.99 parts of a hundred have split.
	Inversion [][3]float64
	// Fondant is the temperature it was beaten at, the mean radius of its crystals and how far that spreads,
	// in thousandths of a millimetre.
	Fondant [][3]float64
	Cooked  []Cooked
	Caramel []Caramel
	Kept    []Caramel
	Glass   []Glass
	// Milk is how much milk sugar water holds, in grams in 100 g of the solution.
	Milk   [][2]float64
	Metals []Metal
}

// Glass is where a sugar's glass softens, in °C as printed.
type Glass struct{ Name, Celsius string }

// Stage is one of a book's names for how far sugar is boiled, from Low to High, in the book's degrees.
type Stage struct {
	Name      string
	Low, High float64
}

// Book is the stages as one book gives them.
type Book struct {
	Book, Author, Year, Address string
	Fahrenheit                  bool
	Rows                        []Stage
}

// Celsius is a stage's span in °C.
func (b *Book) Celsius(s Stage) (low, high float64) {
	if !b.Fahrenheit {
		return s.Low, s.High
	}
	return kitchen.Celsius(s.Low), kitchen.Celsius(s.High)
}

// Called is a stage of the book by its name, whichever letters are large; false where the book has none.
func (b *Book) Called(name string) (Stage, bool) {
	i := slices.IndexFunc(b.Rows, func(s Stage) bool { return strings.EqualFold(s.Name, name) })
	if i < 0 {
		return Stage{}, false
	}
	return b.Rows[i], true
}

// Study is a paper or a table that figures are from, with what it is used for.
type Study struct {
	ID, Name, By string
	Year         int
	For          string
	From         cited.Source
}

// Side is a group of foods of one table that are shown side by side.
type Side struct {
	Name, Table string
	Foods       []string
}

// Made is what ingredients hold and which sweets use them.
type Made struct {
	Makeup map[string]string // the food of a table, by the ingredient
	Groups []Side
	Used   map[string][]string // the sweets whose recipes name it
	Danger cited.Words
}
