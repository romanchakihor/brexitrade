package handlers

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"brexitrade/backend/internal/config"
)

func TestHomeShareChunkedUploadAndRangeStreaming(t *testing.T) {
	tmpDir := t.TempDir()
	srv := &Server{
		Cfg: config.Config{
			HomeShareDir:     tmpDir,
			HomeShareQuotaGB: 1024, // 1 TB quota
		},
	}

	// Verify 1 TB (1024 GiB) folder quota calculation
	usage := srv.computeHomeShareDiskUsage(tmpDir)
	const oneTiB = uint64(1024) * 1024 * 1024 * 1024
	if usage.TotalBytes != oneTiB || usage.TotalHuman != "1.00 ТБ" {
		t.Fatalf("expected 1.00 ТБ (%d bytes), got %s (%d bytes)", oneTiB, usage.TotalHuman, usage.TotalBytes)
	}

	// Reject upload exceeding 1 TB quota (507 Insufficient Storage)
	tooBigPayload, _ := json.Marshal(map[string]any{
		"dir":       "",
		"fileName":  "huge.mkv",
		"totalSize": int64(oneTiB) + 1024,
	})
	tooBigRec := httptest.NewRecorder()
	srv.HandleHomeShareUploadInit(tooBigRec, httptest.NewRequest(http.MethodPost, "/api/admin/homeshare/upload/init", bytes.NewReader(tooBigPayload)))
	if tooBigRec.Code != http.StatusInsufficientStorage {
		t.Fatalf("expected 507 Insufficient Storage for >1TB file, got %d", tooBigRec.Code)
	}

	// 1. Reject path traversal attempts
	if _, _, _, err := srv.resolveHomeSharePath("../../etc/passwd"); err == nil {
		t.Fatal("expected path traversal error")
	}

	// 2. Create subfolder "Фільми"
	mkdirBody := bytes.NewBufferString(`{"dir":"","name":"Фільми"}`)
	mkdirRec := httptest.NewRecorder()
	srv.HandleHomeShareMkdir(mkdirRec, httptest.NewRequest(http.MethodPost, "/api/admin/homeshare/mkdir", mkdirBody))
	if mkdirRec.Code != http.StatusOK {
		t.Fatalf("mkdir failed: %d %s", mkdirRec.Code, mkdirRec.Body.String())
	}

	// 3. Init chunked movie upload (2 chunks)
	movieData := []byte("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-MOVIE-STREAM-TEST-PAYLOAD")
	initPayload, _ := json.Marshal(map[string]any{
		"dir":       "Фільми",
		"fileName":  "avatar_4k.mp4",
		"totalSize": len(movieData),
	})
	initRec := httptest.NewRecorder()
	srv.HandleHomeShareUploadInit(initRec, httptest.NewRequest(http.MethodPost, "/api/admin/homeshare/upload/init", bytes.NewReader(initPayload)))
	if initRec.Code != http.StatusOK {
		t.Fatalf("upload init failed: %d %s", initRec.Code, initRec.Body.String())
	}
	var initResp struct {
		UploadID string `json:"uploadId"`
	}
	if err := json.Unmarshal(initRec.Body.Bytes(), &initResp); err != nil || initResp.UploadID == "" {
		t.Fatalf("unexpected init response: %v %s", err, initRec.Body.String())
	}

	// 4. Upload chunk 1 (first 20 bytes) and chunk 2 (remaining bytes)
	chunk1 := movieData[:20]
	chunk2 := movieData[20:]

	c1Rec := httptest.NewRecorder()
	srv.HandleHomeShareUploadChunk(c1Rec, httptest.NewRequest(http.MethodPost, "/api/admin/homeshare/upload/chunk?id="+initResp.UploadID+"&offset=0", bytes.NewReader(chunk1)))
	if c1Rec.Code != http.StatusOK {
		t.Fatalf("chunk 1 failed: %d %s", c1Rec.Code, c1Rec.Body.String())
	}

	c2Rec := httptest.NewRecorder()
	srv.HandleHomeShareUploadChunk(c2Rec, httptest.NewRequest(http.MethodPost, "/api/admin/homeshare/upload/chunk?id="+initResp.UploadID+"&offset=20", bytes.NewReader(chunk2)))
	if c2Rec.Code != http.StatusOK {
		t.Fatalf("chunk 2 failed: %d %s", c2Rec.Code, c2Rec.Body.String())
	}

	// 5. Complete upload
	compPayload, _ := json.Marshal(map[string]any{"uploadId": initResp.UploadID})
	compRec := httptest.NewRecorder()
	srv.HandleHomeShareUploadComplete(compRec, httptest.NewRequest(http.MethodPost, "/api/admin/homeshare/upload/complete", bytes.NewReader(compPayload)))
	if compRec.Code != http.StatusOK {
		t.Fatalf("upload complete failed: %d %s", compRec.Code, compRec.Body.String())
	}

	// 6. Test HTTP 206 Partial Content Range streaming (essential for seeking in large MP4/MKV movies)
	dlReq := httptest.NewRequest(http.MethodGet, "/api/admin/homeshare/download?path=%D0%A4%D1%96%D0%BB%D1%8C%D0%BC%D0%B8/avatar_4k.mp4&inline=1", nil)
	dlReq.Header.Set("Range", "bytes=10-25")
	dlRec := httptest.NewRecorder()
	srv.HandleHomeShareDownload(dlRec, dlReq)
	if dlRec.Code != http.StatusPartialContent {
		t.Fatalf("expected 206 Partial Content, got %d (%s)", dlRec.Code, dlRec.Body.String())
	}
	if got := dlRec.Body.String(); got != string(movieData[10:26]) {
		t.Fatalf("range mismatch: expected %q, got %q", string(movieData[10:26]), got)
	}

	// 7. Test selective ZIP download (only selected file + selected folder, excluding unselected file)
	_ = os.WriteFile(filepath.Join(tmpDir, "keep_me.txt"), []byte("selected-file"), 0666)
	_ = os.WriteFile(filepath.Join(tmpDir, "skip_me.txt"), []byte("unselected-file"), 0666)

	prepBody, _ := json.Marshal(map[string]any{
		"dir":   "",
		"paths": []string{"keep_me.txt", "Фільми"},
	})
	prepRec := httptest.NewRecorder()
	srv.HandleHomeShareZipPrepare(prepRec, httptest.NewRequest(http.MethodPost, "/api/admin/homeshare/zip/prepare", bytes.NewReader(prepBody)))
	if prepRec.Code != http.StatusOK {
		t.Fatalf("zip prepare failed: %d %s", prepRec.Code, prepRec.Body.String())
	}
	var prepResp struct {
		ZipID string `json:"zipId"`
	}
	_ = json.Unmarshal(prepRec.Body.Bytes(), &prepResp)

	zipRec := httptest.NewRecorder()
	srv.HandleHomeShareZip(zipRec, httptest.NewRequest(http.MethodGet, "/api/admin/homeshare/zip?id="+prepResp.ZipID, nil))
	if zipRec.Code != http.StatusOK {
		t.Fatalf("selective zip failed: %d", zipRec.Code)
	}
	zr, err := zip.NewReader(bytes.NewReader(zipRec.Body.Bytes()), int64(zipRec.Body.Len()))
	if err != nil {
		t.Fatalf("read zip failed: %v", err)
	}
	entries := make(map[string]bool)
	for _, zf := range zr.File {
		entries[zf.Name] = true
	}
	if !entries["keep_me.txt"] || !entries["Фільми/avatar_4k.mp4"] {
		t.Fatalf("expected keep_me.txt and Фільми/avatar_4k.mp4 in zip, got %v", entries)
	}
	if entries["skip_me.txt"] {
		t.Fatalf("did not expect unselected skip_me.txt in zip, got %v", entries)
	}
}
