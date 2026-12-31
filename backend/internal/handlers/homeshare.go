package handlers

import (
	"archive/zip"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type HomeShareFileEntry struct {
	Name       string    `json:"name"`
	RelPath    string    `json:"relPath"`
	IsDir      bool      `json:"isDir"`
	Size       int64     `json:"size"`
	SizeHuman  string    `json:"sizeHuman"`
	ModTime    time.Time `json:"modTime"`
	ModTimeStr string    `json:"modTimeStr"`
	Ext        string    `json:"ext"`
}

type HomeShareDiskUsage struct {
	FreeBytes  uint64 `json:"freeBytes"`
	TotalBytes uint64 `json:"totalBytes"`
	FreeHuman  string `json:"freeHuman"`
	TotalHuman string `json:"totalHuman"`
	UsedPct    int    `json:"usedPct"`
}

type activeChunkUpload struct {
	ID        string
	TempPath  string
	FinalPath string
	FileName  string
	TotalSize int64
	CreatedAt time.Time
	mu        sync.Mutex
}

var (
	chunkUploadsMu sync.Mutex
	chunkUploads   = make(map[string]*activeChunkUpload)
)

func formatBytesUA(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d Б", b)
	}
	units := []string{"КБ", "МБ", "ГБ", "ТБ"}
	val := float64(b)
	for i, u := range units {
		val /= 1024.0
		if val < 1024.0 || i == len(units)-1 {
			if val >= 100 {
				return fmt.Sprintf("%.0f %s", val, u)
			}
			return fmt.Sprintf("%.2f %s", val, u)
		}
	}
	return fmt.Sprintf("%d Б", b)
}

func calcHomeShareUsedBytes(root string) uint64 {
	var used uint64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil && info.Size() > 0 {
			used += uint64(info.Size())
		}
		return nil
	})
	return used
}

func (s *Server) computeHomeShareDiskUsage(absRoot string) HomeShareDiskUsage {
	fsFree, fsTotal := getRawFsStats(absRoot)
	if s.Cfg.HomeShareQuotaGB > 0 {
		quotaBytes := uint64(s.Cfg.HomeShareQuotaGB) * 1024 * 1024 * 1024
		used := calcHomeShareUsedBytes(absRoot)
		var free uint64
		if quotaBytes > used {
			free = quotaBytes - used
		}
		if fsTotal > 0 && fsFree < free {
			free = fsFree
		}
		usedPct := 0
		if quotaBytes > 0 && quotaBytes >= free {
			usedPct = int(((quotaBytes - free) * 100) / quotaBytes)
		}
		return HomeShareDiskUsage{
			FreeBytes:  free,
			TotalBytes: quotaBytes,
			FreeHuman:  formatBytesUA(int64(free)),
			TotalHuman: formatBytesUA(int64(quotaBytes)),
			UsedPct:    usedPct,
		}
	}
	if fsTotal == 0 {
		return HomeShareDiskUsage{}
	}
	usedPct := 0
	if fsTotal >= fsFree {
		usedPct = int(((fsTotal - fsFree) * 100) / fsTotal)
	}
	return HomeShareDiskUsage{
		FreeBytes:  fsFree,
		TotalBytes: fsTotal,
		FreeHuman:  formatBytesUA(int64(fsFree)),
		TotalHuman: formatBytesUA(int64(fsTotal)),
		UsedPct:    usedPct,
	}
}

func (s *Server) ensureHomeShareRoot() (string, error) {
	raw := strings.TrimSpace(s.Cfg.HomeShareDir)
	if raw == "" {
		raw = "./homeshare_data"
	}
	absRoot, err := filepath.Abs(raw)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(absRoot, 0777); err != nil {
		return "", err
	}
	_ = os.Chmod(absRoot, 0777)
	return absRoot, nil
}

func (s *Server) resolveHomeSharePath(rel string) (absRoot string, absTarget string, relSlash string, err error) {
	absRoot, err = s.ensureHomeShareRoot()
	if err != nil {
		return "", "", "", errors.New("не вдалося відкрити кореневу Домашню папку")
	}
	norm := strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/")
	for _, seg := range strings.Split(norm, "/") {
		if seg == ".." {
			return "", "", "", errors.New("вихід за межі Домашньої папки заборонено")
		}
	}
	cleaned := filepath.Clean("/" + norm)
	cleaned = strings.TrimLeft(cleaned, `/\`)
	if cleaned == "." {
		cleaned = ""
	}
	full := filepath.Join(absRoot, cleaned)
	absTarget, err = filepath.Abs(full)
	if err != nil {
		return "", "", "", errors.New("некоректний шлях у Домашній папці")
	}
	if absTarget != absRoot && !strings.HasPrefix(absTarget, absRoot+string(os.PathSeparator)) {
		return "", "", "", errors.New("вихід за межі Домашньої папки заборонено")
	}
	return absRoot, absTarget, filepath.ToSlash(cleaned), nil
}

func sanitizeHomeShareFileName(name string) string {
	base := strings.TrimSpace(filepath.Base(strings.ReplaceAll(name, "\\", "/")))
	if base == "" || base == "." || base == ".." || base == "/" || strings.ContainsAny(base, `/\:*?"<>|`) {
		return ""
	}
	if strings.HasPrefix(base, ".uploading_") {
		return ""
	}
	return base
}

