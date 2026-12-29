package shot

import (
	"errors"
	"slices"
	"strconv"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/ui/atlas/shots"

	"inkfudge/internal/application"
)

// Today is the day of the pictures of My batches.
var Today = dates.Date{Year: 2026, Month: time.December, Day: 28}

const journal = "/home/root/inkfudge-journal"

// The numbers of what the pictures show, the earliest first.
const (
	ginger = iota + 1
	tablet
	firstGo
	secondGo
	thirdGo
	fudgeRecipe
	tabletRecipe
	gingerRecipe
)

func readings(of ...[2]float64) (out []record.Reading) {
	for _, r := range of {
		out = append(out, record.Reading{Minute: r[0], Celsius: r[1]})
	}
	return out
}

var (
	third  = readings([2]float64{0, 20}, [2]float64{3, 62}, [2]float64{6, 96}, [2]float64{9, 104}, [2]float64{12, 108}, [2]float64{15, 111}, [2]float64{18, 113.5}, [2]float64{20, 114.5}, [2]float64{30, 82}, [2]float64{45, 58}, [2]float64{55, 45})
	second = readings([2]float64{0, 20}, [2]float64{4, 70}, [2]float64{7, 98}, [2]float64{10, 105}, [2]float64{14, 109}, [2]float64{18, 112}, [2]float64{21, 113}, [2]float64{31, 80}, [2]float64{41, 60})
	goesIn = []record.Ingredient{{Name: "White sugar", Grams: "500", Price: "2"}, {Name: "Whole milk", Grams: "150", Price: "1.2"}, {Name: "Butter", Grams: "50", Price: "9"}, {Name: "Vanilla extract", Grams: "5"}}
)

func typed(s string) ink.Words { return ink.Words{Typed: s} }

// boxed is words by hand as the lines of a large box are ruled, however few they are.
func boxed(lines ...string) ink.Words { return shots.ByHand(append(lines, "")...) }

// facts are pairs of a field and what it says.
func facts(e record.Entry, of ...string) record.Entry {
	for i := 0; i < len(of); i += 2 {
		e = e.With(of[i], of[i+1])
	}
	return e
}

// Entries are the batches and the recipes of the pictures.
func Entries() []record.Entry {
	on := func(no int, sort string, month time.Month, day, rating int, name, saw ink.Words) record.Entry {
		return record.Entry{No: no, Sort: sort, Day: dates.Date{Year: 2026, Month: month, Day: day}, Rating: rating}.Writing(diary.Name, name).Writing("saw", saw)
	}
	batch := func(no int, month time.Month, day, rating int, name, saw ink.Words) record.Entry {
		return on(no, "batch", month, day, rating, name, saw)
	}
	recipe := func(no int, name string, lines ...record.Ingredient) record.Entry {
		e := on(no, "recipe", time.December, 12-no, 0, typed(name), ink.Words{})
		e.Lines = lines
		return e
	}
	made := func(e record.Entry, log []record.Reading) record.Entry {
		e.Lines, e.Log = goesIn, log
		return facts(e, "pan", "heavy steel, 20 cm", "heat", "gas, medium", "before", "705", diary.Pieces, "36", "firmness", "just firm")
	}
	return []record.Entry{
		batch(ginger, time.November, 28, 4, shots.ByHand("the ginger one"), shots.ByHand("warm and soft")),
		batch(tablet, time.December, 6, 4, typed("Tablet"), shots.ByHand("it crumbles nicely")),
		batch(firstGo, time.December, 12, 0, typed("Vanilla fudge, first go"), ink.Words{}),
		facts(made(batch(secondGo, time.December, 19, 3, typed("Vanilla fudge, second go"), shots.ByHand("sandy at the edges")), second), "room", "21 °C, 60% damp", "end", "113", "beat-at", "60", "beaten", "7", "after", "612", "grain", "sandy"),
		facts(made(batch(thirdGo, time.December, 27, 5, typed("Vanilla fudge, third go"), shots.ByHand("smooth and firm")), third), "room", "19 °C, 55% damp", "end", "114.5", "beat-at", "45", "beaten", "9", "after", "590", "grain", "smooth", "change", "beat-at").
			Writing("taste", boxed("butter first,", "vanilla at the end")).Writing("next", boxed("a wider tray", "and cut it sooner")).Linked("before", secondGo),
		recipe(fudgeRecipe, "Vanilla fudge", goesIn...).With(diary.Pieces, "36").Writing(diary.How, shots.ByHand("boil to soft ball, stirring,", "leave it alone till warm,", "beat till dull, pour, cut")),
		recipe(tabletRecipe, "Tablet", record.Ingredient{Name: "Granulated sugar", Grams: "700"}, record.Ingredient{Name: "Condensed milk", Grams: "320"}, record.Ingredient{Name: "Butter", Grams: "120"}).With(diary.FromHeld, "tablet-1"),
		recipe(gingerRecipe, "The ginger one", record.Ingredient{Name: "Brown sugar", Grams: "450"}, record.Ingredient{Name: "Cream", Grams: "150"}, record.Ingredient{Name: "Ginger", Grams: "20"}),
	}
}

