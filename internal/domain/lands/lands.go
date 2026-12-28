// Package lands is the countries of InkFudge: their traditions, what happened there and how much cane and beet
// they harvest (REQUIREMENTS.md FR-022 to FR-026).
package lands

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/harvests"
)

// Crop is a plant that sugar is made of.
type Crop int

// The crops.
const (
	Cane Crop = iota
	Beet
)

// Dot is a place inside a country that its map names.
type Dot struct {
	Name     string
	Lat, Lon float64
}

// World is the code of FAO's own row for all of it.
const World = "World"

// Land is one country. Code is its two letters, empty for one that the map does not draw by itself, such as
// one that is no more.
type Land struct {
	Code, Name string
	Cane, Beet *harvests.Series
	Traditions []string
	Moments    []string
	Places     []Dot
	// Within is the code of the country that this one is a part of; Frame is the west, south, east and north
	// of its map in degrees; both are empty for a country of its own.
	Within string
	Frame  []float64
}

// ID is what a page of it is known by.
func (l *Land) ID() string {
	if l.Code == "" {
		return l.Name
	}
	return l.Code
}

// Of are its harvests of a crop; nil where none is held.
func (l *Land) Of(c Crop) *harvests.Series {
	if c == Beet {
		return l.Beet
	}
	return l.Cane
}

// In is its harvest of a crop in a year, in tonnes; false where it is not known.
func (l *Land) In(c Crop, year int) (harvests.Figure, bool) {
	if of := l.Of(c); of != nil {
		return of.In(year)
	}
	return harvests.Figure{}, false
}

// List is all of them. First and Last are the years the harvests go from and to.
type List struct {
	all         []*Land
	by          map[string]*Land
	world       *Land
	First, Last int
}

// New is the list of some countries.
func New(all []*Land) *List {
	l := &List{by: map[string]*Land{}}
	for _, of := range all {
		if of.Code == World {
			l.world = of
			l.span(of.Cane, of.Beet)
			continue
		}
		l.all = append(l.all, of)
		l.by[of.ID()] = of
	}
	return l
}

// span takes the years of the world's own series.
func (l *List) span(of ...*harvests.Series) {
	for _, s := range of {
		if s != nil && len(s.Years) > 0 {
			l.First, l.Last = s.Years[0], s.Years[len(s.Years)-1]
		}
	}
}

// All are the countries by their names.
func (l *List) All() []*Land { return l.all }

// World is FAO's own row for all of them; nil where it is not held.
func (l *List) World() *Land { return l.world }

// One is a country by its ID; nil where there is none.
func (l *List) One(id string) *Land { return l.by[id] }

// Parts are those within a country.
func (l *List) Parts(code string) (out []*Land) {
	for _, of := range l.all {
		if of.Within != "" && of.Within == code {
			out = append(out, of)
		}
	}
	return out
}

// With are the countries that hold a tradition, by their names; a part of one is not counted again.
func (l *List) With() (out []*Land) {
	for _, of := range l.all {
		if len(of.Traditions) > 0 && of.Within == "" {
			out = append(out, of)
		}
	}
	return out
}

// Holding are those that hold one tradition.
func (l *List) Holding(tradition string) (out []*Land) {
	for _, of := range l.With() {
		if slices.Contains(of.Traditions, tradition) {
			out = append(out, of)
		}
	}
	return out
}

// Harvest is that of one country.
type Harvest struct {
	Land *Land
	harvests.Figure
}

// Harvests are those of a crop in a year, the greatest first; one of none is left out, as is one not known.
func (l *List) Harvests(c Crop, year int) (out []Harvest) {
	for _, of := range l.all {
		if f, known := of.In(c, year); known && f.Value > 0 {
			out = append(out, Harvest{Land: of, Figure: f})
		}
	}
	slices.SortStableFunc(out, func(a, b Harvest) int { return cmp.Compare(b.Value, a.Value) })
	return out
}

// Steps are the least harvest of each of the map's five steps, in tonnes.
var Steps = []float64{0, 1e5, 1e6, 1e7, 1e8}

// Step is that of a harvest, from 0.
func Step(tonnes float64) int {
	i := len(Steps) - 1
	for i > 0 && tonnes < Steps[i] {
		i--
	}
	return i
}
