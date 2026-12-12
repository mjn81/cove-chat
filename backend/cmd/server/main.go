// Cove API
//
//	@title          Cove API
//	@version        0.1.0
//	@description    Self-hosted, end-to-end encrypted communication platform.
//	@termsOfService http://cove-chat.local/terms
//
//	@contact.name  Cove Support
//	@contact.url   https://github.com/cove/backend/cove-chat
//
//	@license.name Cove Community License 1.0
//	@license.url  https://github.com/cove-suite/cove-chat/blob/main/LICENSE
//
//	@host		localhost:4000
//	@BasePath /
//
//	@securityDefinitions.apikey BearerAuth
//	@in                         header
//	@name                       Authorization
//	@description               Format: Bearer <token>
//
//	@securityDefinitions.apikey BotAuth
//	@in                         header
//	@name                       Authorization
//	@description               Bot tier: "Bot <bot_id>.<secret>". Accepted only on /api/bots/me/... and the interaction callback.

package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	_ "cove/backend/docs" // Swagger generated docs — run 'swag init' to regenerate

	"cove/backend/internal/api"
	"cove/backend/internal/apistd"
	"cove/backend/internal/auth"
	"cove/backend/internal/backends"
	"cove/backend/internal/botrt"
	"cove/backend/internal/bots"
	"cove/backend/internal/calls"
	"cove/backend/internal/captcha"
	"cove/backend/internal/cluster"
	"cove/backend/internal/clusternode"
	"cove/backend/internal/config"
	"cove/backend/internal/crypto"
	"cove/backend/internal/db"
	badgerengine "cove/backend/internal/db/engine/badger"
	"cove/backend/internal/federation"
	"cove/backend/internal/geoip"
	"cove/backend/internal/gifs"
	"cove/backend/internal/linkpreview"
	"cove/backend/internal/logger"
	"cove/backend/internal/marketplace"
	"cove/backend/internal/mediarouter"
	"cove/backend/internal/memory"
	"cove/backend/internal/middleware"
	"cove/backend/internal/models"
	"cove/backend/internal/observe"
	"cove/backend/internal/push"
	"cove/backend/internal/retention"
	"cove/backend/internal/rtc"
	"cove/backend/internal/store"
	"cove/backend/internal/version"
	"cove/backend/internal/ws"
	httpSwagger "github.com/swaggo/http-swagger"
)

// fitMemory sizes password hashing and the embedded database's buffers to the memory the process may use.
func fitMemory() {
	budget := memory.Budget()
	p := memory.For(budget, runtime.NumCPU())
	crypto.LimitHashing(p.Hashes, p.Small)
	badgerengine.Compact = p.Small
	if p.SoftLimit > 0 && os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(p.SoftLimit)
	}
	if p.Small {
		logger.Infof("memory: %d MiB available, using small buffers and %d password hash(es) at a time", budget>>20, p.Hashes)
	}
}

