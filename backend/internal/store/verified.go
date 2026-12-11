package store

import (
	"errors"
	"fmt"

	"cove/backend/internal/models"
)

// ErrNotBotUser means the account is not a bot, so it cannot carry the verified badge.
var ErrNotBotUser = errors.New("store: not a bot account")

// SetBotVerified sets the verified badge of a bot account and who decided it (models.VerifiedSource*). It reports
// whether the record changed. The badge is only ever written by the server's own code paths: marketplace install,
// package install and the admin toggle; no request body reaches it.
//
// Unless force is set (the admin toggle), an admin's earlier decision wins: a bot an admin marked or unmarked keeps
// that state when an automatic check runs again (an update, the start-up pass).
func (s *Store) SetBotVerified(botID string, verified bool, source string, force bool) (bool, error) {
	u, err := s.GetUser(botID)
	if err != nil {
		return false, err
	}
	if !u.IsBot() {
		return false, ErrNotBotUser
	}
	if !force && u.VerifiedSource == models.VerifiedSourceAdmin {
		return false, nil
	}
	if u.Verified == verified && u.VerifiedSource == source {
		return false, nil
	}
	u.Verified, u.VerifiedSource = verified, source
	if !verified && source != models.VerifiedSourceAdmin {
		u.VerifiedSource = ""
	}
	if err := s.db.SetUser(u); err != nil {
		return false, fmt.Errorf("store: save verified flag of %s: %w", botID, err)
	}
	return true, nil
}

// BackfillVerifiedMarketplaceBots gives the badge to bots installed from the marketplace before the badge existed,
// when the server's catalog is the official one (officialSource). It skips uploaded packages, sub-bots and any bot an
// admin already decided about, and returns how many bots it marked. Run it at start-up; it is idempotent.
func (s *Store) BackfillVerifiedMarketplaceBots(officialSource bool) (int, error) {
	if !officialSource {
		return 0, nil
	}
	bots, err := s.ListAllBots()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, b := range bots {
		if b.MarketplaceID == "" || b.PackageID != "" || b.ParentBotID != "" {
			continue
		}
		u, err := s.GetUser(b.ID)
		if err != nil || !u.IsBot() || u.Verified || u.VerifiedSource != "" {
			continue
		}
		changed, err := s.SetBotVerified(b.ID, true, models.VerifiedSourceMarketplace, false)
		if err != nil {
			return n, err
		}
		if changed {
			n++
		}
	}
	return n, nil
}
