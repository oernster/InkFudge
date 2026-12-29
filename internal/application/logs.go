package application

import (
	"fmt"
	"slices"
	"strconv"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/record"

	"inkfudge/internal/domain/measured"
)

// logBook is which book's stages stand beside a log, by its place among the books; firstBook is the one at the
// first start.
const (
	logBook   = "mine.stages"
	firstBook = "Candy-Making at Home"
)

func (b *Book) mineRack(r dials.Rack) {
	first := slices.IndexFunc(b.Stages, func(s *measured.Book) bool { return s.Book == firstBook })
	r[logBook] = dials.Dial{First: first, Most: len(b.Stages) - 1, Per: 1, Taps: [][2]int{{len(b.Stages), 1}}}
}

// stagesChosen is the dial of the books with what it brings: the book, its bands and their key.
func (b *Book) stagesChosen(d leaves.Reckoner) (of *measured.Book, dial leaves.Settings, bands []band, key leaves.Key) {
	of = b.Stages[d.At(logBook)]
	set := d.Setting(logBook, "Stages from", func(float64) string { return shortBooks.Replace(of.Book) })
	set.Limits = fmt.Sprintf("%s; %d books to choose from", shortYear(of.Year), len(b.Stages))
	bands, key = bandsOf(of), leaves.Key{Across: 1}
	for _, s := range bands {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: s.fill, Words: s.name + ", " + spanned(s.low, s.high) + celsius})
	}
	return of, leaves.Settings{Rows: [][]leaves.Setting{{set}}}, bands, key
}

// logLeaf is a page of a batch's log, whose way back is to the batch.
func (b *Book) logLeaf(e record.Entry, title string, of *measured.Book, foot ...leaves.Button) leaves.Leaf {
	out := b.diary.Of(e, title, foot...)
	out.Arrows, out.Before, out.After = false, leaves.Act{}, leaves.Act{}
	out.Middle = b.goes("Batch", batchView, e.No, "")
	out.Credit = b.diary.Called(e) + ". Stages: " + of.Author + ", " + shortYear(of.Year) + ", out of copyright, turned into Celsius."
	if !of.Fahrenheit {
		out.Credit = b.diary.Called(e) + ". Stages: " + wiki + "."
	}
	return out
}

const oneDown = "Write one down"

// joins says what the marks and the line of a log's chart are.
func joins(log []record.Reading) leaves.Say {
	if len(log) > dotsMost {
		return says("The line joins what was written down.")
	}
	return says("The dots are what you wrote; the line only joins them.")
}

// log is the page of a batch's temperatures (FR-093).
func (b *Book) log(e record.Entry, from int, d leaves.Reckoner) leaves.Leaf {
	const each, column, low, most, wide, tall, ratio = 12, 6, 48, 76, 700, 640, 2
	of, dial, bands, key := b.stagesChosen(d)
	foot := []leaves.Button{b.goes(oneDown, readingView, e.No, "")}
	if len(e.Log) > 1 {
		foot = append(foot, b.goes("Closer to the end", closeView, e.No, ""))
	}
	out := b.logLeaf(e, "Its log", of, append(foot, leaves.Button{Label: "From a file", Act: b.looks(e, "")})...)
	if len(e.Log) == 0 {
		out.Credit = b.diary.Ours()
		return diary.Both(out, leaves.Name{Name: "Nothing written down yet"}, says("Write down a minute and its temperature, one after another. They are drawn here beside the stages of a book of your choice."),
			says("A thermometer that keeps a log of its own can hand it over as a file. "+unitsWanted), diary.Loud(syrupBurns))
	}
	part := leaves.PartOf(len(e.Log), each, from)
	rows := func(from, to int) []leaves.Block { return []leaves.Block{b.readings(e, from, to, low, most)} }
	chart := leaves.Draw{What: whole(alone(e.Log), bands), Low: wide, Weight: 1}
	out.Listing = leaves.Listing{Rows: len(e.Log), Wide: each, Tall: each}
	out.Wide = []leaves.Column{{Share: ratio, Blocks: []leaves.Block{chart, joins(e.Log)}}, {Share: 1, Blocks: append([]leaves.Block{dial, key}, rows(part.From, part.To)...)}}
	middle := min(part.To, part.From+column)
	two := leaves.Split{Parts: []leaves.Column{{Share: 1, Blocks: rows(part.From, middle)}}}
	if part.To > middle {
		two.Parts = append(two.Parts, leaves.Column{Share: 1, Blocks: rows(middle, part.To)})
	}
	chart.Low = tall
	out.Tall = []leaves.Block{dial, chart, key, joins(e.Log), two}
	return out
}

// readings are some of a log as a table; a tap on one puts it right.
func (b *Book) readings(e record.Entry, from, to, low, most int) leaves.Table {
	out := leaves.Table{Heads: []string{"Minute", "°C"}, Shares: []float64{1, 1}, Low: low, Most: most}
	for i := from; i < to; i++ {
		out.Rows = append(out.Rows, []string{leaves.Num(e.Log[i].Minute), leaves.Num(e.Log[i].Celsius)})
		out.Acts = append(out.Acts, leaves.To(b.diary.Link(readingView, e.No, strconv.Itoa(i))))
	}
	return out
}

// closer is the end of the boil (FR-093).
func (b *Book) closer(e record.Entry, d leaves.Reckoner) (leaves.Leaf, bool) {
	const wide, tall, ratio = 760, 700, 2
	if len(e.Log) == 0 {
		return leaves.Leaf{}, false
	}
	of, dial, bands, key := b.stagesChosen(d)
	at, words := hottest(e.Log).Celsius, "The hottest you wrote down is "
	if end, known := record.Known(e.Facts[endPoint]); known {
		at, words = end, "It was taken off the heat at "
	}
	where, id := within(of, at)
	see := leaves.See{Title: "See also", Ways: []leaves.Button{way("Stages by book", Heat, stagesView, "")}}
	if id != "" {
		see.Ways = append(see.Ways, way(theStage(id).name, Heat, stageView, id))
	}
	told := []leaves.Block{says(words + leaves.Num(at) + celsius + ", " + where + "."), says("Books disagree on every stage. Choose another and the bands move."), see}
	chart := leaves.Draw{What: ending(e.Log, bands), Low: wide, Weight: 1}
	out := b.logLeaf(e, "The end of the boil", of, b.goes("The whole log", logView, e.No, ""), b.goes(oneDown, readingView, e.No, ""))
	out.Wide = []leaves.Column{{Share: ratio, Blocks: []leaves.Block{chart, joins(e.Log)}}, {Share: 1, Blocks: append([]leaves.Block{dial, key}, told...)}}
	chart.Low = tall
	out.Tall = append([]leaves.Block{dial, chart, key, joins(e.Log)}, told...)
	return out, true
}
