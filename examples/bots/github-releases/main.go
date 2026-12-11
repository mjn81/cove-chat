// GitHub releases is a non-trivial Cove code bot. It polls the latest release of repositories the admin lists, posts a
// message in a chosen channel when a new one appears, and answers /releases with what it knows.
//
// It shows the pieces a real bot needs: settings (including a secret token), http_fetch to an allow-listed host,
// a repeating timer, the key-value store for state, and the "start" event to set the timer up.
package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	covebot "github.com/cove-suite/cove-chat/packages/cove-bot-sdk/go"
)

func init() { covebot.OnEvent(handle) }

func main() {}

const maxRepos = 5

func handle(ev *covebot.Event) error {
	switch ev.Type {
	case "start":
		return ensureTimer()
	case "schedule":
		if ev.Schedule.Name == "poll" {
			return poll()
		}
	case "command":
		if ev.Command.Name == "releases" {
			return list(ev)
		}
	}
	return nil
}

// repos reads the "repos" setting: one owner/name per line.
func repos() []string {
	var out []string
	for _, line := range strings.Split(covebot.Setting("repos"), "\n") {
		line = strings.TrimSpace(line)
		if strings.Count(line, "/") == 1 && !strings.ContainsAny(line, " ?#") {
			out = append(out, line)
		}
		if len(out) == maxRepos {
			break
		}
	}
	return out
}

// ensureTimer starts the repeating poll. The interval it was started with is kept in storage, so a restart or a
// settings change that keeps the interval does not push the next poll back.
func ensureTimer() error {
	minutes, _ := strconv.Atoi(covebot.Setting("interval_minutes"))
	if minutes < 5 {
		minutes = 60
	}
	want := strconv.Itoa(minutes)
	if have, found, err := covebot.KVGet("meta:interval"); err != nil {
		return err
	} else if found && have == want {
		return nil
	}
	every := time.Duration(minutes) * time.Minute
	if err := covebot.SetTimer("poll", 10*time.Second, every, ""); err != nil {
		return err
	}
	return covebot.KVSet("meta:interval", want)
}

type release struct {
	Tag  string `json:"tag_name"`
	Name string `json:"name"`
	URL  string `json:"html_url"`
}

func latest(repo string) (*release, error) {
	headers := map[string]string{"Accept": "application/vnd.github+json"}
	if token := covebot.Setting("token"); token != "" {
		headers["Authorization"] = "Bearer " + token
	}
	resp, err := covebot.Fetch(covebot.FetchRequest{URL: "https://api.github.com/repos/" + repo + "/releases/latest", Headers: headers, TimeoutMS: 5000})
	if err != nil {
		return nil, err
	}
	if resp.Status == 404 {
		return nil, nil // no release yet
	}
	if resp.Status != 200 {
		return nil, fmt.Errorf("github answered %d for %s", resp.Status, repo)
	}
	var r release
	if err := json.Unmarshal([]byte(resp.Body), &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// poll checks every repository. The first time a repository is seen its release is only remembered, so adding a
// repository does not announce an old release.
func poll() error {
	channel := covebot.Setting("channel")
	for _, repo := range repos() {
		rel, err := latest(repo)
		if err != nil {
			covebot.Logf("warn", "%v", err)
			continue
		}
		if rel == nil {
			continue
		}
		key := "last:" + repo
		seen, found, err := covebot.KVGet(key)
		if err != nil {
			return err
		}
		if found && seen == rel.Tag {
			continue
		}
		if err := covebot.KVSet(key, rel.Tag); err != nil {
			return err
		}
		if found && channel != "" {
			title := rel.Name
			if title == "" {
				title = rel.Tag
			}
			if _, err := covebot.SendMessage(channel, fmt.Sprintf("New release of %s: %s\n%s", repo, title, rel.URL)); err != nil {
				covebot.Logf("error", "could not post: %v", err)
			}
		}
	}
	return nil
}

func list(ev *covebot.Event) error {
	var lines []string
	for _, repo := range repos() {
		if tag, found, err := covebot.KVGet("last:" + repo); err != nil {
			return err
		} else if found {
			lines = append(lines, repo+" "+tag)
		}
	}
	text := "I have not checked any repository yet."
	if len(lines) > 0 {
		text = "Latest releases:\n" + strings.Join(lines, "\n")
	}
	_, err := covebot.Reply(ev, text)
	return err
}
