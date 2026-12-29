package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/countries"
)

func room(name string, s leaves.Subject, view, id string) compendium.Room {
	return compendium.Room{Name: name, Link: leaves.At(s, view, id)}
}

// rooms are the pages that are of no one thing, by the names that the data gives them.
var rooms = map[string]compendium.Room{
	"grown":       room("Sugar cane and beet", World, grownView, ""),
	"two":         room("Side by side", Sweets, twoView, ""),
	"inside":      room("What is in it", Ingredients, insideView, ""),
	"solubility":  room("How much sugar dissolves", Sugar, "", ""),
	"observers":   room("Eight who measured it", Sugar, observersView, ""),
	"split":       room("One sugar becomes two", Sugar, splitView, ""),
	"crystals":    room("Small or large crystals", Crystals, "", ""),
	"microscope":  room("Under the microscope", Crystals, microscopeView, ""),
	"eight":       room("One fudge, eight temperatures", Crystals, eightView, ""),
	"growth":      room("How fast a crystal grows", Crystals, growthView, ""),
	"stops":       room("What stops the grain", Crystals, stopsView, ""),
	"heat":        room("From pan to tray", Heat, "", ""),
	"stages":      room("Stages by book", Heat, stagesView, ""),
	"pans":        room("How well a pan carries heat", Heat, pansView, ""),
	"altitude":    room("On a mountain", Heat, altitudeView, ""),
	"soft-ball":   room("Soft ball", Heat, stageView, "soft-ball"),
	"hard-ball":   room("Hard ball", Heat, stageView, "hard-ball"),
	"hard-crack":  room("Hard crack", Heat, stageView, "hard-crack"),
	"molecules":   room("Molecules", Science, moleculesView, ""),
	"studies":     room("Studies", Science, studiesView, ""),
	"over":        room("Supersaturation", Science, principleView, "supersaturation"),
	"drier":       room("Cooked further, drier", Science, principleView, "drier"),
	"browning":    room("Two ways to turn brown", Science, principleView, "browning"),
	"burns":       room("Hot sugar", Workshop, burnsView, ""),
	"recipes":     room("Recipes", Recipes, "", ""),
	"college":     room("Three colleges, three fudges", Recipes, collegeView, ""),
	"first":       room("Who made it first?", History, firstView, ""),
	"tablet":      room("Tablet through time", History, tabletView, ""),
	"cost":        room("What sugar cost", History, costView, ""),
	"labour":      {Name: "Labour and slavery", Link: leaves.Link{Subject: History, Place: leaves.Place{With: "kind:" + labourKind}}},
	"patents":     room("Patents", History, compendium.PatentsView, ""),
	"scaler":      room("Recipe scaler", Laboratory, compendium.ScalerView, ""),
	"mix":         room("Make-up of a mix", Laboratory, compendium.MixView, ""),
	"syrup":       room("Boiling point of a syrup", Laboratory, syrupView, ""),
	"height":      room("Cooking on a mountain", Laboratory, heightView, ""),
	"yield":       room("Yield", Laboratory, yieldView, ""),
	"tray":        room("Cutting a tray", Laboratory, trayView, ""),
	"temperature": room("Temperature", Laboratory, compendium.WarmthView, ""),
}

// Pages are the names of the app's own pages, for the check of what the data leads to.
func Pages() (out []string) {
	for name := range rooms {
		out = append(out, name)
	}
	return out
}

// behind is, for each subject, whose words and figures it is told by, for About these figures (FR-004).
var behind = [][]string{
	{wiki, "Food and Agriculture Organization of the United Nations, FAOSTAT, CC BY 4.0", countries.Told},
	{wiki, "Wikibooks Cookbook, CC BY-SA 4.0"},
	{wiki, tableCredits["CoFID 2021"], usda},
	{nbs, pubchem, wiki},
	{hartge, silva, nbs, "United States Department of Agriculture, public domain"},
	{"Seven cookery books, 1884 to 1920 and later, public domain", wiki, "National Bureau of Standards, NBSIR 84-3007, public domain", airCredit},
	{wiki, pubchem, nbs, caramelPaper, "The papers that Studies names"},
	{wiki, "Old cookery books, public domain", "NHS website, Open Government Licence v3.0"},
	{cookbook, "NHS website, Open Government Licence v3.0", "U.S. Food and Drug Administration, public domain"},
	{wiki, "Old books and newspapers, public domain", "United States patents, read on Google Patents"},
	{nbs, usda, airCredit, wiki},
	{"What you write down yourself, which InkFudge has not checked", "The stages beside a log: seven cookery books, 1884 to 1920 and later, public domain", wiki},
}
