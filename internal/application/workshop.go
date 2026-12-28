package application

import (
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// The views of Workshop.
const (
	toolView       = "tool"
	toolsView      = "tools"
	techniqueView  = "technique"
	techniquesView = "techniques"
	faultView      = "fault"
	faultsView     = "faults"
	burnsView      = "burns"
)

// door is a list behind the page Workshop opens on, with the thing whose photograph stands for it and those of
// it that are named there.
type door struct {
	sort, name, view, button string
	face                     string
	some                     []string
}

var doors = []door{
	{technique, "Techniques", techniquesView, "Ways of making", "boiled-beaten", []string{"boiled-beaten", "washing-down", "testing", "beating", "seeded"}},
	{tool, "Tools", toolsView, "All the tools", "thermometer", []string{"thermometer", "copper-pan", "wooden-spoon", "marble-slab", "tray"}},
	{fault, "When it goes wrong", faultsView, "What went wrong?", "grainy", []string{"grainy", "soft", "hard", "oily", "burnt"}},
}

func (b *Book) workshop(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.doors(), true
	case techniqueView:
		return b.technique(at.ID)
	case toolView:
		return b.thing(tool, at.ID, b.all(tool), nil)
	case faultView:
		return b.fault(at.ID)
	case burnsView:
		return b.burns(), true
	}
	for _, d := range doors {
		if d.view == at.View {
			rows := b.pages.Rows(d.sort, b.all(d.sort))
			return compendium.List{Title: d.name, Credit: "Words: " + wiki + ", with old books. " + eachOwn, Rows: rows, Wide: 14, Tall: 14, Middle: back(Workshop)}.Leaf(at.From), true
		}
	}
	return leaves.Leaf{}, false
}

// doors is the page Workshop opens on (FR-060).
func (b *Book) doors() leaves.Leaf {
	const shot, tallShot, low, most = 230, 380, 62, 100
	out := leaves.Leaf{Title: "Workshop", Kind: compendium.Sourced, Credit: "Words: " + wiki + ", with old books. " + eachOwn}
	var last []leaves.Block
	for _, d := range doors {
		rows := leaves.Items{Low: low, Most: most}
		for _, id := range d.some {
			rows.Rows = append(rows.Rows, leaves.Item{Name: b.one(d.sort, id).Name, Act: b.pages.Act(told.Ref(d.sort + "/" + id))})
		}
		head, face := bar(d.name, figure(len(b.all(d.sort)))), b.one(d.sort, d.face).Photographs[0]
		out.Wide = append(out.Wide, leaves.Column{Share: 1, Blocks: flat([]leaves.Block{head}, b.pages.Shot(face, shot, 0, 1), []leaves.Block{rows})})
		last = []leaves.Block{head, leaves.Split{Parts: []leaves.Column{{Share: 1, Blocks: b.pages.Shot(face, tallShot, 0, 1)}, {Share: 1, Blocks: []leaves.Block{rows}}}}}
		out.Foot = append(out.Foot, way(d.button, Workshop, d.view, ""))
	}
	out.Tall = append([]leaves.Block{leaves.Split{Weight: 1.3, Parts: out.Wide[:2]}}, last...)
	out.Foot = append(out.Foot, way("Hot sugar", Workshop, burnsView, ""))
	return out
}

// boils are the ways of making in which sugar boils: their pages warn of burns (FR-061).
var boils = []string{"boiled-beaten", "dissolving", "washing-down", "testing", "cooling", "beating", "seeded", "condensed-milk", "microwave", "tablet", "industrial"}

// The steps of the classic way, drawn from the sources that its page names.
var beatenSteps = []string{
	"Warm the sugar and milk, stirring gently, until the sugar has dissolved.", "Wash down the sides of the pan with a wet cloth.", "Boil without stirring. Watch the thermometer.", "Take it off the heat at the end point.",
	"Let it cool, untouched.", "Beat until it is creamy.", "Pour it out before it sets.",
}

// notCrystals is what the pages of the ways that set by something else say (FR-062).
const notCrystals = "Its texture does not come from sugar crystals alone."

// technique is a way of making, with a warning where sugar boils (FR-061, FR-062).
func (b *Book) technique(id string) (leaves.Leaf, bool) {
	if id == doors[0].face {
		return b.classic(), true
	}
	return b.thing(technique, id, b.all(technique), func(_ *almanac.Thing, p *compendium.Page) {
		if slices.Contains(boils, id) {
			p.First = append(p.First, b.pages.Warned("burns")...)
		}
		if id == "chocolate-set" || id == "condensed-milk" {
			p.More = append(p.More, says(notCrystals))
		}
	})
}

// classic is the way in which a fudge is boiled and beaten, step by step.
func (b *Book) classic() leaves.Leaf {
	const shot, upright, tall = 400, 300, 340
	of, wait := b.one(technique, doors[0].face), b.one(technique, "beating").Words
	face := of.Photographs[0]
	how := flat([]leaves.Block{leaves.Name{Name: of.Name, Under: "the classic way"}, leaves.Steps{Steps: beatenSteps, First: 1}, bar("Why wait?", ""), leaves.Say{Words: wait[len(wait)-1].Sentences}},
		b.pages.See("See also", "technique/washing-down", "page/stages", "technique/beating", "tool/marble-slab"))
	warned := b.pages.Warned("burns")
	return b.own(technique, of, leaves.Leaf{
		Title: "Boiled and beaten", Kind: compendium.Sourced, Credit: "Steps drawn from Wikipedia, the Woman's Institute and the USDA. " + b.pages.Credit(nil, face),
		Wide: []leaves.Column{{Share: 1, Blocks: flat(b.pages.Shot(face, shot, 0, 1), warned)}, {Share: 1.15, Blocks: how}}, Tall: flat(b.pages.Shot(face, upright, tall, 1), how, warned),
	})
}

// mayBe is what every fault's page says of its causes (FR-063).
const mayBe = "What may be the cause, as the sources tell it. None is certain: a batch may go wrong in more ways than one."

// fault is what may have gone wrong and what its sources advise for the next batch (FR-063).
func (b *Book) fault(id string) (leaves.Leaf, bool) {
	return b.thing(fault, id, b.all(fault), func(_ *almanac.Thing, p *compendium.Page) {
		p.First = append(p.First, says(mayBe))
		if id == "grainy" {
			p.Title, p.Back = "What makes fudge grainy?", back(Crystals)
			p.Foot = append(p.Foot, way("What stops the grain", Crystals, stopsView, ""))
		}
	})
}

// burns is the page of first aid that every warning leads to (FR-061).
func (b *Book) burns() leaves.Leaf {
	danger := b.Made.Danger
	return both(leaves.Leaf{Title: "Hot sugar", Kind: compendium.Sourced, Credit: "First aid: NHS website, Open Government Licence v3.0. Words: " + danger.From.Name + ", " + danger.From.Licence + ".", Middle: back(Workshop)},
		flat(b.pages.Warned("burns-more"), []leaves.Block{bar("Why it burns worse than water", ""), leaves.Say{Words: danger.Sentences}, says("InkFudge gives no advice of its own. In an emergency call the emergency number of the country you are in.")},
			b.pages.See("See also", "tool/thermometer", "tool/heavy-pan", "fault/boiled-over", "technique/washing-down"))...)
}
