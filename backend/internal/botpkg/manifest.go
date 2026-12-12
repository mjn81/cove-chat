// Package botpkg reads and validates bot packages: the .covebot files server admins upload
// (docs/design/bot-packages.md). A package is a zip with a manifest, optional declarative rules, optional WebAssembly
// code and an avatar. Nothing in a package is trusted: every size, name and field is checked here before the server
// stores or runs anything.
package botpkg

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"cove/backend/internal/bots"
	"cove/backend/internal/marketplace"
	"cove/backend/internal/models"
)

// SchemaVersion is the manifest format this server reads.
const SchemaVersion = 1

// Kinds of package.
const (
	KindRules     = models.PackageKindRules
	KindWasm      = models.PackageKindWasm
	KindRulesWasm = models.PackageKindRulesWasm
)

// Events a code bot may ask to receive.
const (
	EventMessages   = "messages"
	EventMentions   = "mentions"
	EventCommands   = "commands"
	EventMemberJoin = "member_join"
	EventReactions  = "reactions"
	EventSchedule   = "schedule"
)

// Actions a code bot may ask to take.
const (
	ActionSendMessage      = "send_message"
	ActionReact            = "react"
	ActionEditOwnMessages  = "edit_own_messages"
	ActionDeleteOwnMessage = "delete_own_messages"
	ActionManagePins       = "manage_pins"
	ActionCreateSubBots    = "create_sub_bots"
)

// AllEvents and AllActions list every valid value, in the order the permission screen shows them.
var (
	AllEvents  = []string{EventMessages, EventMentions, EventCommands, EventMemberJoin, EventReactions, EventSchedule}
	AllActions = []string{ActionSendMessage, ActionReact, ActionEditOwnMessages, ActionDeleteOwnMessage, ActionManagePins, ActionCreateSubBots}
)

// Absolute bounds on what a manifest may ask for; the server's policy caps it further.
const (
	maxEvents       = 6
	maxActions      = 6
	maxHosts        = 10
	maxStorageKB    = 102400
	maxCommands     = 25
	maxCommandOpts  = 5
	maxDescription  = 280
	MaxLimitCallMS  = 60000
	MaxLimitMemory  = 1024
	MaxLimitCalls   = 6000
	MaxLimitCPU     = 60
	MaxLimitHTTP    = 600
	maxManifestSize = 64 << 10
)

// Manifest is manifest.json. Unknown fields are an error, so a typo never silently drops a permission.
type Manifest struct {
	// Schema is the manifest format version (1).
	Schema int `json:"schema"`
	// ID is a stable reverse-DNS identifier (dev.example.echo). It never changes between versions.
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Homepage    string `json:"homepage,omitempty"`
	// Cove is the oldest server version the package works with (semver). Empty means any.
	Cove string `json:"cove,omitempty"`
	// Avatar is the path of a square PNG inside the package.
	Avatar string `json:"avatar,omitempty"`
	// Username is the suggested bot username; the admin may change it.
	Username string `json:"username,omitempty"`
	// Kind is "rules", "wasm" or "rules+wasm".
	Kind        string      `json:"kind"`
	Permissions Permissions `json:"permissions"`
	Limits      *Limits     `json:"limits,omitempty"`
	Commands    []Command   `json:"commands,omitempty"`
	Settings    []Setting   `json:"settings,omitempty"`
}

// Permissions is everything a code bot asks the admin to approve.
type Permissions struct {
	Events  []string `json:"events,omitempty"`
	Actions []string `json:"actions,omitempty"`
	Network *Network `json:"network,omitempty"`
	Storage *Storage `json:"storage,omitempty"`
}

// Network lists the hosts http_fetch may call (https, port 443, hostnames only). An entry may start with "*." to
// cover every subdomain of a registered domain ("*.googleusercontent.com"); it never covers the domain itself.
type Network struct {
	Allow []string `json:"allow,omitempty"`
}

