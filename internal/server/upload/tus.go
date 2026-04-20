package upload

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/tus/tusd/v2/pkg/filestore"
	"github.com/tus/tusd/v2/pkg/handler"
	"github.com/tus/tusd/v2/pkg/s3store"

	"tus-real-word/internal/server/config"
	"tus-real-word/internal/server/httpapi"
	"tus-real-word/internal/server/token"
)

type tusStore interface {
	handler.DataStore
	handler.TerminaterDataStore
	UseIn(*handler.StoreComposer)
}

type TusService struct {
	store       tusStore
	unrouted    *handler.UnroutedHandler
	routePrefix string
	httpHandler http.Handler
}

func NewTusServiceFromConfig(cfg config.Config, now func() time.Time) (*TusService, error) {
	store, err := newStore(cfg)
	if err != nil {
		return nil, err
	}
	return newTusService(cfg.BasePath, store, cfg.TokenSecret, cfg.MaxUploadSizeBytes(), now)
}

func NewTusService(basePath, dataDir string, secret []byte, maxSizeBytes int64, now func() time.Time) (*TusService, error) {
	store, err := newFileStore(dataDir)
	if err != nil {
		return nil, err
	}
	return newTusService(basePath, store, secret, maxSizeBytes, now)
}

func newTusService(basePath string, store tusStore, secret []byte, maxSizeBytes int64, now func() time.Time) (*TusService, error) {
	if now == nil {
		now = time.Now
	}
	composer := handler.NewStoreComposer()
	store.UseIn(composer)

	tusBase := tusBasePath(basePath)
	uh, err := handler.NewUnroutedHandler(handler.Config{
		StoreComposer:           composer,
		MaxSize:                 maxSizeBytes,
		BasePath:                tusBase,
		RespectForwardedHeaders: true,
		DisableDownload:         true,
		PreUploadCreateCallback: func(hook handler.HookEvent) (handler.HTTPResponse, handler.FileInfoChanges, error) {
			if err := ValidateCreateHook(secret, now().UTC(), hook); err != nil {
				return handler.HTTPResponse{}, handler.FileInfoChanges{}, err
			}
			return handler.HTTPResponse{}, handler.FileInfoChanges{}, nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create tus handler: %w", err)
	}

	s := &TusService{
		store:       store,
		unrouted:    uh,
		routePrefix: strings.TrimSuffix(tusBase, "/"),
	}
	s.httpHandler = uh.Middleware(http.HandlerFunc(s.dispatch))
	return s, nil
}

func newStore(cfg config.Config) (tusStore, error) {
	switch cfg.Storage.Type {
	case "", config.StorageFile:
		uploadDir := strings.TrimSpace(cfg.Storage.File.UploadDir)
		if uploadDir == "" {
			uploadDir = filepath.Join(cfg.DataDir, "uploads")
		}
		return newFileStore(uploadDir)
	case config.StorageS3:
		return newS3Store(cfg.Storage.S3)
	default:
		return nil, fmt.Errorf("unsupported storage type %q", cfg.Storage.Type)
	}
}

func newFileStore(dataDir string) (filestore.FileStore, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return filestore.FileStore{}, fmt.Errorf("create upload dir: %w", err)
	}
	return filestore.New(dataDir), nil
}

func newS3Store(cfg config.S3StorageConfig) (s3store.S3Store, error) {
	awsCfg := aws.Config{
		Region: cfg.Region,
	}
	if strings.TrimSpace(cfg.AccessKeyID) != "" || strings.TrimSpace(cfg.SecretAccessKey) != "" {
		awsCfg.Credentials = credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, "")
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if strings.TrimSpace(cfg.Endpoint) != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
		}
		o.UsePathStyle = cfg.UsePathStyle
	})

	store := s3store.New(cfg.Bucket, client)
	store.ObjectPrefix = strings.TrimSpace(cfg.ObjectPrefix)
	store.MetadataObjectPrefix = strings.TrimSpace(cfg.MetadataPrefix)
	store.TemporaryDirectory = strings.TrimSpace(cfg.TemporaryDir)
	if cfg.PartSizeMB > 0 {
		store.PreferredPartSize = cfg.PartSizeMB * 1024 * 1024
	}
	return store, nil
}

func (s *TusService) Handler() http.Handler {
	return s.httpHandler
}

