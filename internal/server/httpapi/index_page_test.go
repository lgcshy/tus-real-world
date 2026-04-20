package httpapi

import (
	"strings"
	"testing"
)

func TestIndexPageContainsDragAndDropUpload(t *testing.T) {
	mustContain(t, indexHTML, `id="dropZone"`)
	mustContain(t, indexHTML, `id="fileInput"`)
	mustContain(t, indexHTML, `dropZone.addEventListener('drop'`)
}

func TestIndexPageContainsProgressBars(t *testing.T) {
	mustContain(t, indexHTML, `id="uploadProgressFill"`)
	mustContain(t, indexHTML, `id="downloadProgressFill"`)
	mustContain(t, indexHTML, `function setProgress`)
}

func TestIndexPageContainsDownloadModes(t *testing.T) {
	mustContain(t, indexHTML, `showSaveFilePicker`)
	mustContain(t, indexHTML, `downloadWithStreamSave`)
	mustContain(t, indexHTML, `downloadWithMemoryFallback`)
}

func TestIndexPageContainsCopyActions(t *testing.T) {
	mustContain(t, indexHTML, `id="copyCodeBtn"`)
	mustContain(t, indexHTML, `id="copyLinkBtn"`)
	mustContain(t, indexHTML, `copyText(`)
}

func TestIndexPageUsesVisibilityBasedUploadWithoutUploadPassword(t *testing.T) {
	mustContain(t, indexHTML, `id="uploadVisibility"`)
	mustContain(t, indexHTML, `id="downloadPasswordInput"`)
	mustContain(t, indexHTML, `var visibility = uploadVisibility.value === 'private' ? 'private' : 'public'`)
	mustContain(t, indexHTML, `var privatePassword = downloadPasswordInput.value.trim()`)
	mustContain(t, indexHTML, `downloadPassword: downloadPassword`)
	mustNotContain(t, indexHTML, `id="uploadPassword"`)
}

func TestIndexPageContainsResumeTokenHandling(t *testing.T) {
	mustContain(t, indexHTML, `previousUploads[0].metadata.token`)
	mustContain(t, indexHTML, `var completionToken = initData.uploadToken`)
}

func TestIndexPageContainsCompleteRetryForTokenMismatch(t *testing.T) {
	mustContain(t, indexHTML, `upload token does not match this upload`)
	mustContain(t, indexHTML, `loadUploadTokenFromTusHead`)
	mustContain(t, indexHTML, `Tus-Resumable': '1.0.0'`)
}

func TestIndexPageContainsPrivateShareUnlockFlow(t *testing.T) {
	mustContain(t, indexHTML, `/api/share/' + encodeURIComponent(code) + '/unlock`)
	mustContain(t, indexHTML, `downloadHeaders['X-Download-Password'] = privatePassword`)
	mustContain(t, indexHTML, `requiresPassword`)
}

func mustContain(t *testing.T, src, substr string) {
	t.Helper()
	if !strings.Contains(src, substr) {
		t.Fatalf("expected indexHTML to contain %q", substr)
	}
}

func mustNotContain(t *testing.T, src, substr string) {
	t.Helper()
	if strings.Contains(src, substr) {
		t.Fatalf("expected indexHTML not to contain %q", substr)
	}
}
