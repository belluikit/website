// A song played from two files in step, an instrumental and its vocal
// track, with a slider for the vocals' volume:
//
//	go run . instrumental.m4a vocals.m4a
package main

import (
	"os"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/widget"

	"github.com/belluikit/bellui/x/mmedia"
)

func main() {
	a := app.New()
	w := a.NewWindow("Layers")

	if len(os.Args) < 3 {
		w.SetContent(widget.NewLabel("Pass two audio files or URLs: the song, then a layer to play with it."))
		bellui.ShowAndRun(w)
		return
	}

	//docs:start layers
	// The first layer is the song: the playback is as long as it is.
	pb, err := mmedia.NewAudioPlaybackLayers([]mmedia.Layer{
		{Name: "music", URL: os.Args[1], Volume: 1},
		{Name: "vocals", URL: os.Args[2], Volume: 1}, // a layer with no Volume is silent
	})
	if err != nil {
		w.SetContent(widget.NewLabel(err.Error()))
		bellui.ShowAndRun(w)
		return
	}
	defer pb.Close()

	vocals := widget.NewSlider(0, 1)
	vocals.Step = 0.05
	vocals.SetValue(1)
	vocals.OnChanged = func(v float64) { pb.SetLayerVolume("vocals", v) }

	w.SetContent(container.NewVBox(
		mmedia.NewAudioPlayerFor(pb), // one set of controls for every layer
		widget.NewLabel("Vocals"), vocals,
	))
	//docs:end layers

	bellui.ShowAndRun(w)
}
