package main

import (
	"strings"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"inkfudge"
	"inkfudge/internal/ui/shot"
	"inkfudge/testkit"
)

// Every screen in both layouts over what is built in, each inspected against
// its drawing before it was kept (FR-001 to FR-003).
func TestTheScreensMatchTheirGoldens(t *testing.T) {
	about, err := screens.NewAbout(inkfudge.Manifest, inkfudge.Logo)
	if err != nil {
		t.Fatal(err)
	}
	shots, err := shot.Draw(testkit.Book(), about, atlas.Pictures{Read: commonkit.Picture, Log: &commonkit.Log{}}, &commonkit.Log{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range shots {
		t.Run(s.Name, func(t *testing.T) {
			t.Parallel()
			commonkit.Golden(t, strings.TrimSuffix(s.Name, ".png"), s.Image)
		})
	}
}
