// A network file fetched only a little ahead, and less again when the user
// says the network is metered:
//
//	go run . https://example.com/song.mp3
package main

import (
	"os"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/widget"

	"github.com/belluikit/bellui/x/mmedia"
)

func main() {
	a := app.New()
	w := a.NewWindow("Network buffer")

	if len(os.Args) < 2 {
		w.SetContent(widget.NewLabel("Pass an http or https URL as the first argument."))
		bellui.ShowAndRun(w)
		return
	}

	//docs:start network
	ap, err := mmedia.NewAudioPlayerURL(os.Args[1],
		mmedia.WithNetworkBuffer(mmedia.NetworkBuffer{
			Prefetch: 5 * time.Second,  // fetched before playback starts
			Ahead:    30 * time.Second, // kept fetched ahead while it plays
			MaxBytes: 2 << 20,          // and never more than 2 MiB
		}),
	)
	if err != nil {
		w.SetContent(widget.NewLabel(err.Error()))
		bellui.ShowAndRun(w)
		return
	}
	defer ap.Close()

	status := widget.NewLabel("")
	metered := widget.NewCheck("Metered network", func(on bool) {
		nb := mmedia.NetworkBuffer{Prefetch: 5 * time.Second, Ahead: 30 * time.Second, MaxBytes: 2 << 20}
		if on {
			nb = mmedia.NetworkBuffer{Ahead: 10 * time.Second, MaxBytes: 512 << 10}
		}
		// It fails with ErrNoNetworkBuffer for media that is not fetched
		// this way, such as an HLS playlist or a live stream.
		if err := ap.SetNetworkBuffer(nb); err != nil {
			status.SetText(err.Error())
		}
	})
	//docs:end network

	w.SetContent(container.NewVBox(ap, metered, status))
	bellui.ShowAndRun(w)
}
