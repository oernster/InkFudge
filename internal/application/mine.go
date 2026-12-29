package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/told"
)

// The sorts of what the reader writes down.
const (
	batchSort  = "batch"
	recipeSort = "recipe"
)

// The views of My batches beside those that every diary has.
const (
	batchView    = "batch"
	outcomeView  = "outcome"
	myRecipeView = "recipe"
	recipesView  = "recipes"
	logView      = "log"
	closeView    = "log-end"
	readingView  = "reading"
	fileView     = "log-file"
	sideView     = "side"
	changesView  = "changes"
	changeView   = "change"
	startView    = "start"
	whichView    = "which"
	willView     = "will"
	changedView  = "changed"
)

// The fields of a batch.
const (
	madeOn   = "made"
	pan      = "pan"
	heatOf   = "heat"
	roomOf   = "room"
	height   = "height"
	endPoint = "end"
	leftFor  = "cooled"
	beatAt   = "beat-at"
	beaten   = "beaten"
	before   = "before"
	after    = "after"
	grain    = "grain"
	firmness = "firmness"
	saw      = "saw"
	taste    = "taste"
	nextTime = "next"
)

// The limits of what is measured: °C, minutes and grams.
const (
	mostCelsius = 250
	mostMinutes = 24 * 60
	mostGrams   = 100000
	mostPieces  = 10000
)

const (
	celsius = " °C"
	minutes = " minutes"
	grams   = " g"
)

// grainNames are how a fudge may feel, from the smoothest on.
var grainNames = []string{"smooth", "fine", "sandy", "coarse"}

var (
	itsName = record.Field{ID: diary.Name, Name: "Its name"}
	pieces  = record.Field{ID: diary.Pieces, Name: "Pieces", Kind: record.Figure, Least: 1, Most: mostPieces}
)

func figureOf(id, name, unit string, most float64) record.Field {
	return record.Field{ID: id, Name: name, Kind: record.Figure, Unit: unit, Most: most}
}

// batchFields is the sort of the batches (FR-092). One made again starts without its outcome.
var batchFields = diary.Sort{
	ID: batchSort, One: "batch", Many: "batches", Title: "My batch", View: batchView, Rated: true, Logged: true, File: "batches.csv", Fields: []record.Field{
		itsName, {ID: madeOn, Name: "Made on", Kind: record.Day}, {ID: pan, Name: "Pan", Kind: record.Short}, {ID: heatOf, Name: "Heat", Kind: record.Short}, {ID: roomOf, Name: "Room", Kind: record.Short}, {ID: height, Name: "Height or pressure", Kind: record.Short},
		figureOf(endPoint, "End point", celsius, mostCelsius), figureOf(leftFor, "Left to cool", minutes, mostMinutes), figureOf(beatAt, "Beating began at", celsius, mostCelsius), figureOf(beaten, "Beaten for", minutes, mostMinutes),
		figureOf(before, "Before", grams, mostGrams), {ID: after, Name: "After", Kind: record.Figure, Unit: grams, Most: mostGrams, Outcome: true}, pieces,
		{ID: grain, Name: "Grain", Kind: record.Choice, Names: grainNames, Outcome: true}, {ID: firmness, Name: "Firmness", Kind: record.Choice, Names: []string{"soft", "just firm", "hard", "crumbly"}, Outcome: true},
		{ID: saw, Name: "What I saw", Outcome: true}, {ID: taste, Name: "Taste", Outcome: true}, {ID: nextTime, Name: "Next time", Outcome: true},
	},
}

// recipeFields is that of the reader's own recipes (FR-091).
var recipeFields = diary.Sort{
	ID: recipeSort, One: "recipe", Many: "recipes", Title: "My recipe", View: myRecipeView, List: leaves.Place{View: recipesView}, File: "recipes.csv",
	Fields: []record.Field{itsName, pieces, {ID: diary.How, Name: "How it is made"}},
}

// opens the diary over what the reader wrote before.
func (b *Book) opens(keeps diary.Deps) *diary.Diary {
	return diary.Open(diary.App{
		Name: Name, Called: subjects[Mine-1], Subject: Mine, Sorts: []diary.Sort{batchFields, recipeFields},
		Place: b.placeOf, Covers: func(record.Entry) string { return "" },
		Recipes: diary.Recipes{
			Sort: recipeSort, Batch: batchSort, Held: b.toCopy(), Credit: cookbook, Begun: weighed,
			See: []leaves.Button{way("Hot sugar", Workshop, burnsView, "")},
		},
	}, keeps)
}

