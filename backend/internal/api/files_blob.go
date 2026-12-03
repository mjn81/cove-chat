package api

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/storage"
)

// presignTTL is how long a presigned download link stays valid.
const presignTTL = 5 * time.Minute

// localCopy gives ffmpeg and ffprobe a file to read. Blobs on the local disk are used in place; blobs in object
// storage are downloaded to a temporary file, which the returned cleanup removes. Temporary files are deliberately
// local: they are never shared between servers.
func (h *Handler) localCopy(path string) (string, func(), error) {
	if lf, ok := h.Storage.(storage.LocalFiler); ok {
		if p, ok := lf.LocalPath(path); ok {
			return p, func() {}, nil
		}
	}
	rc, err := h.Storage.Open(path)
	if err != nil {
		return "", func() {}, err
	}
	defer func() { _ = rc.Close() }()
	tmp, err := os.CreateTemp("", "cove-video-*")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.Remove(tmp.Name()) }
	if _, err := io.Copy(tmp, rc); err != nil {
		_ = tmp.Close()
		cleanup()
		return "", func() {}, err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return "", func() {}, err
	}
	return tmp.Name(), cleanup, nil
}

// probeDuration returns the length of a stored video in seconds.
func (h *Handler) probeDuration(path string) (float64, error) {
	p, cleanup, err := h.localCopy(path)
	if err != nil {
		return 0, err
	}
	defer cleanup()
	return getVideoDuration(p)
}

// runTranscode re-encodes the stored video to web-friendly MP4 and replaces the blob with the result. On any failure
// the original stays and is served unchanged. It updates the file's size and type on success.
func (h *Handler) runTranscode(ctx context.Context, ffmpegBin string, f *models.File) {
	in, cleanupIn, err := h.localCopy(f.StoragePath)
	if err != nil {
		logger.Warnf("ffmpeg transcode for %s: cannot read the original: %v (serving original)", f.ID, err)
		return
	}
	defer cleanupIn()
	out := filepath.Join(os.TempDir(), "cove-transcode-"+storage.IDOf(f.StoragePath)+".mp4")
	if lf, ok := h.Storage.(storage.LocalFiler); ok {
		if _, ok := lf.LocalPath(f.StoragePath); ok {
			out = in + ".transcoded.mp4" // next to the original, so the rename below stays on one volume
		}
	}
	defer func() { _ = os.Remove(out) }()

	cmd := exec.CommandContext(ctx, ffmpegBin, "-y", "-protocol_whitelist", ffmpegInputProtocols, "-i", in, "-c:v", "libx264", "-preset", "fast", "-crf", "28", "-c:a", "aac", "-b:a", "128k", "-movflags", "+faststart", out)
	if err := cmd.Run(); err != nil {
		logger.Warnf("ffmpeg transcode for %s: %v (serving original)", f.ID, err)
		return
	}
	fi, err := os.Stat(out)
	if err != nil {
		// ffmpeg reported success but the output it should have produced isn't there; don't mark it transcoded.
		logger.Warnf("ffmpeg transcode for %s: output missing after supposed success: %v (serving original)", f.ID, err)
		return
	}
	if lf, ok := h.Storage.(storage.LocalFiler); ok {
		if _, ok := lf.LocalPath(f.StoragePath); ok {
			if err := os.Rename(out, in); err != nil {
				logger.Warnf("ffmpeg transcode for %s: could not replace the original: %v", f.ID, err)
				return
			}
			f.SizeBytes, f.MIMEType = fi.Size(), "video/mp4"
			return
		}
	}
	res, err := os.Open(out)
	if err != nil {
		logger.Warnf("ffmpeg transcode for %s: %v", f.ID, err)
		return
	}
	defer func() { _ = res.Close() }()
	// Same ID, so the same object key: the upload replaces the original.
	if _, size, err := h.Storage.Save(storage.IDOf(f.StoragePath), res); err != nil {
		logger.Warnf("ffmpeg transcode for %s: could not store the result: %v (serving original)", f.ID, err)
	} else {
		f.SizeBytes, f.MIMEType = size, "video/mp4"
	}
}

// storageKind names the file storage backend ("local" or "s3").
func (h *Handler) storageKind() string {
	if h.Storage == nil {
		return "local"
	}
	return h.Storage.Kind()
}