// files are the logs that the pictures bring in.
type files struct{ fault *application.FileFault }

func (files) Where() string            { return journal + "/logs" }
func (files) Names() ([]string, error) { return []string{"third-go.csv", "second-go.csv"}, nil }
func (f files) Read(string) (application.FileLog, *application.FileFault) {
	return application.FileLog{Units: "minutes, celsius", Begins: []string{application.FirstLine, "0,20", "3,62"}, All: third}, f.fault
}

// errFull is why no entry of one picture is kept.
var errFull = errors.New("the tablet is full")

// Own is a page of My batches with the app as it stands then.
type Own struct {
	Name string
	Book *application.Book
	At   leaves.Link
}

// reader goes through My batches by what its pages are labelled with.
type reader struct {
	book *application.Book
	at   leaves.Link
}

// taps does what stands under each label of a page after another; a picture of a label that is not there would be
// of another page, so that it panics.
func (r *reader) taps(labels ...string) *reader {
	for _, label := range labels {
		of, _ := r.book.Leaf(r.at, nil)
		all := of.Foot
		for _, b := range of.Tall {
			switch b := b.(type) {
			case leaves.Choices:
				all = append(all, b.Of...)
			case leaves.Lines:
				for _, row := range b.Rows {
					all = append(all, leaves.Button{Label: row.Label, Act: row.Act})
				}
			}
		}
		i := slices.IndexFunc(all, func(b leaves.Button) bool { return b.Label == label })
		if i < 0 {
			panic("no " + label + " on " + of.Title)
		}
		r.does(all[i].Act)
	}
	return r
}

func (r *reader) does(a leaves.Act) {
	if r.at = a.Link; a.Do != nil {
		r.at = a.Do()
	}
}

// enters taps the figures of a page into one of its boxes.
func (r *reader) enters(box int, figures string) *reader {
	for i := -1; i < len(figures); i++ {
		of, _ := r.book.Leaf(r.at, nil)
		var boxes []leaves.Typed
		var pad leaves.Pad
		for _, b := range of.Tall {
			switch b := b.(type) {
			case leaves.Split:
				for _, part := range b.Parts {
					if box, is := part.Blocks[len(part.Blocks)-1].(leaves.Typed); is {
						boxes = append(boxes, box)
					}
				}
			case leaves.Pad:
				pad = b
			}
		}
		switch {
		case i >= 0:
			r.does(pad.Types(figures[i : i+1]))
		case len(boxes) > 0:
			r.does(boxes[box].Act)
		}
	}
	return r
}

// written is a notebook with a page of notes.
func written(key string) *shots.Notebooks {
	out := &shots.Notebooks{}
	_ = out.Write(key, ink.Book{Pages: []ink.Page{ink.Clean(ink.Lined).Written(shots.ByHand("cut it sooner").Strokes...)}}) // it is kept in memory
	return out
}

