// Follow the app's lifecycle, from the app itself and from a library.
package main

import (
	"log"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/widget"
)

//docs:start library
// Autosave calls save each time the app goes to the background. It leaves the
// app's own lifecycle handlers in place. Call stop to end it.
func Autosave(a bellui.App, save func()) (stop func()) {
	life, ok := a.Lifecycle().(bellui.ObservableLifecycle)
	if !ok {
		log.Print("autosave: this app's lifecycle cannot be observed")
		return func() {}
	}
	return life.AddOnExitedForeground(save)
}

//docs:end library

func main() {
	a := app.NewWithID("com.example.lifecycle")
	w := a.NewWindow("Lifecycle")
	events := widget.NewLabel("Switch to another app and back.")

	//docs:start hooks
	life := a.Lifecycle()
	life.SetOnStarted(func() { log.Print("started") })
	life.SetOnStopped(func() { log.Print("stopped") })
	life.SetOnEnteredForeground(func() { events.SetText("Back in the foreground") })
	life.SetOnExitedForeground(func() { events.SetText("In the background") })
	//docs:end hooks

	//docs:start use
	stop := Autosave(a, func() { log.Print("saved") })
	off := widget.NewButton("Stop autosave", stop)
	//docs:end use

	w.SetContent(container.NewVBox(events, off))
	bellui.ShowAndRun(w)
}