// placeOf is the page that a slot of an entry stands on.
func (b *Book) placeOf(e record.Entry, slot string) leaves.Place {
	view := batchView
	switch {
	case e.Sort == recipeSort:
		view = myRecipeView
	case slices.Contains([]string{diary.RatingSlot, saw, taste, nextTime}, slot):
		view = outcomeView
	case slot == diary.Pieces && len(e.Lines) > 0:
		view = diary.CostView
	}
	return leaves.Place{View: view, ID: strconv.Itoa(e.No)}
}

// toCopy are the recipes held here that say how much goes in.
func (b *Book) toCopy() (out []diary.Held) {
	for _, r := range b.held() {
		if len(r.Amounts) > 0 {
			under := r.Book
			if r.Year > 0 {
				under += ", " + strconv.Itoa(r.Year)
			}
			out = append(out, diary.Held{ID: r.ID, Name: r.Name, Under: under, Lines: r.Amounts, Link: b.Leads(told.Ref(almanac.RecipeSort + "/" + r.ID))})
		}
	}
	return out
}

// weighed is a batch with what went in added up, where all of it was weighed.
func weighed(e record.Entry) record.Entry {
	const thousandths = 3
	if all := e.Weight(); len(e.Lines) > 0 && all.Whole() {
		f, _ := batchFields.Field(before)
		v, _ := f.Takes(strconv.FormatFloat(all.Sum, 'f', thousandths, 64))
		return e.With(before, v)
	}
	return e.With(before, "")
}

// Unwrites, Penned, Put and Keep are what the desk asks of an app that is written on.
func (b *Book) Unwrites(by func(key string) error) { b.diary.Unwrites(by) }
func (b *Book) Penned(of leaves.Subject) bool      { return b.diary.Penned(of) }
func (b *Book) Put(slot string, w ink.Words)       { b.diary.Put(slot, w) }
func (b *Book) Keep() bool                         { return b.diary.Keep() }

// goes is a button to a page of My batches.
func (b *Book) goes(label, view string, no int, with string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(b.diary.Link(view, no, with))}
}

// mine is a page of My batches (FR-091 to FR-100).
func (b *Book) mine(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	if of, shared := b.diary.Shared(at); shared {
		return of, true
	}
	switch at.View {
	case "":
		return b.batches(at), true
	case recipesView:
		return b.myRecipes(at.From), true
	case diary.PickView:
		side := func(with string) leaves.Link { return b.diary.Link(sideView, 0, with) }
		return b.diary.Pick(b.diary.All(batchSort), batchSort, at, saw, side, b.goes("Leave it", "", 0, "")), true
	case sideView:
		return b.beside(b.diary.Chosen(batchSort, at.With))
	case changesView:
		return b.changes(at.From)
	case changeView:
		return b.change()
	case startView:
		return b.startFrom(at.From)
	case whichView:
		return b.whichOne(at.From)
	case willView:
		return b.will(at)
	}
	e, has := b.diary.One(at.ID)
	switch {
	case !has:
		return leaves.Leaf{}, false
	case e.Sort == recipeSort:
		return b.diary.Recipe(e), at.View == myRecipeView
	}
	switch at.View {
	case batchView:
		return b.batch(e), true
	case outcomeView:
		return b.outcome(e), true
	case logView:
		return b.log(e, at.From, d), true
	case closeView:
		return b.closer(e, d)
	case readingView:
		return b.reading(e, at, d), true
	case fileView:
		return b.fromFile(e)
	case changedView:
		return b.changed(e)
	}
	return leaves.Leaf{}, false
}

// byRating is what the page My batches opens on has chosen where the best stand first.
const byRating = "rating"

// batches is the page My batches opens on (FR-092).
func (b *Book) batches(at leaves.Link) leaves.Leaf {
	const wide, tall, most, low, share = 6, 6, 190, 100, 1.9
	all, home := b.diary.All(batchSort), back(Workshop)
	begin := leaves.Button{Label: "New batch", Act: b.diary.Beginning(batchSort)}
	if b.diary.Empty() {
		return b.diary.First(home, []leaves.Item{
			{Name: "A batch", Under: "what you made, how hot it got, how it set", Act: begin.Act},
			{Name: "A recipe", Under: "a copy of one held here or one of your own", Act: leaves.To(b.diary.Link(recipesView, 0, ""))},
		}, begin, b.diary.Bringing())
	}
	order, foot := "latest first", []leaves.Button{begin}
	if len(all) > 0 {
		foot = append(foot, b.againButton("The last one again", all[0]))
	}
	switch {
	case at.With == byRating:
		all, order = diary.ByRating(all), "best first"
		foot = append(foot, b.goes("Sort by day", "", 0, ""))
	case len(all) > 1:
		foot = append(foot, b.goes("Sort by rating", "", 0, byRating))
	}
	out := b.diary.Leaf(subjects[Mine-1], "", home, foot...)
	out.Listing = leaves.Listing{Rows: len(all), Wide: wide, Tall: tall}
	var over []leaves.Block
	if b.diary.Lost() {
		over = []leaves.Block{diary.Loud(diary.NotRead)}
	}
	rows := b.diary.Kept(all, saw, b.diary.Opens)
	page := func(each int) []leaves.Block {
		if len(all) == 0 {
			return flat(over, []leaves.Block{bar("Batches", ""), says("No batch is written down yet.")})
		}
		part := leaves.PartOf(len(all), each, at.From)
		return flat(over, []leaves.Block{bar("Batches", figure(len(all))+", "+order), leaves.Entries{Rows: rows[part.From:part.To], Most: most}})
	}
	more, title := b.moreOfMine(len(all)), bar("More of yours", "")
	half := (len(more) + 1) / 2
	out.Wide = []leaves.Column{{Share: share, Blocks: page(wide)}, {Share: 1, Blocks: []leaves.Block{title, leaves.Items{Rows: more, Low: 110, Most: most}}}}
	out.Tall = append(page(tall), title, leaves.Split{Parts: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Items{Rows: more[:half], Low: low}}}, {Share: 1, Blocks: []leaves.Block{leaves.Items{Rows: more[half:], Low: low}}}}})
	return out
}

