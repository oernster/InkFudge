package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// The views of Recipes.
const (
	recipeView    = "recipe"
	ofView        = "of" // the recipes of one sweet
	bySweetView   = "by-sweet"
	todayView     = "today"
	oldView       = "old"
	heatedView    = "heated"
	witnessesView = "witnesses"
	noSweetView   = "others"
	collegeView   = "college"
)

// The groups of the recipes in the data.
const (
	ofToday   = "Of today"
	oldBook   = "Old books"
	witnessed = "Witnesses"
)

const cookbook = "Wikibooks Cookbook, CC BY-SA 4.0. Old books: Project Gutenberg and the Internet Archive, public domain."

// some are the recipes that a rule holds for, in the order of the data.
func (b *Book) some(rule func(*almanac.Recipe) bool) []*almanac.Recipe {
	return b.Almanac.Recipes.Where(rule)
}

// group are the recipes of a group.
func (b *Book) group(name string) []*almanac.Recipe {
	return b.some(func(r *almanac.Recipe) bool { return r.Group == name })
}

// held are the recipes to cook from or to look at, without the witnesses, which stand under History.
func (b *Book) held() []*almanac.Recipe {
	return b.some(func(r *almanac.Recipe) bool { return r.Group != witnessed })
}

func (b *Book) recipes(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.allRecipes(), true
	case recipeView:
		return b.recipe(at.ID, at.From)
	case ofView:
		if t := b.one(sweet, at.ID); t != nil {
			if of := b.Almanac.Making(told.Ref(sweet + "/" + at.ID)); len(of) > 0 {
				return b.recipeList(t.Name, of, at.From, b.pages.See("Read about it", told.Ref(sweet+"/"+at.ID))...), true
			}
		}
	case bySweetView:
		return b.bySweet(at.From), true
	case todayView:
		return b.recipeList("Recipes of today", b.group(ofToday), at.From), true
	case oldView:
		return b.recipeList("From old books", b.group(oldBook), at.From), true
	case witnessesView:
		return b.recipeList("Early witnesses", b.group(witnessed), at.From), true
	case heatedView:
		return b.recipeList("Recipes with a heat", b.some(func(r *almanac.Recipe) bool { return len(r.Heat) > 0 }), at.From), true
	case noSweetView:
		return b.recipeList("Of no sweet held here", b.some(func(r *almanac.Recipe) bool { return r.Of == "" }), at.From), true
	case collegeView:
		return b.colleges(), true
	}
	return leaves.Leaf{}, false
}

func (b *Book) recipeList(title string, of []*almanac.Recipe, from int, over ...leaves.Block) leaves.Leaf {
	const wide, tall = 12, 13
	return compendium.List{Title: title, Credit: cookbook, Rows: b.pages.RecipeRows(of), Wide: wide, Tall: tall, Over: over, Middle: back(Recipes)}.Leaf(from)
}

// cooked is a sweet with how many recipes of it are held.
type cooked struct {
	of *almanac.Thing
	n  int
}

// counted are the sweets with a recipe, those with the most first.
func (b *Book) counted(rule func(*almanac.Thing) bool) (out []cooked, all int) {
	for _, t := range b.all(sweet) {
		n := 0
		for _, r := range b.Almanac.Making(told.Ref(sweet + "/" + t.ID)) {
			if r.Group != witnessed {
				n++
			}
		}
		if n > 0 && rule(t) {
			out = append(out, cooked{t, n})
			all += n
		}
	}
	slices.SortStableFunc(out, func(a, z cooked) int { return cmp.Compare(z.n, a.n) })
	return out, all
}

func rowsOf(of []cooked) (out []leaves.Item) {
	for _, c := range of {
		out = append(out, leaves.Item{Name: c.of.Name, End: figure(c.n), Act: leaves.To(leaves.At(Recipes, ofView, c.of.ID))})
	}
	return out
}

// printed are the first and the last year of some books, of those whose year is known.
func printed(all []*almanac.Recipe) (first, last int) {
	var years []int
	for _, r := range all {
		if r.Year != 0 {
			years = append(years, r.Year)
		}
	}
	return slices.Min(years), slices.Max(years)
}

