package main

import (
	"flag"
	"log"

	fyneapp "fyne.io/fyne/v2/app"

	"github.com/rurewa/codepic-app/internal/app"
	"github.com/rurewa/codepic-app/internal/ui"
)

func main() {
	resetWindow := flag.Bool("reset-window", false, "reset window size to defaults")
	flag.Parse()

	svc, err := app.New()
	if err != nil {
		log.Fatalf("codepic: init service: %v", err)
	}

	a := fyneapp.NewWithID("io.github.rurewa.codepic")
	w := a.NewWindow("CodePic")
	w.SetMaster()

	ui.NewView(svc, w, *resetWindow)

	w.ShowAndRun()
}