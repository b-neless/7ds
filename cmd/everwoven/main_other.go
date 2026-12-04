//go:build !windows

// On non-Windows systems the game runs headless: it simulates the world and
// writes screenshots, which is how it is tested in CI and development.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	e "github.com/b-neless/7ds/engine"
	"github.com/b-neless/7ds/game"
)

func main() {
	out := flag.String("out", "shots", "screenshot directory")
	script := flag.String("script", "tour", "scenario: tour|title|create|day")
	ds := flag.Bool("ds", false, "also write each shot's world view at the DS screen size (256x192) as NAME_ds.png")
	artkit := flag.String("artkit", "", "write the art kit (editable PNG sheets, slots, palettes, guides) to this folder and exit")
	flag.Parse()
	if *artkit != "" {
		if err := game.ExportArtKit(*artkit); err != nil {
			fmt.Println("error:", err)
			os.Exit(1)
		}
		fmt.Println("art kit written to", *artkit)
		return
	}
	os.MkdirAll(*out, 0o755)
	dir, _ := os.MkdirTemp("", "everwoven")
	set := game.LoadSettings(dir)
	g := game.NewGame(set, dir, e.NewMixer())
	g.Headless = true
	fb := e.NewImage(game.ScreenW, game.ScreenH)
	shot := func(name string) {
		g.Draw(fb)
		p := filepath.Join(*out, name+".png")
		e.SavePNG(fb, p)
		fmt.Println("wrote", p)
		if *ds {
			e.SavePNG(g.DSView(), filepath.Join(*out, name+"_ds.png"))
		}
	}
	t0 := time.Now()
	if err := game.RunScript(g, *script, shot); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	fmt.Println("done in", time.Since(t0))
}
