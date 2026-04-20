package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"

	"tus-real-word/internal/server/config"
	"tus-real-word/internal/server/share"
	"tus-real-word/internal/server/store"
	"tus-real-word/internal/server/token"
)

var ErrUploadNotFound = errors.New("upload not found")

const (
	visibilityPublic  = "public"
	visibilityPrivate = "private"
)

type UploadInfo struct {
	ID       string
	Size     int64
	Offset   int64
	FileName string
	FileType string
	Token    string
}

type UploadRepository interface {
	GetUpload(ctx context.Context, id string) (UploadInfo, error)
	OpenReader(ctx context.Context, id string) (io.ReadCloser, error)
	DeleteUpload(ctx context.Context, id string) error
}

type API struct {
	cfg         config.Config
	db          *store.SQLite
	uploads     UploadRepository
	now         func() time.Time
	initLimiter *ipRateLimiter
}

func NewAPI(cfg config.Config, db *store.SQLite, uploads UploadRepository, now func() time.Time) *API {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}

	var limiter *ipRateLimiter
	if cfg.UploadRateLimitPerMinute > 0 {
		limiter = newIPRateLimiter(cfg.UploadRateLimitPerMinute)
	}

	return &API{cfg: cfg, db: db, uploads: uploads, now: now, initLimiter: limiter}
}

func NewRouter(basePath string, api *API, tusHandler http.Handler) http.Handler {
	r := chi.NewRouter()
	app := chi.NewRouter()

	app.Get("/", api.handleIndex)
	app.Post("/api/upload/init", api.handleInit)
	app.Post("/api/upload/complete", api.handleComplete)
	app.Get("/api/share/{code}", api.handleShareInfo)
	app.Post("/api/share/{code}/unlock", api.handleShareUnlock)
	app.Get("/download/{code}", api.handleDownload)

	if basePath == "/" {
		r.Mount("/", app)
		if tusHandler != nil {
			r.Handle("/tus", tusHandler)
			r.Handle("/tus/", tusHandler)
			r.Handle("/tus/*", tusHandler)
		}
		return r
	}

	basePath = normalizeBasePath(basePath)
	r.Mount(basePath, app)
	if tusHandler != nil {
		tusRoot := joinBasePath(basePath, "/tus")
		r.Handle(tusRoot, tusHandler)
		r.Handle(tusRoot+"/", tusHandler)
		r.Handle(tusRoot+"/*", tusHandler)
	}
	r.Get(basePath, func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, basePath+"/", http.StatusPermanentRedirect)
	})
	return r
}

type initUploadRequest struct {
	Password string `json:"password"`
}

type initUploadResponse struct {
	UploadToken string `json:"uploadToken"`
	TusEndpoint string `json:"tusEndpoint"`
}

func (a *API) handleInit(w http.ResponseWriter, r *http.Request) {
	var req initUploadRequest
	if err := decodeOptionalJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if a.initLimiter != nil {
		if ok := a.initLimiter.Allow(clientIP(r), a.now().UTC()); !ok {
			writeError(w, http.StatusTooManyRequests, "upload init rate limit exceeded")
			return
		}
	}

	uploadToken, err := token.Issue(a.cfg.TokenSecret, a.now(), 15*time.Minute)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue upload token")
		return
	}

	writeJSON(w, http.StatusOK, initUploadResponse{
		UploadToken: uploadToken,
		TusEndpoint: joinBasePath(a.cfg.BasePath, "/tus/"),
	})
}

type completeUploadRequest struct {
	UploadID         string `json:"uploadId"`
	UploadToken      string `json:"uploadToken"`
	Visibility       string `json:"visibility"`
	DownloadPassword string `json:"downloadPassword"`
}

type completeUploadResponse struct {
	ShareCode        string `json:"shareCode"`
	DownloadURL      string `json:"downloadUrl"`
	ExpiresAt        string `json:"expiresAt"`
	Visibility       string `json:"visibility"`
	RequiresPassword bool   `json:"requiresPassword"`
	DownloadPassword string `json:"downloadPassword,omitempty"`
}

