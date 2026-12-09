// Package marketplace is the Bot Marketplace: a signed catalog of ready-made bots published on the official site
// (docs/marketplace.md), and the engine that runs an installed catalog bot inside the server.
//
// A catalog bot is data, never code. Its `definition` is interpreted by a small declarative engine with five kinds
// (commands, welcome, scheduled, rss, poll), so installing one can never make the server run code from the internet.
package marketplace

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"cove/backend/internal/bots"
)

// SchemaVersion is the catalog format this server reads. A catalog with another `schema` is refused.
const SchemaVersion = 1

// DefaultURL is the official catalog.
const DefaultURL = "https://covechat.dev/marketplace/v1/catalog.json"

// Kinds of catalog bot.
const (
	KindCommands  = "commands"
	KindWelcome   = "welcome"
	KindScheduled = "scheduled"
	KindRSS       = "rss"
	KindPoll      = "poll"
)

// Categories a catalog bot may be filed under.
var Categories = []string{"community", "productivity", "fun", "news", "utilities"}

// Config field types.
const (
	FieldString  = "string"
	FieldText    = "text"
	FieldNumber  = "number"
	FieldSelect  = "select"
	FieldChannel = "channel"
	FieldBool    = "bool"
)

// Limits enforced on every catalog entry, so a catalog cannot make the server do unbounded work.
const (
	maxEntries      = 200
	maxConfigFields = 12
	maxCommands     = 12
	maxTemplate     = 2000
	maxReplies      = 40
)

// Catalog is the document at the catalog URL.
type Catalog struct {
	Schema      int     `json:"schema"`
	GeneratedAt string  `json:"generated_at,omitempty"`
	Bots        []Entry `json:"bots"`
}

// Entry is one bot of the catalog.
type Entry struct {
	// ID is a stable reverse-dns style identifier, for example dev.covechat.welcome.
	ID string `json:"id"`
	// Name and Username are the display name and the suggested bot username.
	Name     string `json:"name"`
	Username string `json:"username"`
	Short    string `json:"short"`
	Long     string `json:"long"`
	// Translations holds optional name/short/long (and config labels) per language code (fa, ar, ru, tr).
	Translations     map[string]Translation `json:"translations,omitempty"`
	Author           string                 `json:"author"`
	Version          string                 `json:"version"`
	Category         string                 `json:"category"`
	Avatar           string                 `json:"avatar"`
	MinServerVersion string                 `json:"min_server_version"`
	Kind             string                 `json:"kind"`
	Definition       Definition             `json:"definition"`
}

// Translation is the text of an entry in one language. Config maps a field key (or "key.option" for a select
// option) to its translated label.
type Translation struct {
	Name   string            `json:"name,omitempty"`
	Short  string            `json:"short,omitempty"`
	Long   string            `json:"long,omitempty"`
	Config map[string]string `json:"config,omitempty"`
}

// Definition is what the engine interprets. Which parts are used depends on the kind (docs/marketplace.md).
type Definition struct {
	// Config is the schema of what the installing admin may set.
	Config []Field `json:"config,omitempty"`
	// Commands (kinds commands and poll): text and slash commands with their replies.
	Commands []Command `json:"commands,omitempty"`
	// Template (kinds welcome, scheduled, rss): the message to post.
	Template string `json:"template,omitempty"`
	// Schedule (kind scheduled).
	Schedule *Schedule `json:"schedule,omitempty"`
}

// Option is one choice of a select field.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Field is one setting of an install: string (one line), text (several lines), number, select, channel or bool.
type Field struct {
	Key       string   `json:"key"`
	Type      string   `json:"type"`
	Label     string   `json:"label"`
	Help      string   `json:"help,omitempty"`
	Default   any      `json:"default,omitempty"`
	Required  bool     `json:"required,omitempty"`
	Options   []Option `json:"options,omitempty"`
	Min       *float64 `json:"min,omitempty"`
	Max       *float64 `json:"max,omitempty"`
	MaxLength int      `json:"max_length,omitempty"`
	// Pattern is a Go regular expression a string must match entirely.
	Pattern string `json:"pattern,omitempty"`
}

// Command is one command of a commands or poll bot. People use it as a slash command or as a message that starts with
// ! or / and the command name.
type Command struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Reply is the template answered; Replies is a list of templates of which one is picked at random.
	Reply   string   `json:"reply,omitempty"`
	Replies []string `json:"replies,omitempty"`
	// RequireArgs answers Usage instead when the command is used without text after its name.
	RequireArgs bool   `json:"require_args,omitempty"`
	Usage       string `json:"usage,omitempty"`
	// Lookup names a text config field holding "keywords | answer" lines; the reply is the best match for the text
	// the person typed (an FAQ). NotFound is the template used when nothing matches.
	Lookup   string `json:"lookup,omitempty"`
	NotFound string `json:"not_found,omitempty"`
}