func main() {
	// ── 1. Load config ────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("Config load failed: %v", err)
	}
	middleware.TrustProxyHeaders = cfg.Server.TrustProxyHeaders
	// Before the first password hash and before any database is opened.
	fitMemory()

	if err := backends.ValidateConfig(cfg); err != nil {
		logger.Fatalf("%v", err)
	}

	// "cove-server repair" must run before the database is opened, because a damaged table makes opening it fail.
	if len(os.Args) >= 2 && os.Args[1] == "repair" {
		if cfg.Database.Driver != config.DriverBadger {
			logger.Info("repair: database.driver is \"" + cfg.Database.Driver + "\"; table repair only applies to the embedded BadgerDB, nothing was changed")
			os.Exit(0)
		}
		os.Exit(runRepair(cfg.Database.Path + "/main"))
	}
	// Copying data between backends needs the master password's key, not a running server.
	if len(os.Args) >= 2 && (os.Args[1] == "migrate-db" || os.Args[1] == "migrate-files") {
		os.Exit(runMigrate(cfg, os.Args[1], os.Args[2:]))
	}

	// ── 2. Derive KEK ─────────────────────────────────────────────────────
	kek := crypto.DeriveKEK(cfg.Security.MasterPassword)

	// ── 2b. Cluster (several servers behind one address) ──────────────────
	// Without cluster.redis_url there is no Redis connection and this server is on its own. The one-off restore
	// command works on a stopped cluster and does not join it.
	var node *cluster.Node
	if restoring := len(os.Args) >= 2 && os.Args[1] == "restore"; cfg.Cluster.Enabled() && !restoring {
		node = connectCluster(cfg, kek)
		defer func() { _ = node.Close() }()
	}

	// ── 3. Open the database (BadgerDB or PostgreSQL) ─────────────────────
	// A damaged embedded table file would stop the server from starting at all, so it is repaired first and the
	// admins are told once the chat is up. OpenDatabase also refuses to start on an empty database when the other
	// backend still holds the data.
	database, repaired, err := backends.OpenDatabase(context.Background(), cfg, kek)
	if err != nil {
		logger.Fatalf("Database open failed: %v", err)
	}
	if len(repaired.Removed) > 0 {
		logger.Warnf("database repaired automatically: removed %s; original kept in %s",
			strings.Join(repaired.Removed, ", "), repaired.BackupDir)
	}
	// A database written before the members-by-channel index existed gets it built once; every start checks the marker.
	if err := database.EnsureMemberIndex(); err != nil {
		logger.Fatalf("Database index build failed: %v", err)
	}
	dbName, filesName := backends.Describe(cfg)
	logger.Infof("storage: database=%s files=%s", dbName, filesName)
	defer func() {
		_ = database.Close()
	}()

	// ── 5. App layers ──────────────────────────────────────────────────────
	dataStore := store.New(database)

	// "server restore <file>" loads an admin-panel backup into an empty
	// database and exits. The archive passphrase comes from the environment so
	// it never lands in shell history or the process list.
	if len(os.Args) >= 3 && os.Args[1] == "restore" {
		os.Exit(runRestore(dataStore, os.Args[2], len(os.Args) > 3 && os.Args[3] == "--force"))
	}
	tokenTTL := time.Duration(cfg.Security.TokenExpireHours) * time.Hour
	// One-off writes made at start-up. Nodes of a cluster that start together take turns.
	startupWrites := func() error {
		// Users who stacked several reactions on one message before the one-reaction rule keep their newest.
		if n, err := dataStore.MigrateReactionsOnePerUser(); err != nil {
			logger.Warnf("reactions: one-per-user migration failed: %v", err)
		} else if n > 0 {
			logger.Infof("reactions: dropped %d extra reaction(s) so each user has one per message", n)
		}
		// The old "admin" role (panel without bot installs) became "moderator"; admins are promoted again by the owner.
		if n, err := dataStore.MigrateAdminsToModerators(); err != nil {
			logger.Warnf("roles: admin to moderator migration failed: %v", err)
		} else if n > 0 {
			logger.Infof("roles: %d existing admin(s) are now moderators; the owner can make admins again in Server admin > Team", n)
		}
		// Files and messages written before File.MessageID existed are linked once.
		if n, err := dataStore.BackfillFileMessages(kek); err != nil {
			logger.Warnf("files: could not link existing files to their messages: %v", err)
		} else if n > 0 {
			logger.Infof("files: linked %d existing files to their messages", n)
		}
		// Bots installed from the marketplace before the verified badge existed get it when this server's catalog is
		// the official one. A custom catalog URL never does, and an admin's own decision is kept.
		officialCatalog := cfg.Marketplace.URL == "" || cfg.Marketplace.URL == marketplace.DefaultURL
		if n, err := dataStore.BackfillVerifiedMarketplaceBots(officialCatalog); err != nil {
			logger.Warnf("verified: could not mark marketplace bots: %v", err)
		} else if n > 0 {
			logger.Infof("verified: marked %d marketplace bot(s) from the official catalog as verified", n)
		}
		// Audit entries written before the hash chain existed are linked once, oldest first.
		if n, err := dataStore.ChainAudit(); err != nil {
			logger.Warnf("audit: could not chain existing entries: %v", err)
		} else if n > 0 {
			logger.Infof("audit: linked %d existing entries into the hash chain", n)
		}
		// Registration invites declared in config.toml are mirrored into the DB,
		// and a configured owner_username can reclaim ownership (lost-login recovery).
		var inviteSpecs []models.InviteSpec
		for _, inv := range cfg.Registration.Invites {
			spec := models.InviteSpec{Code: inv.Code, Note: inv.Note, MaxUses: inv.MaxUses}
			if inv.ExpiresAt != "" {
				if t, perr := time.Parse(time.RFC3339, inv.ExpiresAt); perr == nil {
					spec.ExpiresAt = &t
				}
			}
			inviteSpecs = append(inviteSpecs, spec)
		}
		if err := dataStore.SeedConfigInvites(inviteSpecs); err != nil {
			logger.Warnf("registration: could not sync config invites: %v", err)
		}
		if cfg.Admin.OwnerUsername != "" {
			if err := dataStore.RecoverOwner(cfg.Admin.OwnerUsername); err != nil {
				logger.Warnf("admin: owner_username recovery failed: %v", err)
			}
		}

		if _, err := dataStore.EnsureSystemUser(); err != nil {
			logger.Warnf("could not create the Cove system account: %v", err)
		}
		return nil
	}
	if node != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		err = node.WithLock(ctx, "startup", startupWrites)
		cancel()
		if err != nil {
			logger.Fatalf("%v", err)
		}
	} else {
		_ = startupWrites()
	}
	sessions := auth.NewSessionStore(tokenTTL, database)

	// ── 6. HTTP router + WebSocket Hub ────────────────────────────────────
	blobStorage, err := backends.OpenStorage(cfg)
	if err != nil {
		logger.Fatalf("File storage failed: %v", err)
	}
	// Deleting a message, channel or account also deletes the stored files it carried.
	dataStore.SetBlobDeleter(blobStorage)

	// Buffered: the admin "delete server" action sends SIGTERM here too.
	quit := make(chan os.Signal, 2)

	// The admin panel's "Update server" button replaces the binary, then asks for this restart: the normal
	// graceful shutdown runs first (database closed, ports freed) and the process re-executes afterwards.
	var restartForUpdate atomic.Bool
	updater := api.NewUpdater(version.Version, func() {
		restartForUpdate.Store(true)
		quit <- syscall.SIGTERM
	})
	updater.Client.ManifestURL = cfg.Update.ManifestURL
	updater.Client.NoGitHubFallback = !cfg.Update.GitHubFallback

	privacyText, err := cfg.LoadPrivacyNotice(config.Path())
	if err != nil {
		logger.Fatalf("%v", err)
	}

	var linkPreviews *api.LinkPreviewService
	if cfg.LinkPreview.Enabled {
		linkPreviews = api.NewLinkPreviewService(linkpreview.New(linkpreview.Options{}), cfg.LinkPreview.RatePerMinute)
	}

	var gifService *gifs.Service
	if cfg.Gifs.Enabled {
		gifService = gifs.NewConfiguredService(gifs.Config{
			APIKey: cfg.Gifs.APIKey, Rating: cfg.Gifs.Rating, RatePerMinute: cfg.Gifs.RatePerMinute,
			DevBaseURL: cfg.Gifs.DevBaseURL, AllowLoopback: cfg.Gifs.DevAllowLoopback,
		})
	}

	apiHandler := &api.Handler{
		Gifs:                  gifService,
		LinkPreviews:          linkPreviews,
		Store:                 dataStore,
		Sessions:              sessions,
		KEK:                   kek,
		Storage:               blobStorage,
		TokenTTL:              tokenTTL,
		RetentionMessagesDays: cfg.Retention.MessagesDays,
		PrivacyNoticeVersion:  cfg.Privacy.NoticeVersion,
		PrivacyNoticeText:     privacyText,
		MaxFileSizeMB:         cfg.Server.MaxFileSizeMB,
		MaxVideoSizeMB:        cfg.Server.MaxVideoSizeMB,
		MaxVideoDurationSec:   cfg.Server.MaxVideoDurationSec,
		FFmpegPath:            cfg.Server.FFmpegPath,
		PresignDownloads:      cfg.Storage.S3 != nil && cfg.Storage.S3.PresignDownloads,
		UDPPort:               cfg.Server.UDPPort,
		IsDev:                 cfg.Server.Dev,
		FrontendOrigin:        cfg.Server.FrontendOrigin,
		MinClientVersion:      cfg.Server.MinClientVersion,
		EnforceMinClient:      cfg.Server.EnforceMinClient,
		VoiceMode:             cfg.Voice.Mode,
		Settings: api.NewSettings(api.SettingsInit{
			RegistrationMode:      cfg.Registration.Mode,
			CaptchaEnabled:        cfg.Captcha.Enabled,
			CaptchaDifficulty:     cfg.Captcha.Difficulty,
			MaxFileSizeMB:         cfg.Server.MaxFileSizeMB,
			MaxVideoSizeMB:        cfg.Server.MaxVideoSizeMB,
			MaxVideoDurationSec:   cfg.Server.MaxVideoDurationSec,
			Emoji:                 cfg.Emoji,
			Packs:                 cfg.Packs,
			Bots:                  cfg.Bots,
			Marketplace:           cfg.Marketplace,
			WhisperDisabled:       !cfg.Whisper.Enabled,
			RetentionMessagesDays: cfg.Retention.MessagesDays,
		}),
		Demo:               cfg.Demo,
		LoginNotifications: cfg.Sessions.LoginNotifications,
		ConfigPath:         config.Path(),
		DataDir:            cfg.Database.Path,
		ServerDomain:       cfg.Server.Domain,
		StartedAt:          time.Now(),
		Shutdown:           func() { quit <- syscall.SIGTERM },
		Updater:            updater,
		NotifyUpdates:      cfg.Update.NotifyAdmins,
	}
	if cfg.Sessions.GeoIPDBPath != "" {
		if geo, err := geoip.Open(cfg.Sessions.GeoIPDBPath); err != nil {
			logger.Warnf("GeoIP disabled: %v", err)
		} else {
			defer func() { _ = geo.Close() }()
			apiHandler.Geo = geo
		}
	}
	hub := ws.NewHub(dataStore, sessions, kek, cfg.Server.Dev, cfg.Server.FrontendOrigin)
	apiHandler.Hub = hub
	hub.SetMinClientVersion(cfg.Server.MinClientVersion)
	hub.SetWhisperEnabled(apiHandler.Settings.WhisperEnabled)
	hub.SetExtraCapabilities(func() []string {
		cfg := apiHandler.Settings.Bots()
		if !cfg.Enabled || !cfg.Uploads.Enabled {
			return nil
		}
		caps := []string{apistd.CapBotUploads}
		if cfg.Uploads.CodeEnabled {
			caps = append(caps, apistd.CapBotCode)
		}
		return caps
	})

	// Push notifications (off by default): content-free wake-ups for devices of members who are offline.
	if cfg.Push.Enabled {
		vapidPub, vapidPriv, err := push.LoadOrCreateVAPID(dataStore, kek, cfg.Push.VAPIDPublicKey, cfg.Push.VAPIDPrivateKey)
		if err != nil {
			logger.Fatalf("push: %v", err)
		}
		subscriber := cfg.Push.Subscriber
		if subscriber == "" {
			subscriber = "https://" + cfg.Server.Domain
		}
		pushDispatcher := push.New(push.Options{
			Storage: dataStore,
			Sender:  push.NewSender(subscriber, vapidPub, vapidPriv, cfg.Push.AllowPrivateEndpoints),
			Online:  hub.IsUserOnline,
			Alive:   sessions.Alive,
		})
		defer pushDispatcher.Close()
		hub.SetPushSink(pushDispatcher)
		sessions.SetRemoveHook(func(userID, sessionID string) { _ = dataStore.DeletePushSubscription(userID, sessionID) })
		apiHandler.Push = &api.PushService{VAPIDPublicKey: vapidPub, AllowPrivate: cfg.Push.AllowPrivateEndpoints}
		logger.Infof("push: notifications enabled (Web Push and UnifiedPush)")
	}

	// Bot API: events from chat reach bots (gateway and webhooks) through this dispatcher. The enable switch and the
	// webhook address policy are read live from the admin settings.
	botDispatcher := bots.NewDispatcher(bots.Config{
		Store:        dataStore,
		KEK:          kek,
		Enabled:      func() bool { return apiHandler.Settings.Bots().Enabled },
		AllowPrivate: func() bool { return apiHandler.Settings.Bots().WebhookAllowPrivate },
	})
	defer botDispatcher.Close()
	apiHandler.Bots = botDispatcher
	hub.SetBotSink(botDispatcher)

	// Bot Marketplace: ready-made bots run by the server itself from declarative definitions (docs/marketplace.md).
	// Chat events reach them through the dispatcher on whichever node they happen; the time-driven kinds (scheduled,
	// rss) run in the leader jobs below, so a cluster runs them once.
	apiHandler.Marketplace = api.NewMarketplaceSource(apiHandler.Settings)
	marketEngine := marketplace.NewEngine(marketplace.Deps{
		Store: dataStore, KEK: kek, Hub: hub, Bots: botDispatcher,
		Client:          bots.NewFeedClient(func() bool { return apiHandler.Settings.Bots().WebhookAllowPrivate }),
		Enabled:         func() bool { return apiHandler.Settings.Marketplace().Enabled },
		PackagesEnabled: func() bool { return apiHandler.Settings.Bots().Uploads.Enabled },
	})
	defer marketEngine.Close()

	// Uploaded bot packages (docs/design/bot-packages.md): rules run in the marketplace engine above, code runs in the
	// sandbox runtime below, on one node (the leader jobs start it; other nodes forward their events over the bus).
	botRuntime := botrt.NewManager(botrt.Deps{
		Store: dataStore, KEK: kek, Storage: blobStorage,
		Services: &botrt.Actions{
			Store: dataStore, KEK: kek, Hub: hub, Bots: botDispatcher,
			Policy: func() config.BotsConfig { return apiHandler.Settings.Bots() },
		},
		Bus:     busOrNil(node),
		Policy:  func() config.BotUploadsConfig { return apiHandler.Settings.Bots().Uploads },
		Enabled: func() bool { return apiHandler.Settings.Bots().Enabled },
		Notify:  apiHandler.NotifyAdmins,
	})
	defer botRuntime.Close()
	apiHandler.BotRT = botRuntime
	botDispatcher.SetInternal(func(botID, eventType string, payload any) bool {
		handled := botRuntime.Handle(botID, eventType, payload)
		return marketEngine.Handle(botID, eventType, payload) || handled
	})
	if _, err := apiHandler.NotifyAdminsOfDatabaseRepair(repaired); err != nil {
		logger.Warnf("could not tell the admins about the database repair: %v", err)
	}

	// Federation with other servers. It does nothing at all until it is applied with federation.enabled = true.
	fedCert, err := cfg.Federation.ClientCertificate(config.Path())
	if err != nil {
		logger.Fatalf("%v", err)
	}
	fed := federation.New(federation.Deps{
		Options: federation.Options{ClientCert: fedCert},
		Store:   dataStore, KEK: kek, Storage: blobStorage, Hub: hub, Version: version.Version,
		MaxFileBytes: func() int64 {
			files, video, _ := apiHandler.Settings.Limits()
			return int64(max(files, video)) << 20
		},
		RetentionDays: func() int { return apiHandler.Settings.RetentionDays() },
	})
	defer fed.Close()
	apiHandler.Federation = fed
	hub.SetFederation(fed)

	// Sign-up proof-of-work. The service always exists; the admin panel switches enforcement on and off live.
	// Nodes of a cluster sign with the same key, so a challenge from one is accepted by another.
	var captchaKey []byte
	if node != nil {
		if captchaKey, err = node.DeriveKey("captcha"); err != nil {
			logger.Fatalf("captcha key: %v", err)
		}
	}
	apiHandler.Captcha = captcha.New(captchaKey, 5*time.Minute)

	rootMux := http.NewServeMux()
	// Liveness, readiness and (optionally) Prometheus metrics. No session needed; see internal/observe.
	probes := observe.New(observe.Options{
		MetricsEnabled: cfg.Metrics.Enabled,
		MetricsToken:   cfg.Metrics.Token,
		DBCheck:        dataStore.Ping,
		ClusterCheck:   clusterCheck(node),
		StorageCheck:   blobStorage.Check,
		Connections:    hub.ConnectionCount,
		MessagesSent:   dataStore.MessagesSaved,
	})
	probes.Register(rootMux)
	// ── 7. HTTP server ─────────────────────────────────────────────────────
	// server.bind_host picks the interface (dev setups set "127.0.0.1" so Windows shows no firewall prompt);
	// empty keeps listening on every interface, which Docker and real deployments need.
	addr := fmt.Sprintf("%s:%d", cfg.Server.BindHost, cfg.Server.HTTPPort)
	srv := &http.Server{
		Addr: addr,
		// The federation routes exist only while federation is on.
		Handler: middleware.Recover(middleware.Logger(fed.Wrap(rootMux))),
		// Without a header deadline a client can hold a connection open forever by dribbling header bytes
		// (slowloris); the long body timeouts below exist only for large uploads and downloads.
		ReadHeaderTimeout: 10 * time.Second,
		MaxHeaderBytes:    64 << 10,
		ReadTimeout:       1 * time.Hour,
		WriteTimeout:      1 * time.Hour,
		IdleTimeout:       120 * time.Second,
	}

	// ── 8. Encrypted UDP media router (air-gapped mode only) ───────────────
	// docs/udp-media.md. In the default "webrtc" mode nothing listens on server.udp_port; there is no other UDP voice
	// path (the unencrypted audio-only router was removed).
	hub.SetVoiceMode(cfg.Voice.Mode)
	// A node of a cluster with cluster.media = false hosts no calls; it relays signalling to the nodes that do.
	hostMedia := node == nil || cfg.Cluster.Media
	var mediaRouter *mediarouter.Router
	var udpConn *net.UDPConn
	if hostMedia {
		mediaRouter, udpConn, err = mediarouter.Start(cfg.Voice.Mode, cfg.Server.UDPPort,
			mediarouter.Config{BindAddr: cfg.Server.BindHost, MaxParticipantsPerCall: cfg.Voice.MaxParticipantsPerCall},
			noCallsAcrossServers{Store: dataStore, fed: fed}, hub)
		if err != nil {
			logger.Warnf("UDP media router failed to start: %v", err)
		}
	}
	if mediaRouter != nil {
		hub.SetRTCManager(mediaRouter)
		probes.SetMediaRouter(mediaRouter)
	}

	// ── 8b. WebRTC group calling (SFU) ─────────────────────────────────────
	// See internal/rtc for the full design. Only constructed in "webrtc"
	// mode — "raw_udp" mode deployments (isolated/LAN networks) use only the
	// router above and never touch this package at all.
	var rtcManager *rtc.Manager
	if cfg.Voice.Mode == "webrtc" && hostMedia {
		resolvedPublicIP := cfg.Voice.PublicIP
		if resolvedPublicIP == "auto" {
			ip, discoverErr := rtc.DiscoverPublicIP(cfg.Voice.PublicIPDiscoverySTUNServers, 5*time.Second)
			if discoverErr != nil {
				logger.Warnf("voice.public_ip=auto but discovery failed (%v) — continuing without a public IP (no NAT traversal)", discoverErr)
				resolvedPublicIP = ""
			} else {
				logger.Infof("voice: auto-detected public IP %s via STUN", ip)
				resolvedPublicIP = ip
			}
		}

		rtcManager, err = rtc.NewManager(rtc.Config{
			Mode:                   rtc.ModeWebRTC,
			MaxParticipantsPerCall: cfg.Voice.MaxParticipantsPerCall,
			PortMin:                uint16(cfg.Voice.WebRTCPortMin),
			PortMax:                uint16(cfg.Voice.WebRTCPortMax),
			PublicIP:               resolvedPublicIP,
			EmbeddedTURNEnabled:    cfg.Voice.EmbeddedTURNEnabled,
			TURNPort:               cfg.Voice.EmbeddedTURNPort,
			TURNRealm:              cfg.Voice.TURNRealm,
			TURNSharedSecret:       cfg.Voice.TURNSharedSecret,
			// A loopback bind_host (local dev) keeps ICE and the embedded TURN server off the LAN interfaces too.
			LoopbackOnly: isLoopbackHost(cfg.Server.BindHost),
		}, noCallsAcrossServers{Store: dataStore, fed: fed}, hub)
		if err != nil {
			logger.Warnf("WebRTC calling failed to start, disabling group calls: %v", err)
		} else {
			hub.SetRTCManager(rtcManager)
			probes.SetRTC(rtcManager)
			logger.Infof("WebRTC group calling enabled (max %d participants/call)", cfg.Voice.MaxParticipantsPerCall)
		}
	}

	// ── 8c. Cluster membership, then the HTTP routes ──────────────────────
	var member *clusternode.Member
	if node != nil {
		var engine calls.Engine
		switch {
		case rtcManager != nil:
			engine = rtcManager
		case mediaRouter != nil:
			engine = mediaRouter
		}
		member = clusternode.Join(node, clusternode.Parts{
			API: apiHandler, Hub: hub, Bots: botDispatcher, Calls: engine, Federation: fed,
			VoiceEnabled: engine != nil || !cfg.Cluster.Media,
		})
		logger.Infof("cluster: node %q joined", node.NodeID())
	}

	// Swagger UI — available at /api/docs/ only in dev mode
	if cfg.Server.Dev {
		rootMux.Handle("/api/docs/", httpSwagger.WrapHandler)
	}
	rootMux.Handle("/", api.NewRouter(apiHandler, float64(cfg.RateLimit.GlobalRPS), float64(cfg.RateLimit.AuthRPS)))
	// Mounted after NewRouter so the upgrade shares the API's per-IP rate limiter and carries the version headers.
	rootMux.Handle("/ws", apiHandler.WrapWS(hub))
	// The bot gateway authenticates with a bot token during the handshake; same rate limit and version headers.
	rootMux.Handle("/gateway/bot", apiHandler.WrapWS(botDispatcher.GatewayHandler()))

	// A cluster applies the settings (and those saved from the admin panel) when it joins.
	if node == nil {
		if err := fed.Apply(federation.SettingsFrom(cfg)); err != nil {
			logger.Errorf("federation could not start: %v", err)
		}
	}

	// ── 8d. Background jobs ───────────────────────────────────────────────
	// Message retention: purge expired messages and their files at start-up and then every hour.
	purger := &retention.Purger{
		Store:      dataStore,
		Storage:    blobStorage,
		ServerDays: func() int { return apiHandler.Settings.RetentionDays() }, // follows the admin panel setting live
		Audit: func(action, target string) {
			if err := dataStore.Audit(&models.User{ID: "system", Username: "system"}, action, target); err != nil {
				logger.Warnf("retention: could not write the audit entry: %v", err)
			}
		},
		Notify: func(channelID string, deleted []*models.Message) {
			// The mirrors of a channel this server is the home of keep at most what it keeps.
			if ch, err := dataStore.GetChannel(channelID); err == nil {
				fed.PurgeDeleted(ch, deleted)
			}
		},
	}
	jobs := func(ctx context.Context) {
		var wg sync.WaitGroup
		run := func(fn func()) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				fn()
			}()
		}
		run(func() { every(ctx, 5*time.Minute, func() { _ = database.RunGC() }) })
		// Interactions are valid for 15 minutes; expired rows are only dead weight.
		run(func() {
			every(ctx, 30*time.Minute, func() {
				if _, err := dataStore.PurgeExpiredInteractions(time.Now()); err != nil {
					logger.Warnf("bots: purging expired interactions failed: %v", err)
				}
			})
		})
		run(func() { purger.Run(ctx, time.Hour) })
		// Send scheduled messages when they are due (and those that came due while the server was down).
		run(func() { hub.RunScheduledSender(ctx, 5*time.Second) })
		// Marketplace bots that post on a schedule or from a feed.
		run(func() { marketEngine.Run(ctx, 30*time.Second) })
		// Code bots of uploaded packages run on this node only while it leads.
		run(func() { botRuntime.Run(ctx) })
		// Tell the owner and admins (once per version) when a new release is out.
		run(func() { apiHandler.RunUpdateNotifier(ctx, 2*time.Minute, 12*time.Hour) })
		wg.Wait()
	}
	jobsCtx, stopJobs := context.WithCancel(context.Background())
	jobsDone := make(chan struct{})
	go func() {
		defer close(jobsDone)
		if member != nil {
			member.Lead(jobsCtx, jobs) // on one node of the cluster at a time
			return
		}
		jobs(jobsCtx)
	}()

	// ── 9. Graceful shutdown ───────────────────────────────────────────────
	signal.Notify(quit, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	host := cfg.Server.Domain
	if host == "localhost" {
		host = "127.0.0.1"
	}
	logger.PrintBanner(logger.BannerConfig{
		AppName:   "Cove Server",
		Version:   version.Display(),
		Host:      host,
		Port:      cfg.Server.HTTPPort,
		BoundHost: "0.0.0.0",
		BoundPort: cfg.Server.HTTPPort,
		Handlers:  23,
		Processes: 1,
		Prefork:   "Disabled",
		PID:       os.Getpid(),
	})

	go func() {
		logger.Infof("HTTP server listening on %s  |  Swagger: http://localhost%s/api/docs/", addr, addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("HTTP server error: %v", err)
		}
	}()

	sig := <-quit
	logger.Infof("Received %v, shutting down gracefully…", sig)
	probes.SetShuttingDown() // /readyz answers 503 from here on, so a load balancer stops sending traffic

	// In case user presses Ctrl+C again, force immediate exit while ensuring DB lock is released
	go func() {
		<-quit
		logger.Warn("Force shutdown requested, exiting immediately…")
		_ = database.Close()
		os.Exit(1)
	}()

	// 1. Stop the background jobs, then give up the calls other nodes may host
	stopJobs()
	<-jobsDone
	if member != nil {
		member.Close()
	}

	// Deliveries to other servers stop before the hub they report to; what is queued is sent after the restart.
	fed.Close()

	// 2. Close UDP voice listener immediately (releases UDP port)
	if udpConn != nil {
		_ = udpConn.Close()
	}
	if mediaRouter != nil {
		mediaRouter.Stop()
	}

	// 2b. Tear down all active WebRTC calls and the embedded TURN server
	if rtcManager != nil {
		rtcManager.Stop()
	}

	// 3. Disconnect WebSocket clients so HTTP server can finish shutdown immediately
	hub.Close()

	// 4. Shutdown HTTP server with 3-second timeout (releases TCP port)
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Warnf("HTTP server shutdown timed out: %v, forcing close", err)
		_ = srv.Close()
	}
	if node != nil {
		_ = node.Close() // after the hub, which tells the other nodes who disconnected
	}

	// 5. Explicitly close BadgerDB to flush data and release directory lock
	if err := database.Close(); err != nil {
		logger.Warnf("Database close error: %v", err)
	}

	logger.Info("Cove stopped.")

	if restartForUpdate.Load() {
		// Only returns on Windows (child started) or on failure; Unix replaces the process image.
		if err := restartSelf(updater.ExePath); err != nil {
			logger.Fatalf("Could not restart after the update: %v", err)
		}
	}
}

