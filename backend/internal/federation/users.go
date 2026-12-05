package federation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"cove/backend/internal/config"
	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

const (
	// maxRemoteUsersPerPeer bounds how many accounts one peer can make this server remember.
	maxRemoteUsersPerPeer = 10_000
	// maxAvatarBytes bounds an avatar copied from a peer.
	maxAvatarBytes = 2 << 20
	// profileTTL is how long a looked-up profile is used before it is read again.
	profileTTL = 10 * time.Minute
	// maxProfileBytes bounds a profile answer.
	maxProfileBytes = 8 << 10
	// maxCustomMsgRunes bounds the status line of a remote profile.
	maxCustomMsgRunes = 200
)

var (
	// remoteIDRe is the shape of any identifier a peer chooses for its own things.
	remoteIDRe    = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	bannerColorRe = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
)

var errInvalidProfile = errors.New("invalid_profile")

// wireUser is a user as one server describes them to another.
type wireUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	// Domain, when sent, must be the signing server's own.
	Domain      string `json:"domain,omitempty"`
	AvatarID    string `json:"avatar_id,omitempty"`
	BannerColor string `json:"banner_color,omitempty"`
	CustomMsg   string `json:"custom_msg,omitempty"`
}

// ValidAddressName reports whether name can be the part before "@" in an address.
func ValidAddressName(name string) bool {
	return store.ValidUsername(name) && !strings.Contains(name, "@") && !store.IsReservedUsername(name)
}

// ParseAddress splits "name@domain". A leading "@" is tolerated, as in "@name@domain".
func ParseAddress(address string) (name, domain string, err error) {
	i := strings.LastIndexByte(address, '@')
	if i <= 0 {
		return "", "", ErrBadAddress
	}
	name = strings.TrimPrefix(strings.TrimSpace(address[:i]), "@")
	domain = strings.ToLower(strings.TrimSpace(address[i+1:]))
	if !ValidAddressName(name) || !config.ValidFederationDomain(domain) {
		return "", "", ErrBadAddress
	}
	return name, domain, nil
}

func cleanText(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError || (unicode.Is(unicode.Cf, r) && r != 0x200c && r != 0x200d) {
			return -1
		}
		return r
	}, s)
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

// validProfile checks what a peer says about one of its users.
func validProfile(domain string, u *wireUser) error {
	if !remoteIDRe.MatchString(u.ID) || !ValidAddressName(u.Username) || (u.Domain != "" && u.Domain != domain) {
		return errInvalidProfile
	}
	if u.AvatarID != "" && !remoteIDRe.MatchString(u.AvatarID) {
		u.AvatarID = ""
	}
	if !bannerColorRe.MatchString(u.BannerColor) {
		u.BannerColor = ""
	}
	u.CustomMsg = cleanText(u.CustomMsg, maxCustomMsgRunes)
	return nil
}

// upsertRemoteUser creates or refreshes the local record of a user of domain. The record's ID is derived from the
// domain and the peer's ID, so a peer can only ever touch records of its own users.
func (s *Service) upsertRemoteUser(ctx context.Context, a *active, p *store.FederationPeer, wu *wireUser) (*models.User, error) {
	if err := validProfile(p.Domain, wu); err != nil {
		return nil, err
	}
	id := store.RemoteUserID(p.Domain, wu.ID)
	u, err := s.deps.Store.GetUser(id)
	if errors.Is(err, db.ErrNotFound) {
		n, err := s.deps.Store.CountRemoteUsers(p.Domain)
		if err != nil {
			return nil, err
		}
		if n >= maxRemoteUsersPerPeer {
			return nil, ErrPeerLimit
		}
		u = &models.User{ID: id, CreatedAt: time.Now().UTC()}
	} else if err != nil {
		return nil, err
	} else if !u.IsRemote() || u.Domain != p.Domain {
		return nil, errInvalidProfile // cannot happen with derived IDs; never overwrite another account
	}
	u.Kind, u.Domain, u.RemoteID = models.UserKindRemote, p.Domain, wu.ID
	u.Username, u.BannerColor, u.CustomMsg = wu.Username, wu.BannerColor, wu.CustomMsg
	u.Status, u.StatusPreference = "offline", "offline"
	u.PwdHash, u.ServerRole = nil, ""
	u.AllowChannelAdds, u.FriendRequestPermission = "nobody", "nobody"
	u.FetchedAt = time.Now().UTC()
	if wu.AvatarID != u.RemoteAvatarID {
		s.replaceAvatar(ctx, a, p, u, wu.AvatarID)
	}
	if err := s.deps.Store.UpdateUser(u); err != nil {
		return nil, err
	}
	return u, nil
}

