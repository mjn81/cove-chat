package marketplace

import (
	"strconv"
	"strings"
	"time"

	"cove/backend/internal/models"
)

// dayMatches reports whether the "days" setting ("daily", "weekdays", "weekends" or a day such as "mon") includes d.
func dayMatches(setting string, d time.Weekday) bool {
	switch strings.ToLower(setting) {
	case "", "daily":
		return true
	case "weekdays":
		return d != time.Saturday && d != time.Sunday
	case "weekends":
		return d == time.Saturday || d == time.Sunday
	}
	return strings.ToLower(setting) == strings.ToLower(d.String()[:3])
}

// slotOf returns the moment today's post is due in the install's timezone, and its key. ok is false while it is not
// due yet or is more than lateWindow past.
func slotOf(cfg map[string]any, now time.Time) (due time.Time, key string, ok bool) {
	loc := time.UTC
	if tz, _ := cfg["timezone"].(string); tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		}
	}
	local := now.In(loc)
	hh, mm := 9, 0
	if t, _ := cfg["time"].(string); timeRe.MatchString(t) {
		hh, _ = strconv.Atoi(t[:2])
		mm, _ = strconv.Atoi(t[3:])
	}
	due = time.Date(local.Year(), local.Month(), local.Day(), hh, mm, 0, 0, loc)
	if local.Before(due) || local.Sub(due) > lateWindow {
		return due, "", false
	}
	return due, due.Format("2006-01-02T15:04"), true
}

// runScheduled posts a scheduled bot's message when its time has come. The slot is recorded before anything is sent,
// so a message goes out at most once per slot even if this pass runs twice.
func (e *Engine) runScheduled(in *models.MarketplaceInstall, def *Definition, now time.Time) {
	due, slot, ok := slotOf(in.Config, now)
	if !ok || in.State.LastRun >= slot || def.Schedule == nil {
		return
	}
	local := due
	var posts []Context
	days, _ := in.Config["days"].(string)
	switch def.Schedule.Mode {
	case "recurring":
		if !dayMatches(days, local.Weekday()) {
			return
		}
		posts = append(posts, Context{Date: local.Format("2006-01-02")})
	case "dates":
		text, _ := in.Config["dates"].(string)
		for _, line := range strings.Split(text, "\n") {
			if dl, ok := parseDateLine(line); ok && dl.Month == local.Month() && dl.Day == local.Day() {
				posts = append(posts, Context{Name: dl.Name, Note: dl.Note, Date: local.Format("2006-01-02")})
			}
		}
	}
	targets := e.targets(in)
	if len(targets) == 0 {
		return
	}
	// Claim the slot. Another pass that already took it wins.
	cur, err := e.Store.GetMarketplaceInstall(in.BotID)
	if err != nil || cur.State.LastRun >= slot {
		return
	}
	cur.State.LastRun = slot
	if err := e.Store.SaveMarketplaceInstall(cur); err != nil {
		return
	}
	for _, p := range posts {
		p.Config = in.Config
		for _, ch := range targets {
			p.Channel = e.channelName(ch)
			e.say(in.BotID, ch, Expand(def.Template, p, e.rnd), "")
		}
	}
}