// noCallsAcrossServers refuses calls in a channel that crosses to another server: calls never do. It wraps the
// membership the call engines check, so every call_* signal of a shared channel is refused with "not a member".
type noCallsAcrossServers struct {
	*store.Store
	fed *federation.Service
}

func (c noCallsAcrossServers) GetUserChannel(userID, channelID string) (*models.UserChannel, error) {
	if ch, err := c.GetChannel(channelID); err == nil && ch.IsFederated() {
		return nil, fmt.Errorf("calls do not cross servers")
	}
	return c.Store.GetUserChannel(userID, channelID)
}

// connectCluster checks the cluster configuration and connects to Redis, waiting up to a minute for it. The Redis URL
// is never logged: it may carry a password.
// busOrNil hands the cluster node to the bot runtime as its event bus; a single server has none.
func busOrNil(n *cluster.Node) botrt.Bus {
	if n == nil {
		return nil
	}
	return n
}

func connectCluster(cfg *config.Config, kek []byte) *cluster.Node {
	if err := backends.ValidateCluster(cfg); err != nil {
		logger.Fatalf("%v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	n, err := cluster.Connect(ctx, cluster.Options{URL: cfg.Cluster.RedisURL, NodeID: cfg.Cluster.NodeID, Secret: kek})
	if err != nil {
		logger.Fatalf("%v", err)
	}
	return n
}

// clusterCheck is the readiness check of the cluster connection; nil on a single server.
func clusterCheck(n *cluster.Node) func() error {
	if n == nil {
		return nil
	}
	return func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		return n.Check(ctx)
	}
}

// every runs fn each interval until ctx ends.
func every(ctx context.Context, interval time.Duration, fn func()) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			fn()
		}
	}
}

