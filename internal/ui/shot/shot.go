// Package shot draws the app's screens as the tablet shows them, one of each in both layouts. They are the
// pictures in the README and on the project site, written by cmd/screenshot; they are also how a change to a
// screen is looked at.
package shot

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkfudge/internal/application"
	"inkfudge/internal/ui/look"
)

// Screen is a page by the name of its drawing.
type Screen struct {
	Name string
	At   leaves.Link
}

// All are the screens that were drawn before the app was written.
func All(b *application.Book) []Screen {
	see := func(name, ref string) Screen { return Screen{name, b.Leads(told.Ref(ref))} }
	home := func(name string, s leaves.Subject) Screen { return Screen{name, leaves.At(s, "", "")} }
	return []Screen{
		{"front", leaves.Link{}},
		home("world", application.World), {"country", application.Country("Scotland")}, see("grown", "page/grown"), see("custom", "tradition/barfi"),
		home("sweets", application.Sweets), see("sweet", "sweet/chocolate-fudge"), see("two", "page/two"),
		home("ingredients", application.Ingredients), see("ingredient", "ingredient/butter"), see("inside", "page/inside"),
		home("sugar", application.Sugar), see("split", "page/split"),
		home("crystals", application.Crystals), see("eight", "page/eight"), see("grainy", "fault/grainy"),
		home("heat", application.Heat), see("stages", "page/stages"), see("pans", "page/pans"),
		home("science", application.Science), see("over", "page/over"), see("brown", "page/browning"), see("drier", "page/drier"),
		home("workshop", application.Workshop), see("technique", "technique/boiled-beaten"), see("tool", "tool/thermometer"),
		home("recipes", application.Recipes), see("recipe", "recipe/vanilla-fudge-3"), see("college", "page/college"),
		home("history", application.History), see("moment", "moment/a-box-of-fudge-in-baltimore"), see("moment-labour", "moment/mary-prince-tells-her-story"),
		{"people", leaves.At(application.History, compendium.PeopleView, "")}, see("person", "person/borden"),
		see("first", "page/first"), see("tablet", "page/tablet"), see("cost", "page/cost"), see("patents", "page/patents"),
		home("laboratory", application.Laboratory), see("scaler", "page/scaler"), {"scaler-cups", leaves.At(application.Laboratory, compendium.TimesView, "")},
		see("mix", "page/mix"), see("syrup", "page/syrup"), see("height", "page/height"), see("yield", "page/yield"), see("tray", "page/tray"), see("temperature", "page/temperature"),
	}
}

// over are the screens of a book.
func over(b *application.Book) (out []Own) {
	for _, s := range All(b) {
		out = append(out, Own{s.Name, b, s.At})
	}
	return out
}

// fresh are the experiments as they first start.
type fresh struct{}

func (fresh) Read() (application.Settings, error) { return nil, nil }
func (fresh) Write(application.Settings) error    { return nil }

// Draw draws the screens over a book, those of My batches over some of their own.
func Draw(b *application.Book, about screens.About, pictures atlas.Pictures, log logging.Logger) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []shots.Shot
	painters := look.Painters(fonts, about, pictures)
	for l, p := range map[surface.Layout]*leaf.Painter{surface.Landscape: painters.Landscape, surface.Portrait: painters.Portrait} {
		for _, s := range append(over(b), Mine(b.Held, log)...) {
			d := leaves.Open(s.Book, fresh{}, shots.Nowhere[leaves.Page]{}, &shots.Notebooks{}, log)
			if s.At.Subject != 0 {
				d.Do(leaves.To(s.At))
			}
			out = append(out, shots.Of("inkfudge", s.Name, l, leaf.Shown(d, p, "").Frame))
		}
	}
	return out, nil
}
