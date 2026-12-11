package marketplace

import (
	"errors"
	"fmt"
)

// The helpers below let uploaded bot packages (internal/botpkg) reuse the declarative engine: a package's rules.json
// is a kind plus a Definition, validated exactly like a catalog entry's.

// PackagePrefix is the start of the MarketplaceID of an uploaded package's rules, so the marketplace screens and
// catalog updates never treat it as a catalog bot.
const PackagePrefix = "pkg:"

// ValidateRules checks that kind is one the engine runs and that the definition fits it.
func ValidateRules(kind string, d *Definition) error {
	if !ValidKind(kind) {
		return fmt.Errorf("unknown kind %q", kind)
	}
	return d.validate(kind)
}

// MaxSettings is how many settings one bot may ask the admin for.
const MaxSettings = 20

// ValidateFields checks a settings schema: well formed fields with distinct keys.
func ValidateFields(fields []Field) error {
	if len(fields) > MaxSettings {
		return errors.New("too many settings")
	}
	seen := map[string]bool{}
	for i := range fields {
		f := &fields[i]
		if err := f.validate(); err != nil {
			return fmt.Errorf("setting %q: %w", f.Key, err)
		}
		if seen[f.Key] {
			return fmt.Errorf("setting %q is defined twice", f.Key)
		}
		seen[f.Key] = true
	}
	return nil
}
