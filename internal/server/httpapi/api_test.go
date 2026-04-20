package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"tus-real-word/internal/server/config"
	"tus-real-word/internal/server/store"
	"tus-real-word/internal/server/token"
)

type fakeUploadRepo struct {
	infos   map[string]UploadInfo
	content map[string][]byte
}

func (f *fakeUploadRepo) GetUpload(ctx context.Context, id string) (UploadInfo, error) {
	info, ok := f.infos[id]
	if !ok {
		return UploadInfo{}, ErrUploadNotFound
	}
	return info, nil
}

func (f *fakeUploadRepo) OpenReader(ctx context.Context, id string) (io.ReadCloser, error) {
	data, ok := f.content[id]
	if !ok {
		return nil, ErrUploadNotFound
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (f *fakeUploadRepo) DeleteUpload(ctx context.Context, id string) error {
	delete(f.infos, id)
	delete(f.content, id)
	return nil
}

func TestInitEndpointWithoutPassword(t *testing.T) {
	db, err := store.NewSQLite(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatalf("NewSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	cfg := config.Config{
		BasePath:    "/simple-file-share",
		TokenSecret: []byte("secret"),
		Retention:   24 * time.Hour,
	}

	api := NewAPI(cfg, db, &fakeUploadRepo{infos: map[string]UploadInfo{}, content: map[string][]byte{}}, func() time.Time {
		return time.Unix(1700000000, 0).UTC()
	})
	r := NewRouter(cfg.BasePath, api, nil)

	req := httptest.NewRequest(http.MethodPost, "/simple-file-share/api/upload/init", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var resp struct {
		UploadToken string `json:"uploadToken"`
		TusEndpoint string `json:"tusEndpoint"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.TusEndpoint != "/simple-file-share/tus/" {
		t.Fatalf("TusEndpoint = %q", resp.TusEndpoint)
	}
	if resp.UploadToken == "" {
		t.Fatal("UploadToken should not be empty")
	}
	if _, err := token.Verify(cfg.TokenSecret, resp.UploadToken, time.Unix(1700000300, 0)); err != nil {
		t.Fatalf("Verify(upload token) error = %v", err)
	}
}

func TestInitEndpointRateLimit(t *testing.T) {
	db, err := store.NewSQLite(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatalf("NewSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	cfg := config.Config{
		BasePath:                 "/simple-file-share",
		TokenSecret:              []byte("secret"),
		Retention:                24 * time.Hour,
		UploadRateLimitPerMinute: 1,
	}

	api := NewAPI(cfg, db, &fakeUploadRepo{infos: map[string]UploadInfo{}, content: map[string][]byte{}}, func() time.Time {
		return time.Unix(1700000000, 0).UTC()
	})
	r := NewRouter(cfg.BasePath, api, nil)

	newReq := func(addr string) *http.Request {
		req := httptest.NewRequest(http.MethodPost, "/simple-file-share/api/upload/init", bytes.NewBufferString(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = addr
		return req
	}

	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, newReq("10.0.0.1:12345"))
	if rec1.Code != http.StatusOK {
		t.Fatalf("first status = %d, want %d, body = %s", rec1.Code, http.StatusOK, rec1.Body.String())
	}

	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, newReq("10.0.0.1:12346"))
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want %d, body = %s", rec2.Code, http.StatusTooManyRequests, rec2.Body.String())
	}

	rec3 := httptest.NewRecorder()
	r.ServeHTTP(rec3, newReq("10.0.0.2:12345"))
	if rec3.Code != http.StatusOK {
		t.Fatalf("third status = %d, want %d, body = %s", rec3.Code, http.StatusOK, rec3.Body.String())
	}
}

func TestCompletePublicShareAndDownload(t *testing.T) {
	db, err := store.NewSQLite(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatalf("NewSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	now := time.Unix(1700000000, 0).UTC()
	cfg := config.Config{
		BasePath:    "/simple-file-share",
		TokenSecret: []byte("secret"),
		Retention:   24 * time.Hour,
	}
	upToken, err := token.Issue(cfg.TokenSecret, now, time.Hour)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	fake := &fakeUploadRepo{
		infos: map[string]UploadInfo{
			"u1": {
				ID:       "u1",
				Size:     4,
				Offset:   4,
				FileName: "test.bin",
				FileType: "application/octet-stream",
				Token:    upToken,
			},
		},
		content: map[string][]byte{"u1": []byte("test")},
	}

	api := NewAPI(cfg, db, fake, func() time.Time { return now })
	r := NewRouter(cfg.BasePath, api, nil)

	body := bytes.NewBufferString(`{"uploadId":"u1","uploadToken":"` + upToken + `","visibility":"public"}`)
	req := httptest.NewRequest(http.MethodPost, "/simple-file-share/api/upload/complete", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("complete status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var completeResp struct {
		ShareCode        string `json:"shareCode"`
		DownloadURL      string `json:"downloadUrl"`
		Visibility       string `json:"visibility"`
		RequiresPassword bool   `json:"requiresPassword"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &completeResp); err != nil {
		t.Fatalf("decode complete response: %v", err)
	}
	if completeResp.ShareCode == "" || completeResp.DownloadURL == "" {
		t.Fatalf("invalid complete response: %+v", completeResp)
	}
	if completeResp.Visibility != "public" || completeResp.RequiresPassword {
		t.Fatalf("unexpected complete response: %+v", completeResp)
	}

	infoReq := httptest.NewRequest(http.MethodGet, "/simple-file-share/api/share/"+completeResp.ShareCode, nil)
	infoRec := httptest.NewRecorder()
	r.ServeHTTP(infoRec, infoReq)
	if infoRec.Code != http.StatusOK {
		t.Fatalf("share status = %d, want %d body=%s", infoRec.Code, http.StatusOK, infoRec.Body.String())
	}
	var info map[string]any
	if err := json.Unmarshal(infoRec.Body.Bytes(), &info); err != nil {
		t.Fatalf("decode share response: %v", err)
	}
	if got, _ := info["requiresPassword"].(bool); got {
		t.Fatalf("requiresPassword=%v, want false", got)
	}
	if _, ok := info["fileName"]; !ok {
		t.Fatal("public share should include fileName")
	}

	dlReq := httptest.NewRequest(http.MethodGet, "/simple-file-share/download/"+completeResp.ShareCode, nil)
	dlRec := httptest.NewRecorder()
	r.ServeHTTP(dlRec, dlReq)
	if dlRec.Code != http.StatusOK {
		t.Fatalf("download status = %d, want %d body=%s", dlRec.Code, http.StatusOK, dlRec.Body.String())
	}
	if body := dlRec.Body.String(); body != "test" {
		t.Fatalf("download body = %q, want %q", body, "test")
	}
}

func TestCompletePrivateShareNeedsPasswordForInfoAndDownload(t *testing.T) {
	db, err := store.NewSQLite(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatalf("NewSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	now := time.Unix(1700000000, 0).UTC()
	cfg := config.Config{
		BasePath:    "/simple-file-share",
		TokenSecret: []byte("secret"),
		Retention:   24 * time.Hour,
	}
	upToken, err := token.Issue(cfg.TokenSecret, now, time.Hour)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	fake := &fakeUploadRepo{
		infos: map[string]UploadInfo{
			"u1": {
				ID:       "u1",
				Size:     4,
				Offset:   4,
				FileName: "secret.bin",
				FileType: "application/octet-stream",
				Token:    upToken,
			},
		},
		content: map[string][]byte{"u1": []byte("test")},
	}

	api := NewAPI(cfg, db, fake, func() time.Time { return now })
	r := NewRouter(cfg.BasePath, api, nil)

	completeReqBody := bytes.NewBufferString(`{"uploadId":"u1","uploadToken":"` + upToken + `","visibility":"private"}`)
	completeReq := httptest.NewRequest(http.MethodPost, "/simple-file-share/api/upload/complete", completeReqBody)
	completeReq.Header.Set("Content-Type", "application/json")
	completeRec := httptest.NewRecorder()
	r.ServeHTTP(completeRec, completeReq)
	if completeRec.Code != http.StatusOK {
		t.Fatalf("complete status = %d, want %d, body = %s", completeRec.Code, http.StatusOK, completeRec.Body.String())
	}

	var completeResp struct {
		ShareCode        string `json:"shareCode"`
		DownloadURL      string `json:"downloadUrl"`
		Visibility       string `json:"visibility"`
		RequiresPassword bool   `json:"requiresPassword"`
		DownloadPassword string `json:"downloadPassword"`
	}
	if err := json.Unmarshal(completeRec.Body.Bytes(), &completeResp); err != nil {
		t.Fatalf("decode complete response: %v", err)
	}
	if completeResp.Visibility != "private" || !completeResp.RequiresPassword {
		t.Fatalf("unexpected private response: %+v", completeResp)
	}
	if completeResp.DownloadPassword == "" {
		t.Fatal("private complete should return auto generated downloadPassword")
	}

	infoReq := httptest.NewRequest(http.MethodGet, "/simple-file-share/api/share/"+completeResp.ShareCode, nil)
	infoRec := httptest.NewRecorder()
	r.ServeHTTP(infoRec, infoReq)
	if infoRec.Code != http.StatusOK {
		t.Fatalf("share status = %d, want %d, body = %s", infoRec.Code, http.StatusOK, infoRec.Body.String())
	}
	var info map[string]any
	if err := json.Unmarshal(infoRec.Body.Bytes(), &info); err != nil {
		t.Fatalf("decode share response: %v", err)
	}
	if got, _ := info["requiresPassword"].(bool); !got {
		t.Fatalf("requiresPassword=%v, want true", got)
	}
	if _, ok := info["fileName"]; ok {
		t.Fatal("private share info must not expose fileName before unlock")
	}
	if _, ok := info["size"]; ok {
		t.Fatal("private share info must not expose size before unlock")
	}
	if _, ok := info["downloadUrl"]; ok {
		t.Fatal("private share info must not expose downloadUrl before unlock")
	}

	wrongUnlock := httptest.NewRequest(http.MethodPost, "/simple-file-share/api/share/"+completeResp.ShareCode+"/unlock", bytes.NewBufferString(`{"downloadPassword":"bad"}`))
	wrongUnlock.Header.Set("Content-Type", "application/json")
	wrongUnlockRec := httptest.NewRecorder()
	r.ServeHTTP(wrongUnlockRec, wrongUnlock)
	if wrongUnlockRec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong unlock status = %d, want %d body=%s", wrongUnlockRec.Code, http.StatusUnauthorized, wrongUnlockRec.Body.String())
	}

	unlock := httptest.NewRequest(http.MethodPost, "/simple-file-share/api/share/"+completeResp.ShareCode+"/unlock", bytes.NewBufferString(`{"downloadPassword":"`+completeResp.DownloadPassword+`"}`))
	unlock.Header.Set("Content-Type", "application/json")
	unlockRec := httptest.NewRecorder()
	r.ServeHTTP(unlockRec, unlock)
	if unlockRec.Code != http.StatusOK {
		t.Fatalf("unlock status = %d, want %d body=%s", unlockRec.Code, http.StatusOK, unlockRec.Body.String())
	}

	dlNoPass := httptest.NewRequest(http.MethodGet, "/simple-file-share/download/"+completeResp.ShareCode, nil)
	dlNoPassRec := httptest.NewRecorder()
	r.ServeHTTP(dlNoPassRec, dlNoPass)
	if dlNoPassRec.Code != http.StatusUnauthorized {
		t.Fatalf("download(no password) status = %d, want %d body=%s", dlNoPassRec.Code, http.StatusUnauthorized, dlNoPassRec.Body.String())
	}

	dlReq := httptest.NewRequest(http.MethodGet, "/simple-file-share/download/"+completeResp.ShareCode, nil)
	dlReq.Header.Set("X-Download-Password", completeResp.DownloadPassword)
	dlRec := httptest.NewRecorder()
	r.ServeHTTP(dlRec, dlReq)
	if dlRec.Code != http.StatusOK {
		t.Fatalf("download status = %d, want %d body=%s", dlRec.Code, http.StatusOK, dlRec.Body.String())
	}
	if body := dlRec.Body.String(); body != "test" {
		t.Fatalf("download body = %q, want %q", body, "test")
	}
}

func TestCompleteRejectsUnfinishedUpload(t *testing.T) {
	db, err := store.NewSQLite(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatalf("NewSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	now := time.Unix(1700000000, 0).UTC()
	cfg := config.Config{
		BasePath:    "/simple-file-share",
		TokenSecret: []byte("secret"),
		Retention:   24 * time.Hour,
	}
	uploadToken, err := token.Issue(cfg.TokenSecret, now, time.Hour)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	fake := &fakeUploadRepo{
		infos: map[string]UploadInfo{
			"u1": {
				ID:       "u1",
				Size:     10,
				Offset:   2,
				FileName: "partial.bin",
				FileType: "application/octet-stream",
				Token:    uploadToken,
			},
		},
		content: map[string][]byte{"u1": []byte("xx")},
	}
	api := NewAPI(cfg, db, fake, func() time.Time { return now })
	r := NewRouter(cfg.BasePath, api, nil)

	body := bytes.NewBufferString(`{"uploadId":"u1","uploadToken":"` + uploadToken + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/simple-file-share/api/upload/complete", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestCompleteAllowsExpiredTokenForFinishedUpload(t *testing.T) {
	db, err := store.NewSQLite(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatalf("NewSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	now := time.Unix(1700000000, 0).UTC()
	cfg := config.Config{
		BasePath:    "/simple-file-share",
		TokenSecret: []byte("secret"),
		Retention:   24 * time.Hour,
	}
	expiredToken, err := token.Issue(cfg.TokenSecret, now.Add(-2*time.Hour), time.Hour)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	fake := &fakeUploadRepo{
		infos: map[string]UploadInfo{
			"u1": {
				ID:       "u1",
				Size:     4,
				Offset:   4,
				FileName: "done.bin",
				FileType: "application/octet-stream",
				Token:    expiredToken,
			},
		},
		content: map[string][]byte{"u1": []byte("test")},
	}
	api := NewAPI(cfg, db, fake, func() time.Time { return now })
	r := NewRouter(cfg.BasePath, api, nil)

	body := bytes.NewBufferString(`{"uploadId":"u1","uploadToken":"` + expiredToken + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/simple-file-share/api/upload/complete", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
}

func TestCompleteAllowsSignatureValidTokenMismatchForFinishedUpload(t *testing.T) {
	db, err := store.NewSQLite(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatalf("NewSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	now := time.Unix(1700000000, 0).UTC()
	cfg := config.Config{
		BasePath:    "/simple-file-share",
		TokenSecret: []byte("secret"),
		Retention:   24 * time.Hour,
	}
	uploadToken, err := token.Issue(cfg.TokenSecret, now.Add(-2*time.Hour), time.Hour)
	if err != nil {
		t.Fatalf("Issue(uploadToken) error = %v", err)
	}
	anotherValidToken, err := token.Issue(cfg.TokenSecret, now, time.Hour)
	if err != nil {
		t.Fatalf("Issue(anotherValidToken) error = %v", err)
	}

	fake := &fakeUploadRepo{
		infos: map[string]UploadInfo{
			"u1": {
				ID:       "u1",
				Size:     4,
				Offset:   4,
				FileName: "done.bin",
				FileType: "application/octet-stream",
				Token:    uploadToken,
			},
		},
		content: map[string][]byte{"u1": []byte("test")},
	}
	api := NewAPI(cfg, db, fake, func() time.Time { return now })
	r := NewRouter(cfg.BasePath, api, nil)

	body := bytes.NewBufferString(`{"uploadId":"u1","uploadToken":"` + anotherValidToken + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/simple-file-share/api/upload/complete", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
}

func TestIndexDisablesCache(t *testing.T) {
	db, err := store.NewSQLite(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatalf("NewSQLite() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	cfg := config.Config{
		BasePath:    "/simple-file-share",
		TokenSecret: []byte("secret"),
		Retention:   24 * time.Hour,
	}
	api := NewAPI(cfg, db, &fakeUploadRepo{infos: map[string]UploadInfo{}, content: map[string][]byte{}}, nil)
	r := NewRouter(cfg.BasePath, api, nil)

	req := httptest.NewRequest(http.MethodGet, "/simple-file-share/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store, max-age=0" {
		t.Fatalf("Cache-Control = %q, want %q", got, "no-store, max-age=0")
	}
	if got := rec.Header().Get("Pragma"); got != "no-cache" {
		t.Fatalf("Pragma = %q, want %q", got, "no-cache")
	}
}