func (a *API) handleComplete(w http.ResponseWriter, r *http.Request) {
	var req completeUploadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.UploadID == "" || req.UploadToken == "" {
		writeError(w, http.StatusBadRequest, "uploadId and uploadToken are required")
		return
	}
	if _, err := token.VerifySignature(a.cfg.TokenSecret, req.UploadToken); err != nil {
		writeError(w, http.StatusUnauthorized, "upload token signature is invalid")
		return
	}

	visibility := normalizeVisibility(req.Visibility)
	if visibility == "" {
		writeError(w, http.StatusBadRequest, "visibility must be public or private")
		return
	}

	info, err := a.uploads.GetUpload(r.Context(), req.UploadID)
	if err != nil {
		if errors.Is(err, ErrUploadNotFound) {
			writeError(w, http.StatusNotFound, "upload not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load upload")
		return
	}

	if info.Offset < info.Size {
		writeError(w, http.StatusBadRequest, "upload is not finished")
		return
	}
	if info.Token == "" {
		writeError(w, http.StatusForbidden, "upload token does not match this upload")
		return
	}
	if info.Token != req.UploadToken {
		if _, err := token.VerifySignature(a.cfg.TokenSecret, info.Token); err != nil {
			writeError(w, http.StatusForbidden, "upload token does not match this upload")
			return
		}
	}

	existing, err := a.db.GetByUploadID(r.Context(), req.UploadID)
	if err == nil {
		if existing.ExpiresAt.After(a.now()) {
			writeJSON(w, http.StatusOK, completeUploadResponseFromRecord(existing, a.cfg.BasePath, ""))
			return
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusInternalServerError, "failed to query existing share")
		return
	}

	isPrivate := visibility == visibilityPrivate
	plainDownloadPassword := strings.TrimSpace(req.DownloadPassword)
	generatedPassword := ""
	downloadPassHash := ""
	if isPrivate {
		if plainDownloadPassword == "" {
			generated, err := share.GenerateCode(10)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "failed to generate download password")
				return
			}
			plainDownloadPassword = generated
			generatedPassword = generated
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(plainDownloadPassword), bcrypt.DefaultCost)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to protect download password")
			return
		}
		downloadPassHash = string(hashed)
	}

	now := a.now()
	rec := store.FileRecord{
		UploadID:         req.UploadID,
		FileName:         valueOrDefault(info.FileName, "file-"+req.UploadID),
		FileType:         valueOrDefault(info.FileType, "application/octet-stream"),
		Size:             info.Size,
		IsPrivate:        isPrivate,
		DownloadPassHash: downloadPassHash,
		CreatedAt:        now,
		ExpiresAt:        now.Add(a.cfg.Retention),
	}

	for i := 0; i < 6; i++ {
		code, err := share.GenerateCode(8)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to generate share code")
			return
		}
		rec.ShareCode = code
		err = a.db.InsertFile(r.Context(), rec)
		if err == nil {
			writeJSON(w, http.StatusOK, completeUploadResponseFromRecord(rec, a.cfg.BasePath, generatedPassword))
			return
		}
		if !strings.Contains(err.Error(), "UNIQUE constraint failed: files.share_code") {
			writeError(w, http.StatusInternalServerError, "failed to persist share metadata")
			return
		}
	}

	writeError(w, http.StatusInternalServerError, "failed to allocate share code")
}

type shareUnlockRequest struct {
	DownloadPassword string `json:"downloadPassword"`
}

func (a *API) handleShareInfo(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	rec, err := a.loadActiveShare(r.Context(), code)
	if err != nil {
		writeShareLoadError(w, err)
		return
	}

	if rec.IsPrivate {
		writeJSON(w, http.StatusOK, map[string]any{
			"shareCode":        rec.ShareCode,
			"expiresAt":        rec.ExpiresAt.Format(time.RFC3339),
			"visibility":       visibilityPrivate,
			"requiresPassword": true,
		})
		return
	}

	writeJSON(w, http.StatusOK, shareInfoPayload(rec, a.cfg.BasePath))
}

func (a *API) handleShareUnlock(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	rec, err := a.loadActiveShare(r.Context(), code)
	if err != nil {
		writeShareLoadError(w, err)
		return
	}

	if !rec.IsPrivate {
		writeJSON(w, http.StatusOK, shareInfoPayload(rec, a.cfg.BasePath))
		return
	}

	var req shareUnlockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(req.DownloadPassword) == "" {
		writeError(w, http.StatusBadRequest, "downloadPassword is required")
		return
	}
	if !verifyDownloadPassword(rec.DownloadPassHash, req.DownloadPassword) {
		writeError(w, http.StatusUnauthorized, "download password is invalid")
		return
	}

	writeJSON(w, http.StatusOK, shareInfoPayload(rec, a.cfg.BasePath))
}