// validMember checks a member a channel's home describes: one of its own users (no domain) or somebody of another
// server, whose domain must be a well formed one.
func validMember(wu *wireUser) error {
	if wu.Domain != "" {
		if _, d, err := ParseAddress(wu.Username + "@" + wu.Domain); err != nil || d != wu.Domain {
			return errInvalidProfile
		}
	}
	return validProfile(wu.Domain, wu)
}

// vouchedID is the local identifier of the member of origin that the home at domain calls remoteID. It differs from
// RemoteUserID(origin, remoteID), so what a home says about a third server never touches what that server says.
func vouchedID(home, origin, remoteID string) string {
	return store.FederatedID("vouched", home, origin, remoteID)
}

// channelMemberID is the local identifier of a person the home p names in one of its channels.
func (s *Service) channelMemberID(a *active, p *store.FederationPeer, wu *wireUser) string {
	switch wu.Domain {
	case "", p.Domain:
		return store.RemoteUserID(p.Domain, wu.ID)
	case a.settings.Domain:
		return wu.ID // one of this server's own users, by their own ID
	}
	return vouchedID(p.Domain, wu.Domain, wu.ID)
}

// upsertChannelMember creates or refreshes the record of somebody the home p names in one of its channels who is
// not a user of this server. The home's own users are ordinary remote users. Somebody of a third server gets a
// record the home vouches for: it belongs to the home (which alone can change it) and is shown as theirs.
func (s *Service) upsertChannelMember(ctx context.Context, a *active, p *store.FederationPeer, wu *wireUser) (*models.User, error) {
	if err := validMember(wu); err != nil {
		return nil, err
	}
	if wu.Domain == "" || wu.Domain == p.Domain {
		own := *wu
		own.Domain = ""
		return s.upsertRemoteUser(ctx, a, p, &own)
	}
	if wu.Domain == a.settings.Domain {
		return nil, errInvalidProfile // this server describes its own users itself
	}
	id := vouchedID(p.Domain, wu.Domain, wu.ID)
	u, err := s.deps.Store.GetUser(id)
	if errors.Is(err, db.ErrNotFound) {
		n, err := s.deps.Store.CountRemoteUsers(p.Domain)
		if err != nil {
			return nil, err
		}
		if n >= maxRemoteUsersPerPeer {
			return nil, ErrPeerLimit
		}
		u = &models.User{ID: id, CreatedAt: time.Now().UTC()}
	} else if err != nil {
		return nil, err
	} else if !u.IsVouched() || u.Domain != p.Domain {
		return nil, errInvalidProfile
	}
	u.Kind, u.Domain, u.OriginDomain, u.RemoteID = models.UserKindRemote, p.Domain, wu.Domain, wu.ID
	u.Username, u.BannerColor, u.CustomMsg = wu.Username, wu.BannerColor, wu.CustomMsg
	u.Status, u.StatusPreference = "offline", "offline"
	u.PwdHash, u.ServerRole = nil, ""
	u.AllowChannelAdds, u.FriendRequestPermission = "nobody", "nobody"
	u.FetchedAt = time.Now().UTC()
	if err := s.deps.Store.UpdateUser(u); err != nil {
		return nil, err
	}
	return u, nil
}

