// Package application is what InkFudge tells: a book of eleven subjects over what is built in, each subject in
// a file of its own; a twelfth that the reader writes.
package application

import (
	"strconv"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/domain/told"

	"inkfudge/internal/domain/lands"
	"inkfudge/internal/domain/measured"
)

// Name and Motto are what the app is called and what stands under it.
const (
	Name  = "InkFudge"
	Motto = "The sweet science of confectionery"
)

// The subjects, in the order of the front page (FR-001).
const (
	World leaves.Subject = iota + 1
	Sweets
	Ingredients
	Sugar
	Crystals
	Heat
	Science
	Workshop
	Recipes
	History
	Laboratory
	Mine
)

// The sorts of the things.
const (
	sweet      = "sweet"
	ingredient = "ingredient"
	tool       = "tool"
	technique  = "technique"
	fault      = "fault"
	tradition  = "tradition"
	principle  = "principle"
	molecule   = "molecule"
)

// Whose the words, the outlines and the harvests are.
const (
	wiki     = "Wikipedia, CC BY-SA 4.0"
	outlines = "Outlines: Natural Earth, public domain."
	eachOwn  = "Each photograph is credited on its own page."
	nbs      = "National Bureau of Standards, Circular C440 (1942), public domain"
	pubchem  = "PubChem, public domain"
	drawn    = "Drawn for InkFudge."
)

// Settings are the dials as the reader left them, which the tablet keeps.
type Settings = dials.Set

// Held is what is built in.
type Held struct {
	Almanac   *almanac.Almanac
	Lands     *lands.List
	Sets      *measured.Sets
	Stages    []*measured.Book
	Molecules []*molecules.Molecule
	Studies   []measured.Study
	Made      measured.Made
	Outlines  *countries.Outlines
}

// Book is the app. It answers leaves.Book.
type Book struct {
	Held
	pages   compendium.Pages
	history *compendium.History
	lab     *compendium.Laboratory
	keeps   diary.Deps
	diary   *diary.Diary
	logs    LogFiles
	// What was being done when the reader went to the page showing.
	sheet  sheet
	trial  trial
	looked looked
}

// New is the app over what is built in and what the reader wrote before; logs are the files with temperatures.
func New(held Held, keeps diary.Deps, logs LogFiles) *Book {
	b := &Book{Held: held, keeps: keeps, logs: logs}
	b.pages = compendium.Pages{Of: held.Almanac, Rooms: rooms}
	h := b.told()
	b.pages.Homes = h.Stands()
	for sort, home := range homes {
		b.pages.Homes[sort] = home
	}
	h.Pages = b.pages
	b.history = h.Opened()
	b.lab = b.laboratory()
	b.diary = b.opens(keeps)
	return b
}

// home is where the pages of a sort are, with the way back to the page that lists them. One is what one of
// them is called beside a thing of its name.
func home(one string, subject leaves.Subject, view, back string, to leaves.Link) compendium.Home {
	return compendium.Home{One: one, Subject: subject, View: view, Back: leaves.Button{Label: back, Act: leaves.To(to)}}
}

// opened is the page a subject opens on.
func opened(s leaves.Subject) leaves.Link { return leaves.At(s, "", "") }

// back is the way back to the page a subject opens on.
func back(s leaves.Subject) leaves.Button {
	return leaves.Button{Label: subjects[s-1], Act: leaves.To(opened(s))}
}

// way is a button that leads to a page.
func way(label string, s leaves.Subject, view, id string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(leaves.At(s, view, id))}
}

// theList is the way back to a list whose own name has no room at the foot.
const theList = "The list"

var homes = map[string]compendium.Home{
	tradition:          home("the tradition", World, traditionView, subjects[World-1], opened(World)),
	sweet:              home("the sweet", Sweets, sweetView, subjects[Sweets-1], opened(Sweets)),
	ingredient:         home("the ingredient", Ingredients, ingredientView, theList, leaves.At(Ingredients, everyView, "")),
	tool:               home("the tool", Workshop, toolView, "Tools", leaves.At(Workshop, toolsView, "")),
	technique:          home("the technique", Workshop, techniqueView, theList, leaves.At(Workshop, techniquesView, "")),
	fault:              home("the fault", Workshop, faultView, "Faults", leaves.At(Workshop, faultsView, "")),
	principle:          home("the principle", Science, principleView, subjects[Science-1], opened(Science)),
	molecule:           home("the molecule", Science, moleculeView, theList, leaves.At(Science, moleculesView, "")),
	almanac.RecipeSort: home("the recipe", Recipes, recipeView, subjects[Recipes-1], opened(Recipes)),
}

var subjects = []string{"World", "Sweets", "Ingredients", "Sugar", "Crystals", "Heat", "Science", "Workshop", "Recipes", "History", "Laboratory", "My batches"}

// Subjects are the names of the subjects.
func (*Book) Subjects() []string { return subjects }

// NotFor is why there is nothing to write on a page (FR-016).
func (*Book) NotFor() string { return "Notes are for a page about one thing." }

