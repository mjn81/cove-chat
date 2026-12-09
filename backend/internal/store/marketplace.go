package store

import (
	"errors"
	"sort"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

// ErrNotMarketplaceBot means the bot has no marketplace install record (an ordinary bot, or one already removed).
var ErrNotMarketplaceBot = errors.New("store: not a marketplace bot")

// GetMarketplaceInstall loads the install record of a marketplace bot.
func (s *Store) GetMarketplaceInstall(botID string) (*models.MarketplaceInstall, error) {
	var in models.MarketplaceInstall
	if err := s.db.GetKey(db.MarketplaceKey(botID), &in); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return nil, ErrNotMarketplaceBot
		}
		return nil, err
	}
	return &in, nil
}

// SaveMarketplaceInstall writes the install record of a marketplace bot.
func (s *Store) SaveMarketplaceInstall(in *models.MarketplaceInstall) error {
	in.UpdatedAt = time.Now().UTC()
	return s.db.SetKey(db.MarketplaceKey(in.BotID), in)
}

// ListMarketplaceInstalls returns every marketplace install, oldest first.
func (s *Store) ListMarketplaceInstalls() ([]*models.MarketplaceInstall, error) {
	rows, err := s.db.ScanJSON(db.MarketplacePrefix(), func() any { return &models.MarketplaceInstall{} })
	if err != nil {
		return nil, err
	}
	out := make([]*models.MarketplaceInstall, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.(*models.MarketplaceInstall))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].InstalledAt.Equal(out[j].InstalledAt) {
			return out[i].BotID < out[j].BotID
		}
		return out[i].InstalledAt.Before(out[j].InstalledAt)
	})
	return out, nil
}