// replaceAvatar copies the user's new avatar into local storage and removes the old copy. On failure the old one
// stays and the next profile update tries again.
func (s *Service) replaceAvatar(ctx context.Context, a *active, p *store.FederationPeer, u *models.User, remoteID string) {
	old := u.AvatarID
	newID := ""
	if remoteID != "" {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		res, err := s.call(ctx, a, p, http.MethodGet,
			"/fed/v1/avatars/"+url.PathEscape(remoteID)+"?user="+url.QueryEscape(u.RemoteID), nil)
		if err != nil {
			logger.Debugf("federation: avatar from %s: %v", p.Domain, err)
			return
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusOK {
			return
		}
		data, err := io.ReadAll(io.LimitReader(res.Body, maxAvatarBytes+1))
		if err != nil || len(data) > maxAvatarBytes {
			return
		}
		mime := sniffImage(data)
		if mime == "" {
			return
		}
		newID = store.FederatedID("avatar", p.Domain, u.RemoteID, remoteID)
		path, size, err := s.deps.Storage.Save(newID, bytes.NewReader(data))
		if err != nil {
			logger.Warnf("federation: could not store an avatar: %v", err)
			return
		}
		if err := s.deps.Store.SaveFederatedFile(&models.File{
			ID: newID, OwnerID: u.ID, SizeBytes: size, MIMEType: mime, StoragePath: path, UploadedAt: time.Now().UTC(),
		}); err != nil {
			logger.Warnf("federation: could not record an avatar: %v", err)
			return
		}
	}
	u.AvatarID, u.RemoteAvatarID = newID, remoteID
	u.AvatarIDs = nil
	if old != "" && old != newID {
		s.removeFile(old)
	}
}

func sniffImage(data []byte) string {
	switch mime := http.DetectContentType(data); mime {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		return mime
	}
	return ""
}

// removeFile deletes a copied file: its bytes and its record.
func (s *Service) removeFile(id string) {
	f, err := s.deps.Store.GetFile(id)
	if err != nil {
		return
	}
	if err := s.deps.Storage.Delete(f.StoragePath); err != nil {
		logger.Warnf("federation: could not delete a copied file: %v", err)
	}
	if err := s.deps.Store.DeleteFile(id); err != nil {
		logger.Warnf("federation: could not delete a file record: %v", err)
	}
}

// Lookup resolves "name@domain" to the local record of that user, asking their server when needed. The allow and deny
// lists are applied before any request leaves this server.
func (s *Service) Lookup(ctx context.Context, actor *models.User, address string) (*models.User, error) {
	a := s.current()
	if a == nil {
		return nil, ErrDisabled
	}
	name, domain, err := ParseAddress(address)
	if err != nil {
		return nil, err
	}
	if _, err := s.permitted(a, domain); err != nil {
		return nil, err
	}
	if !s.lookupRate.allow(actor.ID) {
		return nil, ErrTooMany
	}
	cached, err := s.deps.Store.FindRemoteUser(domain, name)
	if err == nil && time.Since(cached.FetchedAt) < profileTTL {
		return cached, nil
	}
	p, err := s.peer(ctx, a, domain, false)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	res, err := s.call(ctx, a, p, http.MethodGet, "/fed/v1/users/"+url.PathEscape(name), nil)
	if err != nil {
		if cached != nil {
			return cached, nil
		}
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, ErrUserNotFound
	default:
		return nil, ErrUnreachable
	}
	var wu wireUser
	if err := json.NewDecoder(io.LimitReader(res.Body, maxProfileBytes)).Decode(&wu); err != nil || wu.Username != name {
		return nil, ErrUnreachable
	}
	u, err := s.upsertRemoteUser(ctx, a, p, &wu)
	if err != nil {
		return nil, err
	}
	s.contacted(p)
	s.audit(actor, "federation.user_lookup", name+"@"+domain)
	return u, nil
}
