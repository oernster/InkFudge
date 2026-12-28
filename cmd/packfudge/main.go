// Command packfudge holds the data built into the app to its published sources (REQUIREMENTS.md 6) and makes the
// photographs. The lists it reads are the ones built in, in internal/infrastructure/packed/data: it changes
// none of them and says what is wrong. Every answer is kept in build/sources, so a second run asks for nothing:
//
//	go run ./cmd/packfudge
//	go run ./cmd/packfudge -only photographs
//	go run ./cmd/packfudge -kept
package main

import (
	"regexp"
	"strings"

	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"inkfudge/internal/application"
	"inkfudge/internal/infrastructure/packed"
)

// agent is how the command names itself to the sites it asks.
const agent = "InkFudge-research/0.1 (https://paperdev.ink/)"

var heads = sources.Heads{
	Photographs: "# Sources of what is built in\n\n`cmd/packfudge` writes this file from the data built into InkFudge, so the two always agree.\n[NOTICE.md](NOTICE.md) says what each licence covers.\n\n## Photographs and pictures\n\nEach is made to fit the page and is otherwise unchanged; one marked \"cropped\" shows a part of the picture alone.\n\n| What | Picture | Maker | Licence |\n|---|---|---|---|\n",
	Articles:    "\n## Articles of Wikipedia\n\nQuoted sentences, each held to the revision named.\n\n",
	Pages:       "\n## Books, papers, tables and other pages\n\n| Source | Terms |\n|---|---|\n",
	Foot:        "\nThe harvests are those of FAO, FAOSTAT, Production: Crops and livestock products, CC BY 4.0. The outlines of the countries are those of Natural Earth, public domain.\n",
}

var (
	ebook = regexp.MustCompile(`^https://www\.gutenberg\.org/ebooks/(\d+)$`)
	scan  = regexp.MustCompile(`^https://archive\.org/details/([^/]+)`)
)

// at is where the words of an address are: those of a book of Project Gutenberg in its own page, those of a scan
// at the Internet Archive in the text read from it.
func at(address string) (string, error) {
	if m := ebook.FindStringSubmatch(address); m != nil {
		return "https://www.gutenberg.org/cache/epub/" + m[1] + "/pg" + m[1] + "-images.html", nil
	}
	if m := scan.FindStringSubmatch(address); m != nil {
		return "https://archive.org/download/" + m[1] + "/" + m[1] + "_djvu.txt", nil
	}
	return address, nil
}

// misread says that the text at an address was read from a scan by a machine.
func misread(address string) bool { return strings.HasPrefix(address, "https://archive.org/") }

// quoted is what of the app is in the words of others.
func quoted(h application.Held) compendium.Quoted {
	return compendium.Quoted{
		Of: h.Almanac, Words: []sources.Told{{Of: "hot sugar", Words: h.Made.Danger}}, Also: packed.Figures(h), Heads: heads, Within: compendium.Photographs,
	}
}

func parts(h application.Held, by sources.Holding) []sources.Part {
	return quoted(h).Parts(by, sources.Reading{At: at, Misread: misread}, canvas.Whole)
}

func main() {
	sources.Command(agent, func(by sources.Holding) ([]sources.Part, error) {
		h, err := packed.Load()
		if err != nil {
			return nil, err
		}
		return parts(h, by), nil
	})
}
