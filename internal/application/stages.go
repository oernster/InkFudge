package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/kitchen"
	"remarkablepro-common/domain/told"

	"inkfudge/internal/domain/measured"
)

// named is a stage that the books tell of: every name it goes by in them, its mark on the chart, what
// Wikipedia calls it and the sweets that are boiled to it.
type named struct {
	id, name string
	called   []string
	shape    leaves.Shape
	hue      string
	see      []told.Ref
}

// namedStages are those with a page of their own (FR-043).
var namedStages = []named{
	{"thread", "Thread", []string{"Thread", "Small thread", "Large thread"}, leaves.Up, leaves.White, []told.Ref{"technique/testing", "technique/dissolving"}},
	{"soft-ball", "Soft ball", []string{"Soft ball", "Small or soft ball", "Soft ball (centre cream)"}, leaves.Round, leaves.Yellow, []told.Ref{"sweet/chocolate-fudge", "sweet/vanilla-fudge", "sweet/fondant", "page/eight"}},
	{"firm-ball", "Firm ball", []string{"Firm ball", "Firm ball (fudge)", "Stiff ball", "Medium ball"}, leaves.Down, leaves.Green, []told.Ref{"sweet/caramel", "sweet/chocolate-fudge"}},
	{"hard-ball", "Hard ball", []string{"Hard ball", "Large or hard ball", "Hard ball (caramels)"}, leaves.Square, leaves.Orange, []told.Ref{"sweet/nougat", "sweet/divinity", "sweet/caramel"}},
	{"crack", "Crack", []string{"Crack", "Soft crack", "Small crack", "Small or light crack", "Light crack", "Brittle ball (taffies)", "Brittle crack"}, leaves.Up, leaves.White, []told.Ref{"sweet/taffy", "sweet/butterscotch"}},
	{"hard-crack", "Hard crack", []string{"Hard crack"}, leaves.Diamond, leaves.Red, []told.Ref{"sweet/toffee", "sweet/brittle", "sweet/butterscotch", "principle/glass"}},
}

// inBook is a stage as a book gives it; false for one it does not name.
func (n named) inBook(b *measured.Book) (measured.Stage, bool) {
	for _, name := range n.called {
		if s, has := b.Called(name); has {
			return s, true
		}
	}
	return measured.Stage{}, false
}

// ranged is from where to where all the books together put a stage, in °C and in the °F that some print (FR-042).
func (n named) ranged(of []*measured.Book) string {
	var celsius, printed []float64
	for _, b := range of {
		for _, name := range n.called {
			if s, has := b.Called(name); has {
				low, high := b.Celsius(s)
				celsius = append(celsius, low, high)
				if b.Fahrenheit {
					printed = append(printed, s.Low, s.High)
				}
			}
		}
	}
	return fmt.Sprintf("%s °C, printed %s °F", spanned(slices.Min(celsius), slices.Max(celsius)), spanned(slices.Min(printed), slices.Max(printed)))
}

// degrees is a span of a book in °C, with the °F of a book that prints them.
func degrees(b *measured.Book, s measured.Stage) string {
	low, high := b.Celsius(s)
	out := spanned(low, high) + " °C"
	if b.Fahrenheit {
		out += ", printed " + spanned(s.Low, s.High) + " °F"
	}
	return out
}

func spanned(low, high float64) string {
	const digits = 3
	from, to := leaves.Digits(low, digits), leaves.Digits(high, digits)
	if from == to {
		return from
	}
	return from + " to " + to
}

const oldBooks = "Seven books out of copyright, 1884 to 1920 and later. "

// charted are the stages the chart shows.
var charted = []string{"soft-ball", "hard-ball", "crack", "hard-crack"}

// shortBooks are the names of the books where there is little room.
var shortBooks = strings.NewReplacer("Library of Cookery, volume 5", "Library", "The Boston Cooking-School Cook Book", "Boston Cooking-School", ", Candy making", "", "'s Reliable Candy Teacher", "'s Candy Teacher", "'s Practical Candy Maker", "'s Candy Maker", "The Art of Home Candy Making", "Home Candy Making")

// shortYear is a book's year where there is little room.
func shortYear(y string) string {
	if first, _, long := strings.Cut(y, ";"); long {
		return first
	}
	return y
}