func (a *API) handleDownload(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	rec, err := a.loadActiveShare(r.Context(), code)
	if err != nil {
		writeShareLoadError(w, err)
		return
	}

	if rec.IsPrivate {
		pass := strings.TrimSpace(r.Header.Get("X-Download-Password"))
		if !verifyDownloadPassword(rec.DownloadPassHash, pass) {
			writeError(w, http.StatusUnauthorized, "download password is invalid")
			return
		}
	}

	reader, err := a.uploads.OpenReader(r.Context(), rec.UploadID)
	if err != nil {
		if errors.Is(err, ErrUploadNotFound) {
			writeError(w, http.StatusNotFound, "file not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to open file")
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", valueOrDefault(rec.FileType, "application/octet-stream"))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": rec.FileName}))
	w.Header().Set("Content-Length", strconv.FormatInt(rec.Size, 10))
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, reader); err != nil {
		return
	}
}

func (a *API) handleIndex(w http.ResponseWriter, r *http.Request) {
	page := strings.ReplaceAll(indexHTML, "{{BASE_PATH}}", a.cfg.BasePath)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	_, _ = w.Write([]byte(page))
}

func completeUploadResponseFromRecord(rec store.FileRecord, basePath, generatedPassword string) completeUploadResponse {
	visibility := visibilityPublic
	requiresPassword := false
	if rec.IsPrivate {
		visibility = visibilityPrivate
		requiresPassword = true
	}
	return completeUploadResponse{
		ShareCode:        rec.ShareCode,
		DownloadURL:      joinBasePath(basePath, "/download/"+rec.ShareCode),
		ExpiresAt:        rec.ExpiresAt.Format(time.RFC3339),
		Visibility:       visibility,
		RequiresPassword: requiresPassword,
		DownloadPassword: generatedPassword,
	}
}

func shareInfoPayload(rec store.FileRecord, basePath string) map[string]any {
	visibility := visibilityPublic
	requiresPassword := false
	if rec.IsPrivate {
		visibility = visibilityPrivate
		requiresPassword = true
	}
	return map[string]any{
		"shareCode":        rec.ShareCode,
		"fileName":         rec.FileName,
		"size":             rec.Size,
		"expiresAt":        rec.ExpiresAt.Format(time.RFC3339),
		"downloadUrl":      joinBasePath(basePath, "/download/"+rec.ShareCode),
		"visibility":       visibility,
		"requiresPassword": requiresPassword,
	}
}

func (a *API) loadActiveShare(ctx context.Context, code string) (store.FileRecord, error) {
	rec, err := a.db.GetByCode(ctx, code)
	if err != nil {
		return store.FileRecord{}, err
	}
	if !rec.ExpiresAt.After(a.now()) {
		return store.FileRecord{}, sql.ErrNoRows
	}
	return rec, nil
}

func writeShareLoadError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "share code not found")
		return
	}
	writeError(w, http.StatusInternalServerError, "failed to query share")
}

func verifyDownloadPassword(hash, plain string) bool {
	if strings.TrimSpace(hash) == "" || strings.TrimSpace(plain) == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

func normalizeVisibility(raw string) string {
	v := strings.ToLower(strings.TrimSpace(raw))
	if v == "" {
		return visibilityPublic
	}
	if v == visibilityPublic || v == visibilityPrivate {
		return v
	}
	return ""
}

func decodeOptionalJSON(r *http.Request, target any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" {
		return nil
	}
	return json.Unmarshal(body, target)
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if ip != "" {
				return ip
			}
		}
	}
	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		return xrip
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if strings.TrimSpace(r.RemoteAddr) != "" {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return "unknown"
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		return
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func joinBasePath(basePath, suffix string) string {
	basePath = normalizeBasePath(basePath)
	if basePath == "/" {
		return path.Clean("/" + strings.TrimPrefix(suffix, "/"))
	}
	return basePath + "/" + strings.TrimPrefix(suffix, "/")
}

func normalizeBasePath(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || v == "/" {
		return "/"
	}
	if !strings.HasPrefix(v, "/") {
		v = "/" + v
	}
	v = path.Clean(v)
	if !strings.HasPrefix(v, "/") {
		v = "/" + v
	}
	if v == "." {
		return "/"
	}
	return v
}

func valueOrDefault(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