// Mine are the pages of My batches as they were drawn before they were built.
func Mine(held application.Held, log logging.Logger) []Own {
	open := func(store diary.Store, copies *shots.Copies, logs files) *application.Book {
		copies.In = journal
		return application.New(held, diary.Deps{Store: store, Books: written("mine-" + strconv.Itoa(thirdGo)), Copies: copies, Today: func() dates.Date { return Today }, Log: log}, logs)
	}
	with := func(all ...record.Entry) *application.Book {
		return open(&shots.Entries{All: all}, &shots.Copies{}, files{})
	}
	full := func() *application.Book { return with(Entries()...) }
	at := func(view string, no int, with string) leaves.Link {
		id := ""
		if no > 0 {
			id = strconv.Itoa(no)
		}
		return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: id, With: with}}
	}
	from := func(b *application.Book, at leaves.Link) *reader { return &reader{b, at} }
	of := func(name string, r *reader) Own { return Own{"mine-" + name, r.book, r.at} }
	page := func(name string, to leaves.Link) Own { return of(name, from(full(), to)) }

	set := Entries()
	for i := range set {
		if set[i].No == thirdGo {
			set[i] = set[i].Writing("saw", boxed("lost its shine at once,", "then went thick"))
		}
	}
	boiling := Entries()
	for i := range boiling {
		boiling[i].Log = boiling[i].Log[:min(len(boiling[i].Log), 7)]
	}
	unnamed := &application.FileFault{Broken: diary.Broken{File: "third-go.csv", Where: "line 1", Found: "time,temp", Wanted: application.FirstLine}, Unitless: true}
	// Of the copy that is brought in, the batches 9 and 10 are new and one is here with other words.
	copied := Entries()
	copied[tablet-1] = copied[tablet-1].Rated(2)
	for no := gingerRecipe + 1; no <= gingerRecipe+2; no++ {
		copied = append(copied, record.Entry{No: no, Sort: "batch", Day: dates.Date{Year: 2026, Month: time.December, Day: 11}, Log: second}.Writing(diary.Name, typed("Peppermint creams "+strconv.Itoa(no))))
	}
	days := map[string][]record.Entry{"2026-12-28": copied, "2026-12-20": nil}
	home, log3 := at("", 0, ""), at("log", thirdGo, "")
	thirdLost := open(&shots.Entries{All: Entries(), Err: errFull}, &shots.Copies{}, files{})
	return []Own{
		page("all", home), of("empty", from(with(), home)), page("batch", at("batch", thirdGo, "")), of("outcome", from(with(set...), at("outcome", thirdGo, ""))), page("type", at(diary.TypeView, thirdGo, diary.Name)),
		page("log", log3), page("log-end", at("log-end", thirdGo, "")), of("log-add", from(with(boiling...), at("reading", thirdGo, "")).enters(0, "20").enters(1, "114.5")),
		of("log-file", from(full(), log3).taps("From a file")), of("log-fault", from(open(&shots.Entries{All: Entries()}, &shots.Copies{}, files{unnamed}), log3).taps("From a file")),
		page("recipes", at("recipes", 0, "")), page("recipe", at("recipe", fudgeRecipe, "")), page("cost", at(diary.CostView, thirdGo, "")),
		page("pick", leaves.Link{Subject: application.Mine, Place: leaves.Place{View: diary.PickView, ID: "batch", With: "5,4,3"}}), page("side", at("side", 0, "5,4,3")),
		of("change", from(with(Entries()[:secondGo]...), at("change", 0, "")).taps("Beating began at", "It will be").enters(0, "45").taps("Set it")), page("changed", at("changed", thirdGo, "")),
		of("copy", from(full(), at(diary.CopyView, 0, "")).taps("Write a copy")), of("copy-in", from(open(&shots.Entries{All: Entries()}, &shots.Copies{Kept: days}, files{}), at(diary.CopyView, 0, "")).taps("Bring a copy in")),
		of("copy-fault", from(open(&shots.Entries{All: Entries()}, &shots.Copies{Kept: days, Bad: &diary.Broken{File: diary.EntriesFile, Where: "line 187", Wanted: "the rest of an entry"}}, files{}), at(diary.CopyView, 0, "")).taps("Bring a copy in")),
		page("remove", at(diary.RemoveView, thirdGo, "")), of("not-saved", from(thirdLost, at(diary.CostView, thirdGo, "")).taps("Clear the prices")),
	}
}
