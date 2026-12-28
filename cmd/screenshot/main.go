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

	"remarkablepro-common/infrastructure/clock"
	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"inkfudge"
	"inkfudge/internal/application"
	"inkfudge/internal/infrastructure/packed"
	"inkfudge/internal/ui/shot"
)

func main() {
	out := flag.String("out", ".", "the folder the pictures are written to")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out string) error {
	about, err := screens.NewAbout(inkfudge.Manifest, inkfudge.Logo)
	if err != nil {
		return fmt.Errorf("about: %w", err)
	}
	held, err := packed.Load()
	if err != nil {
		return err
	}
	shots, err := shot.Draw(application.New(held, clock.Today), about, atlas.Pictures{Read: packed.Picture, Log: log.Default()}, log.Default())
	if err != nil {
		return err
	}
	for _, sh := range shots {
		path := filepath.Join(out, sh.Name)
		if err := pngfile.Save(path, sh.Image); err != nil {
			return err
		}
		fmt.Println("wrote", path)
	}
	return nil
}
