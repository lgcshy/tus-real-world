package app

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tus-real-word/internal/server/config"
)

func TestEndToEndTusFlow(t *testing.T) {
	cfg := config.Config{
		BasePath:                 "/simple-file-share",
		ListenAddr:               ":3380",
		DataDir:                  filepath.Join(t.TempDir(), "data"),
		TokenSecret:              []byte("secret"),
		Retention:                24 * time.Hour,
		CleanupInterval:          10 * time.Minute,
		MaxUploadSizeMB:          1024,
		UploadRateLimitPerMinute: 60,
	}

	app, err := New(cfg, func() time.Time { return time.Unix(1700000000, 0).UTC() })
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	r := app.Handler()

	initReq := httptest.NewRequest(http.MethodPost, "/simple-file-share/api/upload/init", bytes.NewBufferString(`{}`))
	initReq.Header.Set("Content-Type", "application/json")
	initRec := httptest.NewRecorder()
	r.ServeHTTP(initRec, initReq)
	if initRec.Code != http.StatusOK {
		t.Fatalf("init status = %d, want %d, body = %s", initRec.Code, http.StatusOK, initRec.Body.String())
	}
	var initResp struct {
		UploadToken string `json:"uploadToken"`
		TusEndpoint string `json:"tusEndpoint"`
	}
	if err := json.Unmarshal(initRec.Body.Bytes(), &initResp); err != nil {
		t.Fatalf("decode init response: %v", err)
	}

	uploadMeta := strings.Join([]string{
		"filename " + base64.StdEncoding.EncodeToString([]byte("test.bin")),
		"filetype " + base64.StdEncoding.EncodeToString([]byte("application/octet-stream")),
		"token " + base64.StdEncoding.EncodeToString([]byte(initResp.UploadToken)),
	}, ",")

	createReq := httptest.NewRequest(http.MethodPost, initResp.TusEndpoint, nil)
	createReq.Header.Set("Tus-Resumable", "1.0.0")
	createReq.Header.Set("Upload-Length", "4")
	createReq.Header.Set("Upload-Metadata", uploadMeta)
	createRec := httptest.NewRecorder()
	r.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d, body = %s", createRec.Code, http.StatusCreated, createRec.Body.String())
	}
	location := createRec.Header().Get("Location")
	if location == "" {
		t.Fatal("missing Location header")
	}

	patchReq := httptest.NewRequest(http.MethodPatch, location, bytes.NewReader([]byte("test")))
	patchReq.Header.Set("Tus-Resumable", "1.0.0")
	patchReq.Header.Set("Upload-Offset", "0")
	patchReq.Header.Set("Content-Type", "application/offset+octet-stream")
	patchRec := httptest.NewRecorder()
	r.ServeHTTP(patchRec, patchReq)
	if patchRec.Code != http.StatusNoContent {
		t.Fatalf("patch status = %d, want %d, body = %s", patchRec.Code, http.StatusNoContent, patchRec.Body.String())
	}

	uploadID := location[strings.LastIndex(location, "/")+1:]
	completeBody := bytes.NewBufferString(`{"uploadId":"` + uploadID + `","uploadToken":"` + initResp.UploadToken + `","visibility":"public"}`)
	completeReq := httptest.NewRequest(http.MethodPost, "/simple-file-share/api/upload/complete", completeBody)
	completeReq.Header.Set("Content-Type", "application/json")
	completeRec := httptest.NewRecorder()
	r.ServeHTTP(completeRec, completeReq)
	if completeRec.Code != http.StatusOK {
		t.Fatalf("complete status = %d, want %d, body = %s", completeRec.Code, http.StatusOK, completeRec.Body.String())
	}
	var completeResp struct {
		ShareCode string `json:"shareCode"`
	}
	if err := json.Unmarshal(completeRec.Body.Bytes(), &completeResp); err != nil {
		t.Fatalf("decode complete response: %v", err)
	}

	dlReq := httptest.NewRequest(http.MethodGet, "/simple-file-share/download/"+completeResp.ShareCode, nil)
	dlRec := httptest.NewRecorder()
	r.ServeHTTP(dlRec, dlReq)
	if dlRec.Code != http.StatusOK {
		t.Fatalf("download status = %d, want %d, body = %s", dlRec.Code, http.StatusOK, dlRec.Body.String())
	}
	b, err := io.ReadAll(dlRec.Body)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if string(b) != "test" {
		t.Fatalf("downloaded = %q, want %q", string(b), "test")
	}
}
