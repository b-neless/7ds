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
	flag.Parse()
	os.MkdirAll(*out, 0o755)
	dir, _ := os.MkdirTemp("", "hearthmoor")
	set := game.LoadSettings(dir)
	g := game.NewGame(set, dir, e.NewMixer())
	g.Headless = true
	fb := e.NewImage(game.ScreenW, game.ScreenH)
	shot := func(name string) {
		g.Draw(fb)
		p := filepath.Join(*out, name+".png")
		e.SavePNG(fb, p)
		fmt.Println("wrote", p)
	}
	t0 := time.Now()
	if err := game.RunScript(g, *script, shot); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	fmt.Println("done in", time.Since(t0))
}