// Schedule describes when a scheduled bot posts. Mode "recurring" posts Template on the days, time and timezone the
// admin chose; mode "dates" posts for every line of the `dates` setting ("MM-DD | Name | note") that falls on the day.
type Schedule struct {
	Mode string `json:"mode"`
}

var (
	idRe       = regexp.MustCompile(`^[a-z0-9]+(\.[a-z0-9][a-z0-9-]*)+$`)
	avatarRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*\.(svg|png)$`)
	fieldKeyRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
	cmdNameRe  = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)
)

// ValidKind reports whether k is a kind this server can run.
func ValidKind(k string) bool {
	switch k {
	case KindCommands, KindWelcome, KindScheduled, KindRSS, KindPoll:
		return true
	}
	return false
}

// ValidateCatalog checks a decoded catalog and returns the entries that are well formed and the problems found with
// the others. A bad entry never hides the good ones.
func ValidateCatalog(c *Catalog) (good []Entry, problems []error) {
	if c.Schema != SchemaVersion {
		return nil, []error{fmt.Errorf("unsupported catalog schema %d", c.Schema)}
	}
	seen := map[string]bool{}
	for i, e := range c.Bots {
		if i >= maxEntries {
			problems = append(problems, errors.New("too many entries"))
			break
		}
		if err := e.Validate(); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", e.ID, err))
			continue
		}
		if seen[e.ID] {
			problems = append(problems, fmt.Errorf("%s: listed twice", e.ID))
			continue
		}
		seen[e.ID] = true
		good = append(good, e)
	}
	return good, problems
}

func runes(s string) int { return utf8.RuneCountInString(s) }

// Validate checks the entry's own fields and its definition.
func (e *Entry) Validate() error {
	switch {
	case !idRe.MatchString(e.ID) || len(e.ID) > 80:
		return errors.New("id must look like dev.example.name")
	case e.Name == "" || runes(e.Name) > 40:
		return errors.New("name must be 1-40 characters")
	case !bots.ValidBotName(e.Username):
		return errors.New("username is not a valid bot name")
	case e.Short == "" || runes(e.Short) > 140:
		return errors.New("short description must be 1-140 characters")
	case runes(e.Long) > 2000:
		return errors.New("long description is too long")
	case e.Author == "" || runes(e.Author) > 60:
		return errors.New("author must be 1-60 characters")
	case !validSemver(e.Version):
		return errors.New("version must be semver (1.2.3)")
	case !contains(Categories, e.Category):
		return errors.New("unknown category")
	case !avatarRe.MatchString(e.Avatar):
		return errors.New("avatar must be a plain .svg or .png file name")
	case e.MinServerVersion != "" && !validSemver(e.MinServerVersion):
		return errors.New("min_server_version must be semver")
	case !ValidKind(e.Kind):
		return fmt.Errorf("unknown kind %q", e.Kind)
	}
	for lang, t := range e.Translations {
		if len(lang) < 2 || len(lang) > 8 || runes(t.Name) > 40 || runes(t.Short) > 140 || runes(t.Long) > 2000 {
			return fmt.Errorf("translation %q is invalid", lang)
		}
	}
	return e.Definition.validate(e.Kind)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func (d *Definition) field(key string) *Field {
	for i := range d.Config {
		if d.Config[i].Key == key {
			return &d.Config[i]
		}
	}
	return nil
}

func (d *Definition) requireField(key string, types ...string) error {
	f := d.field(key)
	if f == nil || !contains(types, f.Type) {
		return fmt.Errorf("this kind needs a %q setting of type %s", key, strings.Join(types, " or "))
	}
	return nil
}

func (d *Definition) validate(kind string) error {
	if len(d.Config) > maxConfigFields {
		return errors.New("too many settings")
	}
	keys := map[string]bool{}
	for i := range d.Config {
		f := &d.Config[i]
		if err := f.validate(); err != nil {
			return fmt.Errorf("setting %q: %w", f.Key, err)
		}
		if keys[f.Key] {
			return fmt.Errorf("setting %q is defined twice", f.Key)
		}
		keys[f.Key] = true
	}
	if runes(d.Template) > maxTemplate {
		return errors.New("template is too long")
	}
	if len(d.Commands) > maxCommands {
		return errors.New("too many commands")
	}
	names := map[string]bool{}
	for _, c := range d.Commands {
		if !cmdNameRe.MatchString(c.Name) || names[c.Name] {
			return fmt.Errorf("command %q is invalid or repeated", c.Name)
		}
		names[c.Name] = true
		if c.Description == "" || runes(c.Description) > 100 {
			return fmt.Errorf("command %q needs a description of at most 100 characters", c.Name)
		}
		if len(c.Replies) > maxReplies || runes(c.Reply) > maxTemplate || runes(c.Usage) > maxTemplate || runes(c.NotFound) > maxTemplate {
			return fmt.Errorf("command %q has text that is too long", c.Name)
		}
		for _, r := range c.Replies {
			if runes(r) > maxTemplate {
				return fmt.Errorf("command %q has a reply that is too long", c.Name)
			}
		}
		if c.Lookup != "" {
			if err := d.requireField(c.Lookup, FieldText); err != nil {
				return fmt.Errorf("command %q: %w", c.Name, err)
			}
		} else if c.Reply == "" && len(c.Replies) == 0 && kind == KindCommands {
			return fmt.Errorf("command %q has no reply", c.Name)
		}
	}
	switch kind {
	case KindCommands:
		if len(d.Commands) == 0 {
			return errors.New("a commands bot needs at least one command")
		}
	case KindPoll:
		if len(d.Commands) != 1 {
			return errors.New("a poll bot needs exactly one command")
		}
	case KindWelcome:
		if d.Template == "" {
			return errors.New("a welcome bot needs a template")
		}
	case KindScheduled:
		if d.Schedule == nil || (d.Schedule.Mode != "recurring" && d.Schedule.Mode != "dates") {
			return errors.New("a scheduled bot needs schedule.mode recurring or dates")
		}
		if d.Template == "" {
			return errors.New("a scheduled bot needs a template")
		}
		if err := d.requireField("time", FieldString); err != nil {
			return err
		}
		if err := d.requireField("timezone", FieldString); err != nil {
			return err
		}
		if d.Schedule.Mode == "dates" {
			return d.requireField("dates", FieldText)
		}
	case KindRSS:
		if d.Template == "" {
			return errors.New("an rss bot needs a template")
		}
		return d.requireField("feed_url", FieldString)
	}
	return nil
}

func (f *Field) validate() error {
	if !fieldKeyRe.MatchString(f.Key) {
		return errors.New("key must be lower case letters, digits and _")
	}
	if f.Label == "" || runes(f.Label) > 80 || runes(f.Help) > 300 {
		return errors.New("label must be 1-80 characters and help at most 300")
	}
	switch f.Type {
	case FieldString, FieldText, FieldNumber, FieldSelect, FieldChannel, FieldBool:
	default:
		return fmt.Errorf("unknown type %q", f.Type)
	}
	if f.Type == FieldSelect {
		if len(f.Options) < 2 || len(f.Options) > 20 {
			return errors.New("a select needs 2-20 options")
		}
		for _, o := range f.Options {
			if o.Value == "" || o.Label == "" {
				return errors.New("select options need a value and a label")
			}
		}
	}
	if f.Pattern != "" {
		if _, err := regexp.Compile("^(?:" + f.Pattern + ")$"); err != nil {
			return errors.New("pattern is not a valid regular expression")
		}
	}
	if f.Default != nil {
		if _, err := f.coerce(f.Default, nil); err != nil {
			return fmt.Errorf("default is not valid: %s", err.Error())
		}
	}
	return nil
}

// ---- Versions ----------------------------------------------------------------------------------------------------- //

func parseSemver(v string) ([3]int, bool) {
	var out [3]int
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || n > 1<<20 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

func validSemver(v string) bool { _, ok := parseSemver(v); return ok }

// CompareVersions returns -1, 0 or 1 as a is older than, equal to or newer than b. Anything that is not
// semver compares as 0.0.0.
func CompareVersions(a, b string) int {
	x, _ := parseSemver(a)
	y, _ := parseSemver(b)
	for i := range x {
		switch {
		case x[i] < y[i]:
			return -1
		case x[i] > y[i]:
			return 1
		}
	}
	return 0
}

// Compatible reports whether a server of version serverVersion may install the entry. A server whose version is
// not semver (a development build) is accepted.
func (e *Entry) Compatible(serverVersion string) bool {
	if e.MinServerVersion == "" || !validSemver(serverVersion) {
		return true
	}
	return CompareVersions(serverVersion, e.MinServerVersion) >= 0
}

// ---- Signature ---------------------------------------------------------------------------------------------------- //

// Signature errors.
var (
	ErrNoPublicKey  = errors.New("marketplace: no public key configured")
	ErrBadSignature = errors.New("marketplace: catalog signature does not match")
)

// ParsePublicKey decodes the marketplace.public_key setting: a raw ed25519 public key in base64 (standard or URL
// alphabet).
func ParsePublicKey(s string) (ed25519.PublicKey, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, ErrNoPublicKey
	}
	raw, err := decodeBase64(s)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, errors.New("marketplace: public key must be 32 bytes in base64")
	}
	return ed25519.PublicKey(raw), nil
}

func decodeBase64(s string) ([]byte, error) {
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if raw, err := enc.DecodeString(s); err == nil {
			return raw, nil
		}
	}
	return nil, errors.New("not base64")
}

// Verify checks the detached signature (catalog.json.sig: the ed25519 signature of the exact catalog bytes, in
// base64) against the public key.
func Verify(pub ed25519.PublicKey, body, sig []byte) error {
	raw, err := decodeBase64(strings.TrimSpace(string(sig)))
	if err != nil || len(raw) != ed25519.SignatureSize || !ed25519.Verify(pub, body, raw) {
		return ErrBadSignature
	}
	return nil
}
