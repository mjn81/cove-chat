// Guest is a bot that misbehaves on request, for the sandbox tests of internal/botrt. It is built by the tests with
// the standard Go toolchain; it is not part of the server.
package main

import (
	"fmt"
	"strings"

	covebot "github.com/cove-suite/cove-chat/packages/cove-bot-sdk/go"
)

func init() { covebot.OnEvent(handle) }

func main() {}

var hog [][]byte

func handle(ev *covebot.Event) error {
	if ev.Type != "command" {
		return nil
	}
	arg := ev.Command.Args
	switch ev.Command.Name {
	case "spin":
		x := 0
		for {
			x++
			if x == -1 {
				return nil
			}
		}
	case "alloc":
		for {
			hog = append(hog, make([]byte, 1<<20))
		}
	case "crash":
		panic("boom")
	case "fetch":
		resp, err := covebot.Fetch(covebot.FetchRequest{URL: arg})
		if err != nil {
			_, e := covebot.Reply(ev, "error: "+err.Error())
			return e
		}
		_, e := covebot.Reply(ev, fmt.Sprintf("status %d body %s", resp.Status, strings.TrimSpace(resp.Body)))
		return e
	case "say":
		_, err := covebot.Reply(ev, arg)
		return err
	case "deny":
		return covebot.React(ev.ChannelID, "nomessage", "👍")
	}
	return nil
}
