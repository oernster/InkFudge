package application_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"

	"inkfudge/internal/application"
	"inkfudge/internal/domain/measured"
	"inkfudge/testkit"
)

// figures taps figures into one of the two boxes of a temperature.
func figures(r *leafkit.Reader, box int, of string) *leafkit.Reader {
	r.Helper()
	leaf := func() (boxes []leaves.Typed, pad leaves.Pad) {
		for _, b := range r.Leaf().Tall {
			switch b := b.(type) {
			case leaves.Split:
				for _, part := range b.Parts {
					boxes = append(boxes, part.Blocks[1].(leaves.Typed))
				}
			case leaves.Pad:
				pad = b
			}
		}
		return boxes, pad
	}
	boxes, _ := leaf()
	r.Do(boxes[box].Act)
	for range 9 {
		_, pad := leaf()
		r.Do(pad.Deletes)
	}
	for _, c := range of {
		_, pad := leaf()
		r.Do(pad.Types(string(c)))
	}
	return r
}

// long is a batch with a reading a minute.
func long(no, rows int) record.Entry {
	e := batch(no, "Fudge, "+strconv.Itoa(rows)+" rows")
	for i := range rows {
		e.Log = append(e.Log, record.Reading{Minute: float64(i), Celsius: 20 + float64(i%100)})
	}
	return e
}

// red is how many marks of the chart of a page are red, which only the dots of a log are.
func red(t *testing.T, of leaves.Leaf) (dots int) {
	t.Helper()
	for _, b := range of.Tall {
		d, is := b.(leaves.Draw)
		if !is {
			continue
		}
		for _, m := range d.What(leafkit.Room(1000, 700)) {
			if slices.Contains(leafkit.Of(m).Words, leaves.Red) {
				dots++
			}
		}
		return dots
	}
	t.Fatal("there is no chart")
	return 0
}

// FR-093: a minute and a temperature are kept in the order of time, each as it was written; the chart has a dot for each.
func TestATemperatureIsWrittenDown(t *testing.T) {
	t.Parallel()
	m := testkit.Over(batch(1, "Fudge"))
	r := on(reads(t, m), mine("batch", 1, "")).Tap("Its log").Sees("Nothing written down yet", "Hot syrup burns badly").Misses("Closer to the end").Tap("Write one down")
	if r.Misses("The last"); r.Offers("Write it down") {
		t.Error("nothing is offered to be written down")
	}
	figures(figures(r, 0, "4"), 1, "70").Tap("Write it down").Sees("The last one")
	figures(figures(r, 0, "0"), 1, "20.5").Tap("Write it down").Sees("The last two")
	if got := kept(t, m, 1).Log; !slices.Equal(got, []record.Reading{{Minute: 0, Celsius: 20.5}, {Minute: 4, Celsius: 70}}) {
		t.Errorf("kept is %v", got)
	}
	if figures(figures(r, 0, "5"), 1, "900"); r.Offers("Write it down") {
		t.Error("900 °C may be written down")
	}
	r.Tap("Leave it").Sees("20.5", "70", "The dots are what you wrote")
	if n := red(t, r.Leaf()); n != 2 {
		t.Errorf("the chart has %d dots", n)
	}
}

// FR-093: a reading is put right or taken out.
func TestATemperatureIsPutRight(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()...)
	r := on(reads(t, m), mine("log", thirdGo, "")).Tap("20").Sees("114.5").Misses("The last")
	figures(r, 1, "115").Tap("Write it down").Sees("Its log", "115").Tap("20", "Take it out")
	log := kept(t, m, thirdGo).Log
	if len(log) != 10 || slices.ContainsFunc(log, func(r record.Reading) bool { return r.Minute == 20 }) {
		t.Errorf("kept is %v", log)
	}
	if on(r, mine("reading", thirdGo, "99")).Offers("Take it out") {
		t.Error("a reading that is not there can be taken out")
	}
}

// FR-093: a temperature in °F is kept in °C; what a boil cannot have is not taken.
func TestATemperatureInFahrenheit(t *testing.T) {
	t.Parallel()
	m := testkit.Over(batch(1, "Fudge"))
	r := on(reads(t, m), mine("reading", 1, ""))
	fahrenheit := leafkit.Of(r.Leaf()).Ways["In Fahrenheit"].Sets
	r.Set = m.Rack().With(nil, fahrenheit[0].Dial, fahrenheit[0].To)
	r.Sees("°F")
	figures(figures(r, 0, "20"), 1, "238").Tap("Write it down")
	if got := kept(t, m, 1).Log[0].Celsius; got != 114.44 {
		t.Errorf("238 °F are %v °C", got)
	}
	r.At = mine("reading", 1, "0")
	r.Sees("238")
	if !leafkit.Of(r.Leaf()).Ways["In Celsius"].Does() {
		t.Error("there is no way back to °C")
	}
	for _, c := range []struct {
		minute, degrees float64
		fahrenheit, may bool
	}{{0, 0, false, true}, {1440, 250, false, true}, {-1, 20, false, false}, {1441, 20, false, false}, {1, 250.5, false, false}, {1, -1, false, false}, {1, 482, true, true}, {1, 483, true, false}, {1, 31, true, false}} {
		if _, may := application.Taken(c.minute, c.degrees, c.fahrenheit); may != c.may {
			t.Errorf("%+v may be taken: %t", c, may)
		}
	}
}