// stagesByBook is one row for each book on one scale (FR-042).
func (b *Book) stagesByBook(d leaves.Reckoner) leaves.Leaf {
	fahrenheit := d.At(degreesDial) == 1
	chart := func(r leaves.Room) (out []leaves.Mark) {
		const low, high, first, last, each10, foot, narrow, usual, wide = 105, 163, 110, 160, 10, 54, 480, 560, 1300
		left := float64(narrow)
		if r.W > wide {
			left = usual
		}
		base := r.H - foot
		at := func(c float64) float64 { return left + (c-low)/(high-low)*(r.W-left-30) }
		for c := first; c <= last; c += each10 {
			said := leaves.Num(float64(c)) + " °C"
			if fahrenheit {
				said = leaves.Num(kitchen.Fahrenheit(float64(c))) + " °F"
			}
			x := at(float64(c))
			out = append(out, leaves.Line(x, 0, x, base, 2, leaves.Grey), leaves.Text{Words: said, X: x, Y: base + 40, Px: 32, Least: 30, Anchor: leaves.Middle})
		}
		each := base / float64(len(b.Stages))
		for i, book := range b.Stages {
			mid := each * (float64(i) + .5)
			out = append(out, leaves.Text{Words: shortBooks.Replace(book.Book), Y: mid + 2, Px: 34, Least: 30, Looks: leaves.Bold, Room: left - 10}, leaves.Text{Words: shortYear(book.Year), Y: mid + 38, Px: 30, Looks: leaves.Slanted},
				leaves.Line(0, mid+each/2, r.W, mid+each/2, 2, leaves.Grey))
			for _, n := range namedStages {
				s, has := n.inBook(book)
				if !has || !slices.Contains(charted, n.id) {
					continue
				}
				from, to := book.Celsius(s)
				if to-from > .4 {
					out = append(out, leaves.Box(at(from), mid-16, at(to)-at(from), 32, leaves.Fill{Hue: n.hue}, 4))
				} else {
					out = append(out, leaves.Dot(at(from), mid, n.shape, n.hue, dotSize)...)
				}
			}
		}
		return out
	}
	key := leaves.Key{Across: 4}
	for _, n := range namedStages {
		if slices.Contains(charted, n.id) {
			key.Rows = append(key.Rows, leaves.Keyed{Fill: leaves.Fill{Hue: n.hue}, Words: strings.ToLower(n.name)})
		}
	}
	name := leaves.Name{Name: "Soft ball to hard crack"}
	drawing := []leaves.Block{leaves.Draw{What: chart, Low: 700, Weight: 1}, key}
	told := flat([]leaves.Block{says("Eight books, one word, many temperatures. Hard crack runs from 140 °C in one to 154 °C in another; crack from 122 to 157 °C. Soft ball stays within a few degrees. No one table is the right one.",
		"The old books print Fahrenheit; it is turned into Celsius here. A mark is one figure, a bar is a range.")}, b.pages.See("See also", "page/soft-ball", "page/hard-crack", "technique/testing", "tool/thermometer"))
	other := leaves.Button{Label: "In Fahrenheit", Act: leaves.Put(leaves.Preset{Dial: degreesDial, To: 1})}
	if fahrenheit {
		other = leaves.Button{Label: "In Celsius", Act: leaves.Put(leaves.Preset{Dial: degreesDial, To: 0})}
	}
	return leaves.Leaf{
		Title: "Stages by book", Kind: compendium.Sourced, Credit: oldBooks + wiki + ".", Middle: back(Heat),
		Wide: []leaves.Column{{Share: 1.9, Blocks: drawing}, {Share: 1, Blocks: flat([]leaves.Block{name}, told)}}, Tall: flat([]leaves.Block{name}, drawing, told),
		Foot: []leaves.Button{other, way("All stages", Heat, namesView, ""), way("The books", Heat, booksView, "")},
	}
}

// stageLink is the page of a stage.
func stageLink(id string) leaves.Link { return leaves.At(Heat, stageView, id) }

func (b *Book) stageNames() leaves.Leaf {
	l := compendium.List{Title: "The stages", Credit: oldBooks + wiki + ".", Middle: way("Stages by book", Heat, stagesView, "")}
	for _, n := range namedStages {
		many := 0
		for _, book := range b.Stages {
			if _, has := n.inBook(book); has {
				many++
			}
		}
		l.Rows = append(l.Rows, leaves.Item{Name: n.name, End: count(many, "books"), Act: leaves.To(stageLink(n.id))})
	}
	return l.Leaf(0)
}

func stageEntries() (out []leaves.Entry) {
	for _, n := range namedStages {
		out = append(out, leaves.Entry{Name: n.name, Under: "a stage of boiled sugar", Key: "stage/" + n.id, Link: stageLink(n.id)})
	}
	return out
}

// stage is what every book says of one, with what a drop does in cold water (FR-043).
func (b *Book) stage(id string, d leaves.Reckoner) (leaves.Leaf, bool) {
	i := slices.IndexFunc(namedStages, func(n named) bool { return n.id == id })
	if i < 0 {
		return leaves.Leaf{}, false
	}
	n := namedStages[i]
	rows := leaves.Items{Low: 72, Most: 110}
	for _, book := range b.Stages {
		if s, has := n.inBook(book); has {
			rows.Rows = append(rows.Rows, leaves.Item{Name: shortBooks.Replace(book.Book) + ", " + shortYear(book.Year), Under: "“" + s.Name + "”: " + degrees(book, s)})
		}
	}
	out := leaves.Leaf{
		Title: n.name, Kind: compendium.Sourced, Credit: oldBooks + wiki + ".", Middle: way("The stages", Heat, namesView, ""), Arrows: true,
		Foot: []leaves.Button{way("Stages by book", Heat, stagesView, ""), way("Recipes with a heat", Recipes, heatedView, "")},
	}
	if i > 0 {
		out.Before = leaves.To(stageLink(namedStages[i-1].id))
	}
	if i < len(namedStages)-1 {
		out.After = leaves.To(stageLink(namedStages[i+1].id))
	}
	testing := b.one(technique, "testing")
	words := testing.Words[1:]
	left := []leaves.Block{leaves.Name{Name: n.name, Under: "a stage of boiled sugar"}, bar("In the books", figure(len(rows.Rows))), rows}
	right := flat([]leaves.Block{bar("A drop in cold water", ""), leaves.Say{Words: words[0].Sentences}, bar("All the books together", ""), says("They run from " + n.ranged(b.Stages) + ". None of them is the right one.")}, b.pages.See("Boiled to it", n.see...), b.pages.See("See also", "technique/testing", "tool/thermometer", "page/height"))
	return beside(out, 1.2, left, right), true
}

// stageBooks is the books the stages are from.
func (b *Book) stageBooks() leaves.Leaf {
	l := compendium.List{Title: "The books", Credit: oldBooks + wiki + ".", Middle: way("Stages by book", Heat, stagesView, ""), Wide: 8, Tall: 8}
	for _, book := range b.Stages {
		l.Rows = append(l.Rows, leaves.Item{Name: book.Book, Under: book.Author, Line: book.Year, End: count(len(book.Rows), "stages")})
	}
	return l.Leaf(0)
}