func cleanupStaleUploads() {
	cutoff := time.Now().Add(-24 * time.Hour)
	chunkUploadsMu.Lock()
	defer chunkUploadsMu.Unlock()
	for id, u := range chunkUploads {
		if u.CreatedAt.Before(cutoff) {
			_ = os.Remove(u.TempPath)
			delete(chunkUploads, id)
		}
	}
}

func (s *Server) HandleHomeShareList(w http.ResponseWriter, r *http.Request) {
	cleanupStaleUploads()

	dirParam := r.URL.Query().Get("dir")
	absRoot, absDir, relDir, err := s.resolveHomeSharePath(dirParam)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	entries, err := os.ReadDir(absDir)
	if err != nil {
		writeError(w, http.StatusNotFound, "Папку не знайдено")
		return
	}

	items := make([]HomeShareFileEntry, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		childRel := name
		if relDir != "" {
			childRel = relDir + "/" + name
		}
		isDir := info.IsDir()
		sz := info.Size()
		szHuman := "Папка"
		ext := ""
		if !isDir {
			szHuman = formatBytesUA(sz)
			ext = strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		}
		items = append(items, HomeShareFileEntry{
			Name:       name,
			RelPath:    childRel,
			IsDir:      isDir,
			Size:       sz,
			SizeHuman:  szHuman,
			ModTime:    info.ModTime(),
			ModTimeStr: info.ModTime().Local().Format("02.01.2006 15:04"),
			Ext:        ext,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].IsDir != items[j].IsDir {
			return items[i].IsDir
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	smbInfo := map[string]any{
		"lanIp": s.Cfg.HomeShareLanIP,
	}
	if s.Cfg.HomeShareLanIP != "" {
		webPort := strings.TrimSpace(s.Cfg.HomeShareWebPort)
		if webPort == "" {
			webPort = "8088"
		}
		smbInfo["smbWin"] = fmt.Sprintf(`\\%s\HomeShare`, s.Cfg.HomeShareLanIP)
		smbInfo["smbUnix"] = fmt.Sprintf("smb://%s/HomeShare", s.Cfg.HomeShareLanIP)
		smbInfo["lanWebUrl"] = fmt.Sprintf("http://%s:%s", s.Cfg.HomeShareLanIP, webPort)
		smbInfo["smbUser"] = "home"
		smbInfo["smbPass"] = "home"
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"currentDir": relDir,
		"items":      items,
		"disk":       s.computeHomeShareDiskUsage(absRoot),
		"smb":        smbInfo,
	})
}

func (s *Server) HandleHomeShareMkdir(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Dir  string `json:"dir"`
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректний запит")
		return
	}
	cleanName := sanitizeHomeShareFileName(req.Name)
	if cleanName == "" {
		writeError(w, http.StatusBadRequest, "Введіть коректну назву папки (без символів / \\ : * ? \" < > |)")
		return
	}
	_, absParent, _, err := s.resolveHomeSharePath(req.Dir)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	target := filepath.Join(absParent, cleanName)
	if err := os.MkdirAll(target, 0777); err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося створити папку: "+err.Error())
		return
	}
	_ = os.Chmod(target, 0777)
	writeJSON(w, http.StatusOK, map[string]any{"created": cleanName})
}