func (s *TusService) dispatch(w http.ResponseWriter, r *http.Request) {
	relPath, ok := s.relativePath(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}

	req := cloneRequestWithPath(r, relPath)
	trimmed := strings.Trim(relPath, "/")
	if trimmed == "" {
		switch req.Method {
		case http.MethodPost:
			s.unrouted.PostFile(w, req)
		case http.MethodOptions:
			w.WriteHeader(http.StatusNoContent)
		default:
			w.Header().Set("Allow", "POST")
			w.WriteHeader(http.StatusMethodNotAllowed)
			_, _ = w.Write([]byte("method not allowed"))
		}
		return
	}

	switch req.Method {
	case http.MethodHead:
		s.unrouted.HeadFile(w, req)
	case http.MethodPatch:
		s.unrouted.PatchFile(w, req)
	case http.MethodDelete:
		s.unrouted.DelFile(w, req)
	case http.MethodOptions:
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "HEAD, PATCH, DELETE")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = w.Write([]byte("method not allowed"))
	}
}

func (s *TusService) relativePath(fullPath string) (string, bool) {
	if fullPath == s.routePrefix {
		return "/", true
	}
	if strings.HasPrefix(fullPath, s.routePrefix+"/") {
		return strings.TrimPrefix(fullPath, s.routePrefix), true
	}
	return "", false
}

func cloneRequestWithPath(r *http.Request, relPath string) *http.Request {
	req := r.Clone(r.Context())
	u := *r.URL
	u.Path = relPath
	req.URL = &u
	return req
}

func (s *TusService) GetUpload(ctx context.Context, id string) (httpapi.UploadInfo, error) {
	upload, err := s.store.GetUpload(ctx, id)
	if err != nil {
		return httpapi.UploadInfo{}, mapStoreError(err)
	}
	info, err := upload.GetInfo(ctx)
	if err != nil {
		return httpapi.UploadInfo{}, mapStoreError(err)
	}
	return ToUploadInfo(info), nil
}

func (s *TusService) OpenReader(ctx context.Context, id string) (io.ReadCloser, error) {
	upload, err := s.store.GetUpload(ctx, id)
	if err != nil {
		return nil, mapStoreError(err)
	}
	reader, err := upload.GetReader(ctx)
	if err != nil {
		return nil, mapStoreError(err)
	}
	return reader, nil
}

func (s *TusService) DeleteUpload(ctx context.Context, id string) error {
	upload, err := s.store.GetUpload(ctx, id)
	if err != nil {
		return mapStoreError(err)
	}
	term := s.store.AsTerminatableUpload(upload)
	if term == nil {
		return errors.New("upload store does not support termination")
	}
	if err := term.Terminate(ctx); err != nil {
		return mapStoreError(err)
	}
	return nil
}

func ValidateCreateHook(secret []byte, now time.Time, hook handler.HookEvent) error {
	tok := hook.Upload.MetaData["token"]
	if tok == "" {
		return handler.NewError("ERR_INVALID_UPLOAD_TOKEN", "missing upload token", http.StatusUnauthorized)
	}
	if _, err := token.Verify(secret, tok, now); err != nil {
		return handler.NewError("ERR_INVALID_UPLOAD_TOKEN", "invalid or expired upload token", http.StatusUnauthorized)
	}
	return nil
}

func ToUploadInfo(info handler.FileInfo) httpapi.UploadInfo {
	return httpapi.UploadInfo{
		ID:       info.ID,
		Size:     info.Size,
		Offset:   info.Offset,
		FileName: displayFilename(info.MetaData),
		FileType: info.MetaData["filetype"],
		Token:    info.MetaData["token"],
	}
}

func displayFilename(metadata handler.MetaData) string {
	if name := strings.TrimSpace(metadata["filename"]); name != "" {
		return name
	}
	if metadata["filename_encoding"] == "base64" {
		decoded, err := base64.StdEncoding.DecodeString(metadata["filename_b64"])
		if err == nil {
			return string(decoded)
		}
	}
	return ""
}

func mapStoreError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, handler.ErrNotFound) || strings.Contains(err.Error(), handler.ErrNotFound.Error()) {
		return httpapi.ErrUploadNotFound
	}
	return err
}

func tusBasePath(basePath string) string {
	basePath = strings.TrimSpace(basePath)
	if basePath == "" || basePath == "/" {
		return "/tus/"
	}
	if !strings.HasPrefix(basePath, "/") {
		basePath = "/" + basePath
	}
	clean := path.Clean(basePath)
	if clean == "." {
		clean = "/"
	}
	if clean == "/" {
		return "/tus/"
	}
	return clean + "/tus/"
}
