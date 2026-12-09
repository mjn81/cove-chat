package marketplace

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Context is what a template can refer to.
type Context struct {
	Username string // the person who used the bot (without @)
	Channel  string // the chat's name
	Args     string // the text after the command
	Name     string // dates bots: the name on the line
	Note     string // dates bots: the note on the line
	Date     string // scheduled bots: the local date, 2006-01-02
	Title    string // rss bots: the item
	Link     string
	Summary  string
	Config   map[string]any
}

var tokenRe = regexp.MustCompile(`\{([a-z_]+(?:\.[a-z0-9_]+)?)(?::([^{}]*))?\}`)

// maxMessageRunes bounds what a template may expand to, below the Bot API's own limit.
const maxMessageRunes = 3500

// Expand fills the tokens of a template:
//
//	{user} @username   {username}   {channel}   {args}   {name}   {note}   {date}   {title}   {link}   {summary}
//	{config.key}       the install's setting
//	{roll} {roll:20}   a die: 1 to the number given in the text (2-1000), or to the default (6)
//	{number:1-6}       a random whole number in the range
//	{pick:a|b|c}       one of the listed words
//	{choose}           one of the options typed after the command, separated by commas or " or "
//
// A token the engine does not know is left as it is. Randomness comes from rnd (a number in [0, n)).
func Expand(tpl string, c Context, rnd func(n int) int) string {
	out := tokenRe.ReplaceAllStringFunc(tpl, func(m string) string {
		sub := tokenRe.FindStringSubmatch(m)
		name, arg := sub[1], sub[2]
		switch name {
		case "user":
			if c.Username == "" {
				return "there"
			}
			return "@" + c.Username
		case "username":
			return c.Username
		case "channel":
			return c.Channel
		case "args":
			return c.Args
		case "name":
			return c.Name
		case "note":
			return c.Note
		case "date":
			return c.Date
		case "title":
			return c.Title
		case "link":
			return c.Link
		case "summary":
			return c.Summary
		case "sides":
			return strconv.Itoa(diceSides(arg, c.Args))
		case "roll":
			return strconv.Itoa(1 + rnd(diceSides(arg, c.Args)))
		case "number":
			lo, hi, ok := parseRange(arg)
			if !ok {
				return m
			}
			return strconv.Itoa(lo + rnd(hi-lo+1))
		case "pick":
			opts := strings.Split(arg, "|")
			return opts[rnd(len(opts))]
		case "choose":
			opts := splitChoices(c.Args)
			if len(opts) == 0 {
				return ""
			}
			return opts[rnd(len(opts))]
		}
		if key, ok := strings.CutPrefix(name, "config."); ok {
			// The admin's own text may use tokens too ("Welcome, {user}"), expanded once, without further config lookups.
			inner := c
			inner.Config = nil
			return Expand(configString(c.Config[key]), inner, rnd)
		}
		return m
	})
	return truncateRunes(out, maxMessageRunes)
}

// diceSides is the number of sides: the first number in the person's text (2-1000), else def, else 6.
func diceSides(def, args string) int {
	sides := 6
	if n, err := strconv.Atoi(def); err == nil && n >= 2 && n <= 1000 {
		sides = n
	}
	if f := strings.Fields(args); len(f) > 0 {
		if n, err := strconv.Atoi(f[0]); err == nil && n >= 2 && n <= 1000 {
			sides = n
		}
	}
	return sides
}

func parseRange(s string) (lo, hi int, ok bool) {
	a, b, found := strings.Cut(s, "-")
	if !found {
		return 0, 0, false
	}
	lo, err1 := strconv.Atoi(strings.TrimSpace(a))
	hi, err2 := strconv.Atoi(strings.TrimSpace(b))
	if err1 != nil || err2 != nil || hi < lo || hi-lo > 1_000_000 {
		return 0, 0, false
	}
	return lo, hi, true
}

func splitChoices(args string) []string {
	args = strings.TrimSpace(args)
	if args == "" {
		return nil
	}
	sep := ","
	if !strings.Contains(args, ",") {
		sep = " or "
	}
	var out []string
	for _, p := range strings.Split(args, sep) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func configString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

func truncateRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}