func (s *Server) HandleHomeShareRename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path    string `json:"path"`
		NewName string `json:"newName"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректний запит")
		return
	}
	if strings.TrimSpace(req.Path) == "" {
		writeError(w, http.StatusBadRequest, "Не вказано файл або папку")
		return
	}
	cleanNew := sanitizeHomeShareFileName(req.NewName)
	if cleanNew == "" {
		writeError(w, http.StatusBadRequest, "Введіть коректну нову назву")
		return
	}
	absRoot, absOld, _, err := s.resolveHomeSharePath(req.Path)
	if err != nil || absOld == absRoot {
		writeError(w, http.StatusBadRequest, "Неможливо перейменувати кореневу Домашню папку")
		return
	}
	absNew := filepath.Join(filepath.Dir(absOld), cleanNew)
	if _, err := os.Stat(absNew); err == nil {
		writeError(w, http.StatusConflict, "Файл або папка з такою назвою вже існує")
		return
	}
	if err := os.Rename(absOld, absNew); err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося перейменувати: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"renamed": cleanNew})
}

func (s *Server) HandleHomeShareDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректний запит")
		return
	}
	if strings.TrimSpace(req.Path) == "" {
		writeError(w, http.StatusBadRequest, "Не вказано елемент для видалення")
		return
	}
	absRoot, absTarget, _, err := s.resolveHomeSharePath(req.Path)
	if err != nil || absTarget == absRoot {
		writeError(w, http.StatusBadRequest, "Неможливо видалити кореневу Домашню папку")
		return
	}
	if err := os.RemoveAll(absTarget); err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося видалити: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

// HandleHomeShareUploadInit starts a chunked upload session capable of uploading multi-GB movies over Cloudflare HTTPS.
func (s *Server) HandleHomeShareUploadInit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Dir       string `json:"dir"`
		FileName  string `json:"fileName"`
		TotalSize int64  `json:"totalSize"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні параметри завантаження")
		return
	}
	cleanName := sanitizeHomeShareFileName(req.FileName)
	if cleanName == "" {
		writeError(w, http.StatusBadRequest, "Некоректна назва файлу")
		return
	}
	absRoot, absDir, _, err := s.resolveHomeSharePath(req.Dir)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if s.Cfg.HomeShareQuotaGB > 0 && req.TotalSize > 0 {
		usage := s.computeHomeShareDiskUsage(absRoot)
		if uint64(req.TotalSize) > usage.FreeBytes {
			writeError(w, http.StatusInsufficientStorage, fmt.Sprintf("Недостатньо місця у Домашній папці (доступно %s із %s)", usage.FreeHuman, usage.TotalHuman))
			return
		}
	}

	finalPath := filepath.Join(absDir, cleanName)
	if req.TotalSize == 0 {
		f, err := os.OpenFile(finalPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Не вдалося створити файл: "+err.Error())
			return
		}
		_ = f.Close()
		_ = os.Chmod(finalPath, 0666)
		writeJSON(w, http.StatusOK, map[string]any{
			"uploadId":  "",
			"completed": true,
			"fileName":  cleanName,
		})
		return
	}

	var rnd [8]byte
	_, _ = rand.Read(rnd[:])
	uploadID := fmt.Sprintf("%d_%s", time.Now().UnixMilli(), hex.EncodeToString(rnd[:]))
	tempPath := filepath.Join(absDir, ".uploading_"+uploadID+".part")

	f, err := os.OpenFile(tempPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося підготувати тимчасовий файл на сервері: "+err.Error())
		return
	}
	_ = f.Close()

	chunkUploadsMu.Lock()
	chunkUploads[uploadID] = &activeChunkUpload{
		ID:        uploadID,
		TempPath:  tempPath,
		FinalPath: finalPath,
		FileName:  cleanName,
		TotalSize: req.TotalSize,
		CreatedAt: time.Now(),
	}
	chunkUploadsMu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"uploadId":  uploadID,
		"completed": false,
		"fileName":  cleanName,
	})
}

func (s *Server) HandleHomeShareUploadChunk(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Time{})
	_ = rc.SetWriteDeadline(time.Time{})

	uploadID := strings.TrimSpace(r.URL.Query().Get("id"))
	offsetStr := strings.TrimSpace(r.URL.Query().Get("offset"))
	offset, err := strconv.ParseInt(offsetStr, 10, 64)
	if uploadID == "" || err != nil || offset < 0 {
		writeError(w, http.StatusBadRequest, "Некоректний ідентифікатор або зміщення чанка")
		return
	}

	chunkUploadsMu.Lock()
	sess, ok := chunkUploads[uploadID]
	chunkUploadsMu.Unlock()
	if !ok {
		writeError(w, http.StatusNotFound, "Сесію завантаження не знайдено або вона вже завершена")
		return
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if sess.TotalSize > 0 && offset >= sess.TotalSize {
		writeError(w, http.StatusBadRequest, "Зміщення чанка перевищує заявлений розмір файлу")
		return
	}

	f, err := os.OpenFile(sess.TempPath, os.O_WRONLY, 0666)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося відкрити файл чанка: "+err.Error())
		return
	}
	defer func() { _ = f.Close() }()

	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка позиціонування запису: "+err.Error())
		return
	}

	// Cap a single chunk at 64 MB (frontend sends 16 MB chunks) and never allow writing past sess.TotalSize
	maxChunk := int64(64 << 20)
	if sess.TotalSize > 0 && sess.TotalSize-offset < maxChunk {
		maxChunk = sess.TotalSize - offset
	}
	limited := http.MaxBytesReader(w, r.Body, maxChunk)
	written, err := io.Copy(f, limited)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка запису чанка на диск: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"written":    written,
		"nextOffset": offset + written,
	})
}