// Storage is the size of the bot's private key-value store.
type Storage struct {
	MaxKB int `json:"max_kb,omitempty"`
}

// Limits are the resource limits the package asks for. Zero means "use the server default". The server grants the
// smaller of what is asked and its own maximum.
type Limits struct {
	CallMS          int `json:"call_ms,omitempty"`
	MemoryMB        int `json:"memory_mb,omitempty"`
	CallsPerMinute  int `json:"calls_per_minute,omitempty"`
	CPUSecPerMinute int `json:"cpu_sec_per_minute,omitempty"`
	HTTPPerMinute   int `json:"http_per_minute,omitempty"`
}

// Command is a slash command the bot registers.
type Command struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Options     []CommandOption `json:"options,omitempty"`
}

// CommandOption is one argument of a command: string, integer or boolean.
type CommandOption struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Required    bool   `json:"required,omitempty"`
	// Sensitive hides the value in the chat line that shows the command ("•••"); the bot still receives it.
	Sensitive bool `json:"sensitive,omitempty"`
}

// Setting is one setting the admin fills in at install: the marketplace field schema plus Secret. A secret setting
// (an API key) is never shown again after it is saved.
type Setting struct {
	marketplace.Field
	Secret bool `json:"secret,omitempty"`
}

var (
	idRe       = regexp.MustCompile(`^[a-z0-9]+(\.[a-z0-9][a-z0-9-]*)+$`)
	semverRe   = regexp.MustCompile(`^\d{1,6}\.\d{1,6}\.\d{1,6}$`)
	cmdNameRe  = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)
	optNameRe  = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)
	avatarRe   = regexp.MustCompile(`^(assets/)?[a-z0-9][a-z0-9_.-]{0,60}\.png$`)
	hostRe     = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{0,61}[a-z0-9]$`)
	reservedRe = regexp.MustCompile(`^(help|start)$`)
)

// FieldError says which manifest field is wrong and why.
type FieldError struct {
	Field string
	Msg   string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Msg }

func bad(field, format string, args ...any) error {
	return &FieldError{Field: field, Msg: fmt.Sprintf(format, args...)}
}

func runes(s string) int { return utf8.RuneCountInString(s) }

// ParseManifest decodes manifest.json strictly (one JSON object, no unknown fields, no trailing data) and validates it.
func ParseManifest(raw []byte) (*Manifest, error) {
	if len(raw) > maxManifestSize {
		return nil, bad("manifest.json", "is larger than %d KB", maxManifestSize>>10)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return nil, bad("manifest.json", "is not valid: %s", err.Error())
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, bad("manifest.json", "has data after the JSON object")
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return &m, nil
}

// HasCode reports whether the package carries bot.wasm.
func (m *Manifest) HasCode() bool { return m.Kind == KindWasm || m.Kind == KindRulesWasm }

// HasRules reports whether the package carries rules.json.
func (m *Manifest) HasRules() bool { return m.Kind == KindRules || m.Kind == KindRulesWasm }

// Validate checks every field.
func (m *Manifest) Validate() error {
	switch {
	case m.Schema != SchemaVersion:
		return bad("schema", "must be %d", SchemaVersion)
	case !idRe.MatchString(m.ID) || len(m.ID) > 80:
		return bad("id", "must look like dev.example.name (lower case, at most 80 characters)")
	case m.Name == "" || runes(m.Name) > 40 || hasControl(m.Name):
		return bad("name", "must be 1-40 characters")
	case !semverRe.MatchString(m.Version):
		return bad("version", "must be semver like 1.2.3")
	case m.Description == "" || runes(m.Description) > maxDescription || hasControl(strings.ReplaceAll(m.Description, "\n", " ")):
		return bad("description", "must be 1-%d characters", maxDescription)
	case m.Author == "" || runes(m.Author) > 60 || hasControl(m.Author):
		return bad("author", "must be 1-60 characters")
	case m.Cove != "" && !semverRe.MatchString(m.Cove):
		return bad("cove", "must be a server version like 0.12.0")
	case m.Username != "" && !bots.ValidBotName(m.Username):
		return bad("username", "is not a valid bot name (letters, digits and _)")
	case m.Avatar != "" && !avatarRe.MatchString(m.Avatar):
		return bad("avatar", "must be a .png file name at the top level or in assets/")
	}
	if m.Homepage != "" {
		u, err := url.Parse(m.Homepage)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || len(m.Homepage) > 200 {
			return bad("homepage", "must be an https address of at most 200 characters")
		}
	}
	switch m.Kind {
	case KindRules, KindWasm, KindRulesWasm:
	default:
		return bad("kind", `must be "rules", "wasm" or "rules+wasm"`)
	}
	if err := m.validatePermissions(); err != nil {
		return err
	}
	if err := m.validateLimits(); err != nil {
		return err
	}
	if err := m.validateCommands(); err != nil {
		return err
	}
	return m.validateSettings()
}

func hasControl(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func (m *Manifest) validatePermissions() error {
	p := &m.Permissions
	if !m.HasCode() {
		// Declarative rules run in the server's own engine with a fixed, minimal set of rights per kind.
		if len(p.Events) > 0 || len(p.Actions) > 0 || p.Network != nil || p.Storage != nil {
			return bad("permissions", "a rules package does not ask for permissions; they are fixed by its kind")
		}
		if m.Limits != nil {
			return bad("limits", "a rules package has no resource limits to ask for")
		}
		return nil
	}
	if err := enumList("permissions.events", p.Events, AllEvents, maxEvents); err != nil {
		return err
	}
	if err := enumList("permissions.actions", p.Actions, AllActions, maxActions); err != nil {
		return err
	}
	if p.Network != nil {
		if len(p.Network.Allow) > maxHosts {
			return bad("permissions.network.allow", "has more than %d hosts", maxHosts)
		}
		seen := map[string]bool{}
		for _, h := range p.Network.Allow {
			if why := ValidAllowHost(h); why != "" {
				return bad("permissions.network.allow", "%q %s", h, why)
			}
			if seen[h] {
				return bad("permissions.network.allow", "%q is listed twice", h)
			}
			seen[h] = true
		}
	}
	if p.Storage != nil && (p.Storage.MaxKB < 0 || p.Storage.MaxKB > maxStorageKB) {
		return bad("permissions.storage.max_kb", "must be 0..%d", maxStorageKB)
	}
	return nil
}

func enumList(field string, got, valid []string, max int) error {
	if len(got) > max {
		return bad(field, "has too many entries")
	}
	seen := map[string]bool{}
	for _, v := range got {
		if !contains(valid, v) {
			return bad(field, "%q is not one of %s", v, strings.Join(valid, ", "))
		}
		if seen[v] {
			return bad(field, "%q is listed twice", v)
		}
		seen[v] = true
	}
	return nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func (m *Manifest) validateLimits() error {
	l := m.Limits
	if l == nil {
		return nil
	}
	check := func(name string, v, max int) error {
		if v < 0 || v > max {
			return bad("limits."+name, "must be 0..%d", max)
		}
		return nil
	}
	for _, c := range []struct {
		name   string
		v, max int
	}{
		{"call_ms", l.CallMS, MaxLimitCallMS}, {"memory_mb", l.MemoryMB, MaxLimitMemory},
		{"calls_per_minute", l.CallsPerMinute, MaxLimitCalls}, {"cpu_sec_per_minute", l.CPUSecPerMinute, MaxLimitCPU},
		{"http_per_minute", l.HTTPPerMinute, MaxLimitHTTP},
	} {
		if err := check(c.name, c.v, c.max); err != nil {
			return err
		}
	}
	return nil
}

func (m *Manifest) validateCommands() error {
	if len(m.Commands) > 0 && m.Kind == KindRules {
		return bad("commands", "a rules package defines its commands in rules.json")
	}
	if len(m.Commands) > maxCommands {
		return bad("commands", "has more than %d commands", maxCommands)
	}
	seen := map[string]bool{}
	for i, c := range m.Commands {
		f := fmt.Sprintf("commands[%d]", i)
		if !cmdNameRe.MatchString(c.Name) || reservedRe.MatchString(c.Name) || seen[c.Name] {
			return bad(f+".name", "must be 1-32 lower case letters, digits, - or _, not reserved and not repeated")
		}
		seen[c.Name] = true
		if c.Description == "" || runes(c.Description) > 100 || hasControl(c.Description) {
			return bad(f+".description", "must be 1-100 characters")
		}
		if len(c.Options) > maxCommandOpts {
			return bad(f+".options", "has more than %d options", maxCommandOpts)
		}
		names := map[string]bool{}
		for j, o := range c.Options {
			of := fmt.Sprintf("%s.options[%d]", f, j)
			if !optNameRe.MatchString(o.Name) || names[o.Name] {
				return bad(of+".name", "must be 1-32 lower case letters, digits or _ and not repeated")
			}
			names[o.Name] = true
			if o.Description == "" || runes(o.Description) > 100 || hasControl(o.Description) {
				return bad(of+".description", "must be 1-100 characters")
			}
			switch o.Type {
			case models.OptionString, models.OptionInteger, models.OptionBoolean:
			default:
				return bad(of+".type", `must be "string", "integer" or "boolean"`)
			}
		}
	}
	return nil
}

func (m *Manifest) validateSettings() error {
	fields := make([]marketplace.Field, len(m.Settings))
	for i, s := range m.Settings {
		fields[i] = s.Field
		if s.Secret {
			if m.Kind == KindRules {
				return bad("settings", "%q is secret, but rules cannot use secret settings", s.Key)
			}
			if s.Type != marketplace.FieldString {
				return bad("settings", "%q is secret, so it must be a one line string", s.Key)
			}
		}
	}
	if err := marketplace.ValidateFields(fields); err != nil {
		return bad("settings", "%s", err.Error())
	}
	return nil
}

// Rules is rules.json: a marketplace kind and its definition, the same schema as a catalog entry.
type Rules struct {
	Kind       string                 `json:"kind"`
	Definition marketplace.Definition `json:"definition"`
}

// ParseRules decodes rules.json strictly and validates it against the engine.
func ParseRules(raw []byte) (*Rules, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var r Rules
	if err := dec.Decode(&r); err != nil {
		return nil, bad("rules.json", "is not valid: %s", err.Error())
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, bad("rules.json", "has data after the JSON object")
	}
	if err := marketplace.ValidateRules(r.Kind, &r.Definition); err != nil {
		return nil, bad("rules.json", "%s", err.Error())
	}
	return &r, nil
}

// SettingsDefinition is the full settings schema of the package as a marketplace definition: the manifest's settings
// plus the settings its rules ask for. Duplicates between the two are refused by CheckSettings.
func (m *Manifest) SettingsDefinition(rules *Rules) marketplace.Definition {
	def := marketplace.Definition{}
	for _, s := range m.Settings {
		def.Config = append(def.Config, s.Field)
	}
	if rules != nil {
		def.Config = append(def.Config, rules.Definition.Config...)
	}
	return def
}

// SecretKeys returns the keys of the secret settings.
func (m *Manifest) SecretKeys() map[string]bool {
	out := map[string]bool{}
	for _, s := range m.Settings {
		if s.Secret {
			out[s.Key] = true
		}
	}
	return out
}

// CheckSettings makes sure the manifest and the rules do not both define the same setting key, and that the total
// stays within MaxSettings.
func (m *Manifest) CheckSettings(rules *Rules) error {
	seen := map[string]bool{}
	for _, s := range m.Settings {
		seen[s.Key] = true
	}
	if rules != nil {
		for _, f := range rules.Definition.Config {
			if seen[f.Key] {
				return bad("settings", "%q is defined in both manifest.json and rules.json", f.Key)
			}
			seen[f.Key] = true
		}
	}
	if len(seen) > marketplace.MaxSettings {
		return bad("settings", "more than %d settings in total", marketplace.MaxSettings)
	}
	return nil
}

// Scopes returns the install scopes the bot is given in every chat it is added to: the least its approved events and
// actions need.
func Scopes(perm models.BotPermissions) []string {
	has := func(list []string, v string) bool { return contains(list, v) }
	var out []string
	if has(perm.Events, EventMessages) || has(perm.Events, EventMentions) || has(perm.Events, EventCommands) || has(perm.Events, EventReactions) {
		out = append(out, models.ScopeMessagesRead)
	}
	if len(perm.Actions) > 0 {
		out = append(out, models.ScopeMessagesSend)
	}
	if has(perm.Events, EventMemberJoin) {
		out = append(out, models.ScopeMembersRead)
	}
	if len(out) == 0 {
		out = []string{models.ScopeMessagesSend}
	}
	sort.Strings(out)
	return out
}

// PermissionsOf converts the manifest's permissions to the stored form.
func (m *Manifest) PermissionsOf() models.BotPermissions {
	out := models.BotPermissions{Events: []string{}, Actions: []string{}, NetworkAllow: []string{}}
	if !m.HasCode() {
		return out
	}
	out.Events = append(out.Events, m.Permissions.Events...)
	out.Actions = append(out.Actions, m.Permissions.Actions...)
	if m.Permissions.Network != nil {
		out.NetworkAllow = append(out.NetworkAllow, m.Permissions.Network.Allow...)
	}
	if m.Permissions.Storage != nil {
		out.StorageKB = m.Permissions.Storage.MaxKB
	}
	return out
}

// Diff says what a new version asks for that the approved set does not already cover. An empty result means the
// update needs no new approval.
type Diff struct {
	Events  []string `json:"events"`
	Actions []string `json:"actions"`
	Network []string `json:"network_allow"`
	// StorageKB is the new storage size when it grew, else 0.
	StorageKB int `json:"storage_kb"`
}

// Empty reports whether nothing new is asked.
func (d Diff) Empty() bool {
	return len(d.Events) == 0 && len(d.Actions) == 0 && len(d.Network) == 0 && d.StorageKB == 0
}

// DiffPermissions compares what a package asks for with what was approved.
func DiffPermissions(approved, asked models.BotPermissions) Diff {
	d := Diff{Events: []string{}, Actions: []string{}, Network: []string{}}
	add := func(have, want []string) []string {
		var out []string
		for _, w := range want {
			if !contains(have, w) {
				out = append(out, w)
			}
		}
		if out == nil {
			out = []string{}
		}
		return out
	}
	d.Events = add(approved.Events, asked.Events)
	d.Actions = add(approved.Actions, asked.Actions)
	d.Network = add(approved.NetworkAllow, asked.NetworkAllow)
	if asked.StorageKB > approved.StorageKB {
		d.StorageKB = asked.StorageKB
	}
	return d
}

// CommandsFor returns the slash commands to register for the manifest's own commands.
func (m *Manifest) CommandsFor(botID string) []*models.BotCommand {
	var out []*models.BotCommand
	for _, c := range m.Commands {
		bc := &models.BotCommand{BotID: botID, Name: c.Name, Description: c.Description}
		for _, o := range c.Options {
			bc.Options = append(bc.Options, models.CommandOption{Name: o.Name, Description: o.Description, Type: o.Type, Required: o.Required, Sensitive: o.Sensitive})
		}
		out = append(out, bc)
	}
	return out
}
