// Echo is the smallest useful Cove code bot: /echo repeats what you type, /count says how many times it was used.
// It shows the event handler, replying, and keeping state in the key-value store.
package main

import (
	"fmt"
	"strconv"
	"strings"

	covebot "github.com/cove-suite/cove-chat/packages/cove-bot-sdk/go"
)

func init() { covebot.OnEvent(handle) }

// A reactor module has no main; the server calls handle() for every event.
func main() {}

func handle(ev *covebot.Event) error {
	if ev.Type != "command" {
		return nil
	}
	switch ev.Command.Name {
	case "echo":
		text := strings.TrimSpace(ev.Command.Args)
		if text == "" {
			text = "Say something after /echo and I will repeat it."
		}
		if err := bump(); err != nil {
			return err
		}
		_, err := covebot.Reply(ev, text)
		return err
	case "count":
		n, err := uses()
		if err != nil {
			return err
		}
		_, err = covebot.Reply(ev, fmt.Sprintf("I have echoed %d time(s).", n))
		return err
	}
	return nil
}

func uses() (int, error) {
	v, found, err := covebot.KVGet("uses")
	if err != nil || !found {
		return 0, err
	}
	n, _ := strconv.Atoi(v)
	return n, nil
}

func bump() error {
	n, err := uses()
	if err != nil {
		return err
	}
	return covebot.KVSet("uses", strconv.Itoa(n+1))
}