func (s *Server) HandleHomeShareUploadComplete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UploadID string `json:"uploadId"`
	}
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.UploadID) == "" {
		writeError(w, http.StatusBadRequest, "Не вказано uploadId")
		return
	}

	chunkUploadsMu.Lock()
	sess, ok := chunkUploads[strings.TrimSpace(req.UploadID)]
	if ok {
		delete(chunkUploads, strings.TrimSpace(req.UploadID))
	}
	chunkUploadsMu.Unlock()

	if !ok {
		writeError(w, http.StatusNotFound, "Сесію завантаження не знайдено")
		return
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if sess.TotalSize > 0 {
		if st, err := os.Stat(sess.TempPath); err == nil {
			if st.Size() != sess.TotalSize {
				_ = os.Truncate(sess.TempPath, sess.TotalSize)
			}
		}
	}

	_ = os.Remove(sess.FinalPath)
	if err := os.Rename(sess.TempPath, sess.FinalPath); err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося фіналізувати файл: "+err.Error())
		return
	}
	_ = os.Chmod(sess.FinalPath, 0666)

	writeJSON(w, http.StatusOK, map[string]any{
		"completed": true,
		"fileName":  sess.FileName,
	})
}

func (s *Server) HandleHomeShareUploadAbort(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UploadID string `json:"uploadId"`
	}
	_ = decodeJSON(r, &req)
	id := strings.TrimSpace(req.UploadID)
	if id != "" {
		chunkUploadsMu.Lock()
		sess, ok := chunkUploads[id]
		if ok {
			delete(chunkUploads, id)
		}
		chunkUploadsMu.Unlock()
		if ok {
			_ = os.Remove(sess.TempPath)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"aborted": true})
}

// HandleHomeShareDownload streams files of any size with HTTP 206 Range support for smooth movie watching & resumable downloads.
func (s *Server) HandleHomeShareDownload(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Time{})
	_ = rc.SetWriteDeadline(time.Time{})

	pathParam := r.URL.Query().Get("path")
	inline := r.URL.Query().Get("inline") == "1"

	absRoot, absTarget, _, err := s.resolveHomeSharePath(pathParam)
	if err != nil || absTarget == absRoot {
		http.Error(w, "Файл не знайдено", http.StatusNotFound)
		return
	}
	info, err := os.Stat(absTarget)
	if err != nil || info.IsDir() {
		http.Error(w, "Файл не знайдено", http.StatusNotFound)
		return
	}

	f, err := os.Open(absTarget)
	if err != nil {
		http.Error(w, "Не вдалося відкрити файл", http.StatusInternalServerError)
		return
	}
	defer func() { _ = f.Close() }()

	disp := "attachment"
	if inline {
		disp = "inline"
	}
	safeASCII := strings.ReplaceAll(info.Name(), `"`, "")
	encodedUTF8 := url.PathEscape(info.Name())
	w.Header().Set("Cache-Control", "private, no-store, no-transform")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, disp, safeASCII, encodedUTF8))

	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func (s *Server) HandleHomeShareZip(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Time{})
	_ = rc.SetWriteDeadline(time.Time{})

	dirParam := r.URL.Query().Get("dir")
	_, absDir, relDir, err := s.resolveHomeSharePath(dirParam)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	zipName := "Domashnya_Papka.zip"
	if relDir != "" {
		zipName = filepath.Base(absDir) + ".zip"
	}
	w.Header().Set("Cache-Control", "private, no-store, no-transform")
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, strings.ReplaceAll(zipName, `"`, ""), url.PathEscape(zipName)))

	zw := zip.NewWriter(w)
	defer func() { _ = zw.Close() }()

	_ = filepath.Walk(absDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil || info.IsDir() {
			return nil
		}
		if strings.HasPrefix(info.Name(), ".") {
			return nil
		}
		rel, err := filepath.Rel(absDir, path)
		if err != nil {
			return nil
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return nil
		}
		hdr.Name = filepath.ToSlash(rel)
		hdr.Method = zip.Store // Store without re-compressing huge video/archive files for instant streaming speed
		writer, err := zw.CreateHeader(hdr)
		if err != nil {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		_, _ = io.Copy(writer, f)
		_ = f.Close()
		return nil
	})
}