// Rack is the dials of the whole app.
func (b *Book) Rack() dials.Rack {
	r := dials.Rack{}
	b.worldRack(r)
	b.sweetsRack(r)
	b.insideRack(r)
	heatRack(r)
	cookedRack(r, len(b.Sets.Cooked))
	b.lab.Rack(r)
	ownRack(r)
	b.mineRack(r)
	return r
}

// Settled puts right what the dial turned has upset.
func (b *Book) Settled(set dials.Set, turned string) dials.Set {
	r := b.Rack()
	return b.lab.Settled(r, ownSettled(r, set, turned), turned)
}

// Leaf is a page (FR-001 to FR-100).
func (b *Book) Leaf(at leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	if at.Subject == Mine {
		return b.mine(at, leaves.Reckoner{Rack: b.Rack(), Set: set})
	}
	of, has := b.leaf(at, set)
	return b.pages.Apart(at, of), has
}

func (b *Book) leaf(at leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	d := leaves.Reckoner{Rack: b.Rack(), Set: set}
	switch at.Subject {
	case World:
		return b.world(at, d)
	case Sweets:
		return b.sweets(at, d)
	case Ingredients:
		return b.ingredients(at, d)
	case Sugar:
		return b.sugar(at)
	case Crystals:
		return b.crystals(at, d)
	case Heat:
		return b.heat(at, d)
	case Science:
		return b.science(at)
	case Workshop:
		return b.workshop(at)
	case Recipes:
		return b.recipes(at)
	case History:
		return b.past(at)
	case Laboratory:
		return b.experiments(at, d)
	}
	return leaves.Leaf{}, false
}

// Behind are the subjects' sources that About these figures names besides those on their pages (FR-004).
func (b *Book) Behind(of leaves.Subject) []string { return behind[of-1] }

// Entries are what Find finds under a subject (FR-014).
func (b *Book) Entries(of leaves.Subject) []leaves.Entry {
	switch of {
	case World:
		return append(b.pages.Entries(tradition), b.countryEntries()...)
	case Sweets:
		return b.pages.Entries(sweet)
	case Ingredients:
		return b.pages.Entries(ingredient)
	case Sugar:
		return leaves.PagesOf(b, of, "", observersView, riseView, splitView, invertView)
	case Crystals:
		return leaves.PagesOf(b, of, "", smallView, microscopeView, eightView, growthView, stopsView)
	case Heat:
		return stageEntries()
	case Science:
		return b.pages.Entries(principle, molecule)
	case Workshop:
		return b.pages.Entries(tool, technique, fault)
	case Recipes:
		return b.pages.Entries(almanac.RecipeSort)
	case History:
		return b.pages.Entries(almanac.MomentSort, almanac.PersonSort)
	case Mine:
		return append(leaves.PagesOf(b, of, recipesView, diary.CopyView), b.diary.Entries()...)
	}
	return leaves.PagesOf(b, of, syrupView, heightView, yieldView, trayView, compendium.ScalerView, compendium.MixView, compendium.WarmthView)
}

// one is a thing by its sort and ID; nil for none.
func (b *Book) one(sort, id string) *almanac.Thing { return b.Almanac.Of(sort).One(id) }

// all are the things of a sort.
func (b *Book) all(sort string) []*almanac.Thing {
	return b.Almanac.Of(sort).Where(func(*almanac.Thing) bool { return true })
}

// thing is the page of one of a sort, with what stands beside it in the list it is from.
func (b *Book) thing(sort, id string, beside []*almanac.Thing, more func(*almanac.Thing, *compendium.Page)) (leaves.Leaf, bool) {
	t := b.one(sort, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	p := compendium.Page{Ref: told.Ref(sort + "/" + id), Thing: t, Beside: compendium.Refs(sort, beside)}
	if more != nil {
		more(t, &p)
	}
	return b.pages.Leaf(p), true
}

// both are the blocks of a page that has the same in one column of the landscape layout as in the portrait
// one.
func both(of leaves.Leaf, blocks ...leaves.Block) leaves.Leaf {
	of.Wide, of.Tall = []leaves.Column{{Share: 1, Blocks: blocks}}, blocks
	return of
}

// beside is a page of two columns, which the portrait layout has one over the other.
func beside(of leaves.Leaf, share float64, left, right []leaves.Block) leaves.Leaf {
	of.Wide = []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}
	of.Tall = flat(left, right)
	return of
}

func flat(of ...[]leaves.Block) (out []leaves.Block) {
	for _, b := range of {
		out = append(out, b...)
	}
	return out
}

// says is some words of the app's own, whole.
func says(words ...string) leaves.Say { return leaves.Say{Words: words, Whole: true} }

func bar(title, right string) leaves.Bar { return leaves.Bar{Title: title, Right: right} }

func figure(n int) string { return strconv.Itoa(n) }

func count(n int, what string) string { return figure(n) + " " + what }

// notKnown stands for whatever no source gives (FR-005).
const notKnown = "not known"

// Leads is the page of what a Ref names; the front page where it names nothing.
func (b *Book) Leads(r told.Ref) leaves.Link {
	to, _ := b.pages.Link(r)
	return to.Link
}

// Country is the page of a country or of a part of one.
func Country(id string) leaves.Link { return leaves.At(World, countryView, id) }