// runRestore implements the restore subcommand and returns the exit code.
func runRestore(dataStore *store.Store, path string, force bool) int {
	pass := os.Getenv("COVE_BACKUP_PASSPHRASE")
	if pass == "" {
		logger.Error("restore: set COVE_BACKUP_PASSPHRASE to the passphrase chosen when the backup was made")
		return 2
	}
	if dataStore.HasOwner() && !force {
		logger.Error("restore: this database already has data; pass --force to merge the backup into it")
		return 2
	}
	data, err := os.ReadFile(path)
	if err != nil {
		logger.Errorf("restore: cannot read %s: %v", path, err)
		return 1
	}
	plain, err := api.DecryptBackup(data, pass)
	if err != nil {
		logger.Error("restore: wrong passphrase or damaged backup file")
		return 1
	}
	if err := dataStore.Restore(bytes.NewReader(plain)); err != nil {
		logger.Errorf("restore failed: %v", err)
		return 1
	}
	logger.Info("restore complete - start the server normally")
	return 0
}

// runRepair implements "cove-server repair": it drops database table files that were left as zeros by a power loss
// or a killed process, keeps a copy of the original, and leaves every other record intact. It exits non-zero only
// when the repair itself failed; a healthy database is reported and left alone.
func runRepair(mainPath string) int {
	report, err := db.Repair(mainPath)
	if err != nil {
		logger.Errorf("repair failed: %v", err)
		return 1
	}
	if len(report.Removed) == 0 {
		logger.Info("repair: no damaged table files found, nothing was changed")
		return 0
	}
	logger.Warnf("repair: removed %d damaged table file(s): %s", len(report.Removed), strings.Join(report.Removed, ", "))
	logger.Warn("repair: records that only existed in those files, usually the most recent changes, are lost")
	logger.Infof("repair: the original database was copied to %s", report.BackupDir)
	logger.Info("repair complete - start the server normally")
	return 0
}