// allRecipes is the page Recipes opens on: the sweets with the most of them (FR-065).
func (b *Book) allRecipes() leaves.Leaf {
	const wide, tall, low = 12, 15, 62
	fudges, manyFudges := b.counted(func(t *almanac.Thing) bool { return t.Group == classes[0].group })
	others, manyOthers := b.counted(func(t *almanac.Thing) bool { return t.Group != classes[0].group })
	all, old, seen := b.held(), b.group(oldBook), b.group(witnessed)
	first, last := printed(old)
	earliest, _ := printed(seen)
	heated := 0
	for _, r := range all {
		if len(r.Heat) > 0 {
			heated++
		}
	}
	told := []leaves.Block{
		says(fmt.Sprintf("%d recipes: %d of today and the rest from books printed from %d to %d. %d more, as printed from %d on, are the early witnesses.", len(all), len(b.group(ofToday)), first, last, len(seen), earliest)),
		says(fmt.Sprintf("%d give a temperature. Others go by minutes, by a test in cold water or by eye.", heated)),
	}
	column := func(name string, many int, of []cooked, n int) leaves.Column {
		return leaves.Column{Share: 1, Blocks: []leaves.Block{bar(name, figure(many)), leaves.Items{Rows: rowsOf(of[:min(n, len(of))]), Low: low, Most: 92}}}
	}
	face := b.one(sweet, "chocolate-fudge").Photographs[0]
	more := b.pages.See("Look at", "page/college", "page/first", "page/tablet", "page/burns")
	return leaves.Leaf{
		Title: "Recipes", Kind: compendium.Sourced, Credit: cookbook,
		Wide: []leaves.Column{column("Fudges", manyFudges, fudges, wide), column("Other sweets", manyOthers, others, wide), {Share: 1, Blocks: flat(b.pages.Shot(face, 300, 0, 1), told, more)}},
		Tall: flat([]leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{column("Fudges", manyFudges, fudges, tall), column("Other sweets", manyOthers, others, tall)}}}, told, more),
		Foot: []leaves.Button{way(ofToday, Recipes, todayView, ""), way(oldBook, Recipes, oldView, ""), way("By sweet", Recipes, bySweetView, ""), way("With a heat", Recipes, heatedView, ""), way("Early witnesses", Recipes, witnessesView, "")},
	}
}

// bySweet is every sweet with a recipe, those of no sweet at the end, so that every recipe is reached once.
func (b *Book) bySweet(from int) leaves.Leaf {
	of, _ := b.counted(func(*almanac.Thing) bool { return true })
	rows := rowsOf(of)
	if rest := b.some(func(r *almanac.Recipe) bool { return r.Of == "" }); len(rest) > 0 {
		rows = append(rows, leaves.Item{Name: "Of no sweet held here", End: figure(len(rest)), Act: leaves.To(leaves.At(Recipes, noSweetView, ""))})
	}
	return compendium.List{Title: "Recipes by sweet", Credit: cookbook, Rows: rows, Middle: back(Recipes)}.Leaf(from)
}

// recipe is the page of one, which leads to it made more or less (FR-066 to FR-068).
func (b *Book) recipe(id string, from int) (leaves.Leaf, bool) {
	var foot []leaves.Button
	if times, can := b.lab.Times(id); can {
		foot = append(foot, times)
	}
	return b.pages.Recipe(id, from, foot...)
}

// theColleges are the three of one booklet, in its order.
var theColleges = []string{"chocolate-fudge-2", "chocolate-fudge-3", "marshmallow-fudge-1"}

// colleges is three fudges of one booklet side by side.
func (b *Book) colleges() leaves.Leaf {
	out := leaves.Leaf{Title: "Three colleges, three fudges", Kind: compendium.Sourced, Middle: back(Recipes), Foot: []leaves.Button{way("Hot sugar", Workshop, burnsView, "")}}
	out.Tall = []leaves.Block{says("One booklet of 1909 prints a fudge for each of three American colleges. The words are as printed.")}
	for _, id := range theColleges {
		r := b.Almanac.Recipes.One(id)
		act := b.pages.Act(told.Ref(almanac.RecipeSort + "/" + id))
		words := leaves.Say{Words: r.Printed}
		if len(r.Amounts) > 0 {
			words.Words = append([]string{strings.Join(r.Amounts, "; ") + "."}, r.Printed...)
		}
		blocks := []leaves.Block{bar(r.Name, figure(r.Year)), words}
		out.Wide = append(out.Wide, leaves.Column{Share: 1, Blocks: blocks})
		out.Tall = append(out.Tall, blocks...)
		out.Foot = append(out.Foot, leaves.Button{Label: r.Name, Act: act})
		out.Credit = r.From.Name + ", Walter Baker & Co., 1909, public domain."
	}
	return out
}