// FR-093: the stages stand beside a log as the book that is chosen has them.
func TestTheStagesBesideALog(t *testing.T) {
	t.Parallel()
	const dial = "mine.stages"
	m := testkit.Over(testkit.Batches()...)
	r := on(reads(t, m), mine("log", thirdGo, "")).Sees("Candy-Making at Home", "soft ball, 114 to 116 °C", "out of copyright, turned into Celsius")
	said := map[string]bool{}
	for i := range m.Rack()[dial].Most + 1 {
		r.Set = m.Rack().With(nil, dial, i)
		says := leafkit.Of(r.Leaf()).Says()
		if said[says] || !strings.Contains(says, "books to choose from") {
			t.Errorf("book %d says what another does", i)
		}
		said[says] = true
	}
	if len(said) != len(m.Stages) || !slices.ContainsFunc(m.Stages, func(s *measured.Book) bool { return !s.Fahrenheit }) {
		t.Errorf("%d books to choose from", len(said))
	}
}

// FR-093: the end of the boil stands within a stage, between two, under all of them or over them; where no end
// point is written down it is the hottest reading.
func TestTheEndOfTheBoil(t *testing.T) {
	t.Parallel()
	for end, want := range map[string]string{
		"114.5": "It was taken off the heat at 114.5 °C, within soft ball", "113.6": "between thread and soft ball", "60": "below thread", "249": "above ", "": "The hottest you wrote down is 83 °C",
	} {
		m := testkit.Over(batch(1, "Fudge").With("end", end).Logged(record.Reading{Minute: 0, Celsius: 20}).Logged(record.Reading{Minute: 9, Celsius: 83}))
		r := on(reads(t, m), mine("log", 1, "")).Tap("Closer to the end").Sees(want)
		if within := strings.Contains(want, "within"); r.Offers("Soft ball") != within {
			t.Errorf("at %s: a way to the stage is not as it should be", end)
		}
		r.Tap("The whole log").Sees("Its log").Tap("Batch").Sees("My batch")
	}
}

// FR-093: a log of any length has its chart, one too long for dots only its line; one hotter than any stage has room.
func TestALongLog(t *testing.T) {
	t.Parallel()
	m := testkit.Over(long(1, 60), long(2, 1000), batch(3, "One").Logged(record.Reading{Celsius: 240}))
	r := on(reads(t, m), mine("log", 1, ""))
	if n := red(t, r.Leaf()); n != 60 {
		t.Errorf("60 readings have %d dots", n)
	}
	if n := red(t, on(r, mine("log", 2, "")).Sees("The line joins what was written down.").Leaf()); n != 0 {
		t.Errorf("1000 readings have %d dots", n)
	}
	r.At.From = 996
	r.Sees("999")
	if n := red(t, on(r, mine("log", 3, "")).Leaf()); n != 1 {
		t.Errorf("one reading has %d dots", n)
	}
	on(r, mine("log-end", 3, "")).Sees("240 °C, above")
}

// FR-093, FR-098: a file is looked at before it is taken in; one with a fault changes nothing.
func TestALogFromAFile(t *testing.T) {
	t.Parallel()
	m := testkit.Over(testkit.Batches()...)
	r := on(reads(t, m), mine("log", secondGo, "")).Tap("From a file").Sees("There is no file here", testkit.LogsAt).Tap("Try again").Sees("There is no file here")
	good := []record.Reading{{Minute: 0, Celsius: 20}, {Minute: 5, Celsius: 90}}
	broken := diary.Broken{File: "cut.csv", Where: "line 3", Found: "4;70", Wanted: "a minute and a temperature"}
	m.Logs.All = []string{"new.csv", "cut.csv", "unitless.csv"}
	m.Logs.Of = map[string]application.FileLog{"new.csv": {Units: "minutes, celsius", Begins: []string{"minutes,celsius", "0,20"}, All: good}}
	m.Logs.Faults = map[string]*application.FileFault{"cut.csv": {Broken: broken}, "unitless.csv": {Broken: broken, Unitless: true}}
	r.Tap("Try again").Sees("new.csv", "minutes, celsius", "0,20", "would take its place").Tap("Another file").Sees("This file cannot be taken in", "line 3", "4;70", "the log is as it was")
	r.Tap("Try again").Sees("line 3").Tap("Another file").Sees("This file does not say its units", "Put the units on the first line")
	if !same(m.Store.All, testkit.Batches()) {
		t.Error("looking at files changed something")
	}
	r.Tap("Another file", "Take it in").Sees("Its log", "90")
	if got := kept(t, m, secondGo).Log; !slices.Equal(got, good) {
		t.Errorf("kept is %v", got)
	}
	nowhere(t, m, mine("log-file", secondGo, ""))

	m.Logs.All, m.Logs.Err = []string{"new.csv"}, ledger.ErrFull
	r = on(reads(t, m), mine("log", firstGo, "")).Tap("From a file").Misses("would take its place")
	if r.Offers("Another file") || !m.Log.Says("the logs: ") {
		t.Error("another file is offered or the log says nothing")
	}
	nowhere(t, m, mine("log-file", thirdGo, ""))
	r.Tap("Leave it").Sees("Nothing written down yet")
}