// runMigrate implements "cove-server migrate-db" and "cove-server migrate-files" and returns the exit code.
func runMigrate(cfg *config.Config, which string, args []string) int {
	fs := flag.NewFlagSet(which, flag.ContinueOnError)
	to := fs.String("to", "", "target: postgres or badger (migrate-db); s3 or local (migrate-files)")
	dsn := fs.String("dsn", "", "PostgreSQL connection string for --to postgres (default: database.dsn or COVE_DATABASE_DSN)")
	path := fs.String("path", "", "BadgerDB directory for --to badger (default: database.path)")
	resume := fs.Bool("resume", false, "continue into a target that already holds part of the data")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	logf := func(format string, a ...any) { logger.Infof(format, a...) }
	switch which {
	case "migrate-db":
		if *to == "" {
			logger.Error("migrate-db: --to postgres|badger is required")
			return 2
		}
		kek := crypto.DeriveKEK(cfg.Security.MasterPassword)
		err := backends.MigrateDB(context.Background(), cfg, kek, backends.MigrateDBOptions{To: *to, DSN: *dsn, Path: *path, Resume: *resume, Log: logf})
		if err != nil {
			logger.Errorf("migrate-db: %v", err)
			return 1
		}
		logger.Info("migrate-db complete. The source was not changed. Stop the old server, then in config.toml set:")
		if *to == config.DriverPostgres {
			logger.Info("    [database]\n    driver = \"postgres\"\n    dsn = \"<your DSN>\"   # or set COVE_DATABASE_DSN")
		} else {
			logger.Info("    [database]\n    driver = \"badger\"\n    path = \"" + firstNonEmpty(*path, cfg.Database.Path) + "\"")
		}
		return 0
	default:
		if *to == "" {
			logger.Error("migrate-files: --to s3|local is required")
			return 2
		}
		res, err := backends.MigrateFiles(cfg, *to, logf)
		if err != nil {
			logger.Errorf("migrate-files: %v", err)
			return 1
		}
		logger.Infof("migrate-files complete: %d copied (%d bytes), %d already present and identical. Nothing was deleted from the source.", res.Copied, res.Bytes, res.AlreadyThere)
		logger.Info("Now set in config.toml:\n    [storage]\n    backend = \"" + *to + "\"")
		return 0
	}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// isLoopbackHost reports whether host is a loopback address ("127.0.0.1", "::1", "localhost"); empty means every interface.
func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
