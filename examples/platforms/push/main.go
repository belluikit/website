// Remote push notifications on iOS: permission, the device token, and pushes
// that arrive or are tapped.
package main

import (
	"errors"
	"log"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/widget"
)

func main() {
	a := app.NewWithID("com.example.push")
	w := a.NewWindow("Push")

	status := widget.NewLabel("")
	last := widget.NewLabel("")

	//docs:start handlers
	// Set these early: a tap that launched the app is held until there is a
	// callback for it.
	bellui.SetOnPushOpened(func(n *bellui.PushNotification) {
		last.SetText("Opened: " + n.Title)
		if id, ok := n.Payload["message_id"].(string); ok {
			log.Println("show message", id)
		}
	})
	bellui.SetOnPushReceived(func(n *bellui.PushNotification) bool {
		last.SetText("Received: " + n.Title)
		return false // the app shows it itself, so iOS shows no banner
	})
	//docs:end handlers

	//docs:start register
	enable := widget.NewButton("Turn on notifications", func() {
		bellui.RequestNotificationPermission(func(granted bool, err error) {
			switch {
			case errors.Is(err, bellui.ErrPushNotSupported):
				status.SetText("No push notifications on this platform")
				return
			case err != nil:
				status.SetText("Could not ask: " + err.Error())
				return
			case !granted:
				status.SetText("Notifications are turned off")
				return
			}
			bellui.RegisterForPush(func(token string) {
				status.SetText("Registered")
				log.Println("send this token to your server:", token)
			}, func(err error) {
				status.SetText("Registration failed: " + err.Error())
			})
		})
	})
	//docs:end register

	w.SetContent(container.NewVBox(enable, status, last))
	bellui.ShowAndRun(w)
}
