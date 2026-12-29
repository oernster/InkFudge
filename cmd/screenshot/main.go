// Command screenshot draws the app's screens on a computer, for the pictures
// in the README and on the project site:
//
//	go run ./cmd/screenshot -out docs
//
// The folder must exist.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/infrastructure/clock"
	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"inkfudge"
	"inkfudge/internal/application"
	"inkfudge/internal/infrastructure/packed"
	"inkfudge/internal/ui/shot"
)

func main() {
	out := flag.String("out", ".", "the folder the pictures are written to")
	day := flag.String("day", "", "the day they are drawn as on, such as 2026-12-28; today without one")
	flag.Parse()
	if err := run(*out, *day); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out, day string) error {
	today, err := clock.On(day)
	if err != nil {
		return err
	}
	about, err := screens.NewAbout(inkfudge.Manifest, inkfudge.Logo)
	if err != nil {
		return fmt.Errorf("about: %w", err)
	}
	held, err := packed.Load()
	if err != nil {
		return err
	}
	drawn, err := shot.Draw(application.New(held, diary.Deps{Store: &shots.Entries{}, Books: &shots.Notebooks{}, Copies: &shots.Copies{}, Today: today, Log: log.Default()}, nil), about, atlas.Pictures{Read: packed.Picture, Log: log.Default()}, log.Default())
	if err != nil {
		return err
	}
	for _, sh := range drawn {
		path := filepath.Join(out, sh.Name)
		if err := pngfile.Save(path, sh.Image); err != nil {
			return err
		}
		fmt.Println("wrote", path)
	}
	return nil
}