// moreOfMine are the ways on from the batches, those that lead somewhere.
func (b *Book) moreOfMine(batches int) []leaves.Item {
	const none = "none yet"
	own := none
	if n := len(b.diary.All(recipeSort)); n > 0 {
		own = count(n, "of your own")
	}
	out := []leaves.Item{{Name: "My recipes", Under: own, Act: leaves.To(b.diary.Link(recipesView, 0, ""))}}
	if batches > 0 {
		to, so := changeView, none
		if n := len(b.tried()); n > 0 {
			to, so = changesView, count(n, "so far")
		}
		out = append(out, leaves.Item{Name: "One change at a time", Under: so, Act: leaves.To(b.diary.Link(to, 0, ""))})
	}
	if batches > 1 {
		out = append(out, leaves.Item{Name: "Side by side", Under: "two or three batches", Act: leaves.To(b.diary.Picking(batchSort, ""))})
	}
	return append(out, leaves.Item{Name: "A copy", Under: "out to files or in from them", Act: leaves.To(b.diary.Link(diary.CopyView, 0, ""))})
}

// myRecipes is the list of the reader's own (FR-091).
func (b *Book) myRecipes(from int) leaves.Leaf {
	const each, low, most = 5, 110, 180
	all := b.diary.All(recipeSort)
	out := b.diary.Leaf("My recipes", "", leaves.Button{}, leaves.Button{Label: "New recipe", Act: b.diary.Beginning(recipeSort)}, b.diary.Copying())
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	left := []leaves.Block{bar("Recipes", ""), says("No recipe of yours is written down yet.")}
	if len(all) > 0 {
		part := leaves.PartOf(len(all), each, from)
		rows := leaves.Entries{Low: low, Most: most}
		for _, e := range all[part.From:part.To] {
			rows.Rows = append(rows.Rows, leaves.Kept{Name: b.diary.Listed(e), Under: b.begunFrom(e), End: inAll(e), Act: b.diary.Opens(e)})
		}
		left = []leaves.Block{bar("Recipes", "how much goes in"), rows}
	}
	return diary.TwoAcross(out, 1.2, left, []leaves.Block{bar("Good to know", ""), says("A copy of a recipe held here is yours to change; the one held here stays as it is."), says("A batch keeps the recipe as it was on the day."),
		says("One printed in cups is copied in cups. Cups are never turned into grams for you: weigh yours and write the grams in.")})
}

// begunFrom says where a recipe is from.
func (b *Book) begunFrom(e record.Entry) string {
	if r := b.Almanac.Recipes.One(e.Facts[diary.FromHeld]); r != nil {
		return "begun from " + r.Name
	}
	return "your own from the start"
}

// inAll is how much goes in; empty where nothing of it is weighed.
func inAll(e record.Entry) string {
	all := e.Weight()
	switch {
	case len(all.Missing) == len(e.Lines):
		return ""
	case !all.Whole():
		return "over " + diary.Grams(all.Sum)
	}
	return diary.Grams(all.Sum)
}

// listed is a list of the reader's own that is as the app's other lists are.
func (b *Book) listed(title string, rows []leaves.Item, from int, foot ...leaves.Button) leaves.Leaf {
	const each = 10
	return compendium.List{Title: title, Kind: diary.Yours, Credit: b.diary.Ours(), Rows: rows, Wide: each, Tall: each, Middle: b.diary.Homeward(), Foot: foot}.Leaf(from)
}

// lower is words with their first letter small.
func lower(s string) string {
	of := []rune(s)
	return strings.ToLower(string(of[:1])) + string(of[1:])
}
