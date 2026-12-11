// A sound delay setting, for a Bluetooth headset that does not report its own
// delay.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/widget"

	"github.com/belluikit/bellui/x/mmedia"
)

func main() {
	a := app.NewWithID("com.example.sync")
	w := a.NewWindow("Sound delay")

	if len(os.Args) < 2 {
		w.SetContent(widget.NewLabel("Pass a video file as the first argument."))
		bellui.ShowAndRun(w)
		return
	}
	mp, err := mmedia.NewMediaPlayerURL(os.Args[1])
	if err != nil {
		w.SetContent(widget.NewLabel(err.Error()))
		bellui.ShowAndRun(w)
		return
	}
	defer mp.Close()

	//docs:start sync
	prefs := a.Preferences()
	label := widget.NewLabel("")
	apply := func(ms float64) {
		mmedia.SetExtraOutputDelay(time.Duration(ms) * time.Millisecond)
		label.SetText(fmt.Sprintf("Sound delay: %.0f ms", ms))
	}

	delay := widget.NewSlider(0, 600)
	delay.Step = 10
	delay.OnChanged = apply
	delay.OnChangeEnded = func(ms float64) { bellui.SetPref(prefs, "sound-delay", ms) }

	saved := bellui.PrefOr(prefs, "sound-delay", 0.0)
	delay.SetValue(saved)
	apply(saved)
	//docs:end sync

	w.SetContent(container.NewBorder(nil, container.NewVBox(label, delay), nil, nil, mp))
	bellui.ShowAndRun(w)
}
