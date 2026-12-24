// Command hale-brand makes every picture and sound of the identity from tokens.json.
//
//	hale-brand build DIR              what can be made anywhere: icon themes, plain skies and pictures for people
//	hale-brand generate [part...]     what is kept in the repository: logo, sheets, wallpapers, sounds
//
// Run it in the root of the repository; only files that changed are written. Wallpapers need cjxl,
// sounds need oggenc.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/Hale-Linux/brand/internal/avatars"
	"github.com/Hale-Linux/brand/internal/icons"
	"github.com/Hale-Linux/brand/internal/logo"
	"github.com/Hale-Linux/brand/internal/sounds"
	"github.com/Hale-Linux/brand/internal/wallpaper"
)

type part struct {
	name string
	run  func() error
}

func say(s string) { fmt.Println("  " + s) }

var kept = []part{
	{"logo", func() error { return logo.Generate("logo") }},
	{"sheets", func() error { return icons.GenerateSheets("sheets") }},
	{"sounds", func() error { return sounds.Generate("sounds", say) }},
	{"wallpapers", func() error { return wallpaper.Generate("wallpapers", say) }},
}

func built(dir string) []part {
	return []part{
		{"avatars", func() error { return avatars.Generate(filepath.Join(dir, "avatars")) }},
		{"icons", func() error { return icons.Generate(filepath.Join(dir, "icons")) }},
		{"sky", func() error { return wallpaper.GeneratePlain(filepath.Join(dir, "sky")) }},
	}
}

func main() {
	args := os.Args[1:]
	var parts []part
	switch {
	case len(args) == 2 && args[0] == "build":
		parts = built(args[1])
	case len(args) > 0 && args[0] == "generate":
		parts = kept
		for _, w := range args[1:] {
			if !slices.ContainsFunc(kept, func(p part) bool { return p.name == w }) {
				fail(64, "there is no part %q", w)
			}
		}
		if len(args) > 1 {
			parts = slices.DeleteFunc(slices.Clone(kept), func(p part) bool { return !slices.Contains(args[1:], p.name) })
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: hale-brand build DIR | hale-brand generate [part...]")
		for _, p := range kept {
			fmt.Fprintln(os.Stderr, "  "+p.name)
		}
		os.Exit(64)
	}
	for _, p := range parts {
		start := time.Now()
		if err := p.run(); err != nil {
			fail(1, "%s: %v", p.name, err)
		}
		fmt.Printf("%s: %v\n", p.name, time.Since(start).Round(time.Millisecond))
	}
}

func fail(code int, format string, args ...any) {
	fmt.Fprintf(os.Stderr, "hale-brand: "+format+"\n", args...)
	os.Exit(code)
}
