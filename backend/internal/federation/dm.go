package federation

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"cove/backend/internal/crypto"
	"cove/backend/internal/models"
)

// OpenDM returns the direct message between a local user and a user of another server, creating it first when there
// is none. This server makes the channel key; the other one receives it, wrapped for its encryption key, with the
// first message.
func (s *Service) OpenDM(ctx context.Context, creator, remote *models.User) (*models.Channel, bool, error) {
	a := s.current()
	if a == nil {
		return nil, false, ErrDisabled
	}
	if !remote.IsRemote() || creator.IsRemote() || creator.IsBot() || !ValidAddressName(creator.Username) {
		return nil, false, ErrBadAddress
	}
	channels, err := s.deps.Store.ListUserChannels(creator.ID)
	if err != nil {
		return nil, false, err
	}
	for _, ch := range channels {
		if ch.FedDomain != remote.Domain {
			continue
		}
		if uc, err := s.deps.Store.GetUserChannel(remote.ID, ch.ID); err == nil && uc.Status == models.StatusActive {
			return ch, false, nil
		}
	}
	// A peer that cannot be reached right now is fine as long as its keys are known: messages wait.
	if _, err := s.peer(ctx, a, remote.Domain, false); err != nil {
		return nil, false, err
	}
	key, err := crypto.GenerateAES256Key()
	if err != nil {
		return nil, false, err
	}
	sealed, err := crypto.EncryptAES256GCM(s.deps.KEK, key)
	if err != nil {
		return nil, false, err
	}
	id := uuid.NewString()
	ch := &models.Channel{
		ID: id, IsPrivate: true, CreatorID: creator.ID, AESKeyEncrypted: sealed, CreatedAt: time.Now().UTC(),
		FedDomain: remote.Domain, FedConvID: id,
	}
	if err := s.deps.Store.CreateChannelWithMembers(ch, []string{creator.ID, remote.ID}); err != nil {
		return nil, false, errors.Join(errors.New("federation: create conversation"), err)
	}
	s.audit(creator, "federation.dm_opened", remote.Domain+" channel="+ch.ID)
	return ch, true, nil
}
