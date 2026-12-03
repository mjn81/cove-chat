package api

import (
	"net/http"

	"cove/backend/internal/apistd"
	"cove/backend/internal/auth"
	"cove/backend/internal/store"
)

// fileCursorKind namespaces the cursors of the channel Files listing.
const fileCursorKind = "fl"

// ListChannelFiles godoc
//
//	@Summary     List a channel's files
//	@Description Files, voice and video messages of the channel, newest first, as paged envelope. Only files whose message
//	@Description still exists are listed (a deleted or purged message takes its file out of the list). File names and
//	@Description captions are inside the encrypted messages, so clients read them from the message `message_id` points to.
//	@Description **Access:** Channel Member.
//	@Tags        channels
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id       path  string true  "Channel ID"
//	@Param       kind     query string false "image, video, media (image or video), audio or document" Enums(image, video, media, audio, document)
//	@Param       uploader query string false "Only files uploaded by this user ID"
//	@Param       limit    query int    false "Page size (1-100, default 50)"
//	@Param       cursor   query string false "Opaque cursor from the previous page's next_cursor"
//	@Success     200 {object} ChannelFilePageResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/files [get]
func (h *Handler) ListChannelFiles(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	limit, rawCursor, ok := pageParams(w, r)
	if !ok {
		return
	}
	after, err := apistd.DecodeCursor(fileCursorKind, rawCursor)
	if err != nil {
		writeBadCursor(w, err)
		return
	}
	q := r.URL.Query()
	filter := store.ChannelFileFilter{Kind: q.Get("kind"), UploaderID: q.Get("uploader")}
	switch filter.Kind {
	case "", "image", "video", "media", "audio", "document":
	default:
		writeError(w, http.StatusBadRequest, "apiErrors.invalid_file_kind")
		return
	}
	if uc, err := h.Store.GetUserChannel(session.UserID, ch.ID); err == nil && uc != nil {
		filter.ClearedAt = uc.ClearedAt // what the caller cleared from a direct message stays hidden
	}
	page, err := h.Store.ListChannelFiles(ch.ID, filter, after, limit)
	if err != nil {
		writeInternal(w, "list files of channel "+ch.ID, err, "apiErrors.files_load_failed")
		return
	}
	out := ChannelFilePageResponse{Items: make([]ChannelFileResponse, 0, len(page.Files))}
	for i, f := range page.Files {
		m := page.Messages[i]
		out.Items = append(out.Items, ChannelFileResponse{
			UploadFileResponse: newUploadFileResponse(f),
			MessageType:        string(m.Type), MessageSentAt: m.SentAt,
			MessageCiphertext: m.Ciphertext, MessageNonce: m.Nonce, MessageCompression: m.Compression,
		})
	}
	if page.Next != "" {
		out.NextCursor = apistd.EncodeCursor(fileCursorKind, page.Next)
	}
	writeJSON(w, http.StatusOK, out)
}
