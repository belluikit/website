// Consent-gated analytics: nothing is recorded until the user opts in.
package main

import (
	"log"
	"os"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/analytics"
	"github.com/belluikit/bellui/analytics/posthog"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/widget"
)

//docs:start sink
// logSink is a Sink that prints each batch instead of sending it anywhere.
type logSink struct{}

func (logSink) Send(batch []analytics.Event) error {
	for _, e := range batch {
		log.Printf("analytics: %s %q %v", e.Kind, e.Name, e.Props)
	}
	return nil
}

//docs:end sink

//docs:start limit
// httpSink posts each batch to a server of your own.
type httpSink struct{ url string }

func (s httpSink) Send(batch []analytics.Event) error {
	return analytics.PostJSONGzip(s.url, nil, batch)
}

// MaxBatch is the most events the server takes in one request.
func (s httpSink) MaxBatch() int { return 100 }

//docs:end limit

//docs:start choose
// sink picks PostHog when a project key is configured, your own server when
// its address is, else the log sink.
func sink() analytics.Sink {
	if key := os.Getenv("POSTHOG_KEY"); key != "" {
		return posthog.New(key)
	}
	if url := os.Getenv("ANALYTICS_URL"); url != "" {
		return httpSink{url: url}
	}
	return logSink{}
}

//docs:end choose

func main() {
	a := app.New()
	w := a.NewWindow("Analytics")

	//docs:start setup
	// Create the tracker after app.New, so its queue is saved in the
	// app's storage. It starts disabled.
	t := analytics.New(sink())
	analytics.SetDefault(t)
	analytics.Attach(t, a.Lifecycle())
	analytics.EnableAutoCapture(t)
	//docs:end setup

	//docs:start consent
	consent := widget.NewCheck("Share anonymous usage data", func(on bool) {
		analytics.SetEnabled(on)
	})
	//docs:end consent

	//docs:start track
	export := widget.NewButton("Export", func() {
		analytics.Track("export", map[string]any{"format": "csv"})
	})
	//docs:end track

	//docs:start reset
	signOut := widget.NewButton("Sign out", func() {
		// Later events are anonymous, under a new session ID.
		analytics.Reset(t)
	})
	//docs:end reset

	//docs:start nocapture
	// Taps inside this region are never auto-captured.
	private := analytics.NoCapture(container.NewVBox(
		widget.NewLabel("Account"),
		widget.NewButton("Change password", func() {}),
	))
	//docs:end nocapture

	w.SetContent(container.NewPadded(container.NewVBox(consent, export, signOut, private)))
	bellui.ShowAndRun(w)

	_ = analytics.Flush()
	_ = analytics.Close(t)
}
