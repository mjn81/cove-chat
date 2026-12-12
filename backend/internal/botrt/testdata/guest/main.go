// Guest is a bot that misbehaves on request, for the sandbox tests of internal/botrt. It is built by the tests with
// the standard Go toolchain; it is not part of the server.
package main

import (
	"fmt"
	"strconv"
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
	case "fetchinfo":
		// args: url, optionally followed by a space and max_bytes
		url, maxBytes, _ := strings.Cut(arg, " ")
		n, _ := strconv.Atoi(maxBytes)
		resp, err := covebot.Fetch(covebot.FetchRequest{URL: url, MaxBytes: n})
		if err != nil {
			_, e := covebot.Reply(ev, "error: "+err.Error())
			return e
		}
		_, e := covebot.Reply(ev, fmt.Sprintf("status %d len %d b64 %d truncated %v", resp.Status, len(resp.Body), len(resp.BodyBase64), resp.Truncated))
		return e
	case "say":
		_, err := covebot.Reply(ev, arg)
		return err
	case "deny":
		return covebot.React(ev.ChannelID, "nomessage", "👍")
	}
	return nil
}
