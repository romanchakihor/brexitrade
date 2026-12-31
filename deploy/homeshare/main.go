package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	RootDir string
	LanIP   string
	Port    string
	SmbUser string
	SmbPass string
	QuotaGB int64
}

type FileEntry struct {
	Name       string    `json:"name"`
	RelPath    string    `json:"relPath"`
	IsDir      bool      `json:"isDir"`
	Size       int64     `json:"size"`
	SizeHuman  string    `json:"sizeHuman"`
	ModTime    time.Time `json:"modTime"`
	ModTimeStr string    `json:"modTimeStr"`
	Ext        string    `json:"ext"`
}

type DiskUsage struct {
	FreeBytes  uint64 `json:"freeBytes"`
	TotalBytes uint64 `json:"totalBytes"`
	FreeHuman  string `json:"freeHuman"`
	TotalHuman string `json:"totalHuman"`
	UsedPct    int    `json:"usedPct"`
}

func main() {
	healthFlag := flag.Bool("healthcheck", false, "run local healthcheck")
	flag.Parse()

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8088"
	}

	if *healthFlag {
		client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{Proxy: nil}}
		resp, err := client.Get("http://127.0.0.1:" + port + "/api/ping")
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		os.Exit(0)
	}

	rootDir := strings.TrimSpace(os.Getenv("SHARE_DIR"))
	if rootDir == "" {
		rootDir = "/share"
	}
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		log.Fatalf("invalid SHARE_DIR: %v", err)
	}
	if err := os.MkdirAll(absRoot, 0777); err != nil {
		log.Fatalf("mkdir SHARE_DIR: %v", err)
	}
	_ = os.Chmod(absRoot, 0777)

	smbUser := strings.TrimSpace(os.Getenv("SMB_USER"))
	if smbUser == "" {
		smbUser = "home"
	}
	smbPass := strings.TrimSpace(os.Getenv("SMB_PASS"))
	if smbPass == "" {
		smbPass = "home"
	}

	quotaGB := int64(1024)
	if rawQ, ok := os.LookupEnv("HOMESHARE_QUOTA_GB"); ok && strings.TrimSpace(rawQ) != "" {
		if parsed, err := strconv.ParseInt(strings.TrimSpace(rawQ), 10, 64); err == nil && parsed >= 0 {
			quotaGB = parsed
		}
	}

	srv := &Server{
		RootDir: absRoot,
		LanIP:   strings.TrimSpace(os.Getenv("LAN_IP")),
		Port:    port,
		SmbUser: smbUser,
		SmbPass: smbPass,
		QuotaGB: quotaGB,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ping", srv.handlePing)
	mux.HandleFunc("GET /api/list", srv.requireLANOnly(srv.handleList))
	mux.HandleFunc("POST /api/mkdir", srv.requireLANOnly(srv.handleMkdir))
	mux.HandleFunc("POST /api/upload", srv.requireLANOnly(srv.handleUpload))
	mux.HandleFunc("POST /api/rename", srv.requireLANOnly(srv.handleRename))
	mux.HandleFunc("POST /api/delete", srv.requireLANOnly(srv.handleDelete))
	mux.HandleFunc("GET /api/download", srv.requireLANOnly(srv.handleDownload))
	mux.HandleFunc("GET /api/zip", srv.requireLANOnly(srv.handleZip))
	mux.HandleFunc("POST /api/zip", srv.requireLANOnly(srv.handleZip))
	mux.HandleFunc("GET /", srv.requireLANOnly(srv.handleUI))

	httpSrv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("[homeshare] Home LAN File Share listening on :%s (root=%s, lanIP=%s)", port, absRoot, srv.LanIP)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server failed: %v", err)
	}
}

func (s *Server) handlePing(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func isPrivateOrLocalIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()
}

// requireLANOnly blocks any request arriving via Cloudflare or from non-private public internet addresses.
func (s *Server) requireLANOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("CF-Connecting-IP") != "" || r.Header.Get("Cf-Ray") != "" {
			http.Error(w, "Доступ дозволено лише з домашньої локальної мережі (Wi-Fi / LAN).", http.StatusForbidden)
			return
		}
		hostOnly := r.Host
		if h, _, err := net.SplitHostPort(r.Host); err == nil {
			hostOnly = h
		}
		if strings.HasSuffix(strings.ToLower(hostOnly), ".pp.ua") {
			http.Error(w, "Доступ дозволено лише за локальною IP-адресою домашньої мережі.", http.StatusForbidden)
			return
		}

		remoteHost, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			remoteHost = r.RemoteAddr
		}
		ip := net.ParseIP(strings.TrimSpace(remoteHost))
		if !isPrivateOrLocalIP(ip) {
			http.Error(w, "403: Доступ дозволено виключно пристроям у домашній мережі.", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func (s *Server) resolveSafePath(rel string) (string, string, error) {
	cleaned := filepath.Clean("/" + strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/"))
	cleaned = strings.TrimPrefix(cleaned, "/")
	if cleaned == "." {
		cleaned = ""
	}
	full := filepath.Join(s.RootDir, cleaned)
	absFull, err := filepath.Abs(full)
	if err != nil {
		return "", "", errors.New("некоректний шлях")
	}
	if absFull != s.RootDir && !strings.HasPrefix(absFull, s.RootDir+string(os.PathSeparator)) {
		return "", "", errors.New("вихід за межі спільної папки заборонено")
	}
	relSlash := filepath.ToSlash(cleaned)
	return absFull, relSlash, nil
}

func formatBytes(b int64) string {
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
			return fmt.Sprintf("%.1f %s", val, u)
		}
	}
	return fmt.Sprintf("%d Б", b)
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	dirParam := r.URL.Query().Get("dir")
	absDir, relDir, err := s.resolveSafePath(dirParam)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	entries, err := os.ReadDir(absDir)
	if err != nil {
		writeError(w, http.StatusNotFound, "Папку не знайдено")
		return
	}

	items := make([]FileEntry, 0, len(entries))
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
			szHuman = formatBytes(sz)
			ext = strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		}
		items = append(items, FileEntry{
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

	lanHost := s.LanIP
	if lanHost == "" {
		if h, _, err := net.SplitHostPort(r.Host); err == nil && h != "" {
			lanHost = h
		} else {
			lanHost = r.Host
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"currentDir": relDir,
		"items":      items,
		"disk":       s.computeDiskUsage(),
		"connection": map[string]string{
			"lanIp":   lanHost,
			"webUrl":  fmt.Sprintf("http://%s:%s", lanHost, s.Port),
			"smbWin":  fmt.Sprintf("\\\\%s\\HomeShare", lanHost),
			"smbUnix": fmt.Sprintf("smb://%s/HomeShare", lanHost),
			"smbUser": s.SmbUser,
			"smbPass": s.SmbPass,
		},
	})
}

func sanitizeBaseName(name string) string {
	name = strings.TrimSpace(filepath.Base(strings.ReplaceAll(name, "\\", "/")))
	if name == "." || name == ".." || name == "/" || strings.ContainsAny(name, `/\:*?"<>|`) {
		return ""
	}
	return name
}

func (s *Server) handleMkdir(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Dir  string `json:"dir"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректний запит")
		return
	}
	cleanName := sanitizeBaseName(req.Name)
	if cleanName == "" {
		writeError(w, http.StatusBadRequest, "Введіть коректну назву папки (без символів / \\ : * ? \" < > |)")
		return
	}
	absParent, _, err := s.resolveSafePath(req.Dir)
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

func (s *Server) calcUsedBytes() uint64 {
	var used uint64
	_ = filepath.WalkDir(s.RootDir, func(_ string, d fs.DirEntry, err error) error {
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

func (s *Server) computeDiskUsage() DiskUsage {
	fsFree, fsTotal := getRawFsStats(s.RootDir)
	if s.QuotaGB > 0 {
		quotaBytes := uint64(s.QuotaGB) * 1024 * 1024 * 1024
		used := s.calcUsedBytes()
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
		return DiskUsage{
			FreeBytes:  free,
			TotalBytes: quotaBytes,
			FreeHuman:  formatBytes(int64(free)),
			TotalHuman: formatBytes(int64(quotaBytes)),
			UsedPct:    usedPct,
		}
	}
	if fsTotal == 0 {
		return DiskUsage{}
	}
	usedPct := 0
	if fsTotal >= fsFree {
		usedPct = int(((fsTotal - fsFree) * 100) / fsTotal)
	}
	return DiskUsage{
		FreeBytes:  fsFree,
		TotalBytes: fsTotal,
		FreeHuman:  formatBytes(int64(fsFree)),
		TotalHuman: formatBytes(int64(fsTotal)),
		UsedPct:    usedPct,
	}
}

// handleUpload streams multi-gigabyte files directly to disk without buffering in RAM.
func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	dirParam := r.URL.Query().Get("dir")
	absDir, _, err := s.resolveSafePath(dirParam)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if s.QuotaGB > 0 && r.ContentLength > 0 {
		usage := s.computeDiskUsage()
		if uint64(r.ContentLength) > usage.FreeBytes+(8<<20) {
			writeError(w, http.StatusInsufficientStorage, fmt.Sprintf("Недостатньо місця у Домашній папці (доступно %s із %s)", usage.FreeHuman, usage.TotalHuman))
			return
		}
	}

	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "Очікується multipart/form-data завантаження")
		return
	}

	uploaded := make([]string, 0)
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка читання потоку файлу: "+err.Error())
			return
		}
		rawName := part.FileName()
		if rawName == "" {
			_ = part.Close()
			continue
		}
		cleanName := sanitizeBaseName(rawName)
		if cleanName == "" {
			cleanName = fmt.Sprintf("file_%d", time.Now().Unix())
		}

		dstPath := filepath.Join(absDir, cleanName)
		out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
		if err != nil {
			_ = part.Close()
			writeError(w, http.StatusInternalServerError, "Не вдалося записати файл на диск: "+err.Error())
			return
		}

		_, copyErr := io.Copy(out, part)
		_ = out.Close()
		_ = part.Close()
		if copyErr != nil {
			writeError(w, http.StatusInternalServerError, "Помилка збереження файлу: "+copyErr.Error())
			return
		}
		_ = os.Chmod(dstPath, 0666)
		uploaded = append(uploaded, cleanName)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"uploadedCount": len(uploaded),
		"files":         uploaded,
	})
}

func (s *Server) handleRename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path    string `json:"path"`
		NewName string `json:"newName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректний запит")
		return
	}
	if strings.TrimSpace(req.Path) == "" {
		writeError(w, http.StatusBadRequest, "Не вказано файл або папку")
		return
	}
	cleanNew := sanitizeBaseName(req.NewName)
	if cleanNew == "" {
		writeError(w, http.StatusBadRequest, "Некоректна нова назва")
		return
	}
	absOld, _, err := s.resolveSafePath(req.Path)
	if err != nil || absOld == s.RootDir {
		writeError(w, http.StatusBadRequest, "Неможливо перейменувати кореневу папку")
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

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректний запит")
		return
	}
	if strings.TrimSpace(req.Path) == "" {
		writeError(w, http.StatusBadRequest, "Не вказано шлях для видалення")
		return
	}
	absTarget, _, err := s.resolveSafePath(req.Path)
	if err != nil || absTarget == s.RootDir {
		writeError(w, http.StatusBadRequest, "Неможливо видалити кореневу папку")
		return
	}
	if err := os.RemoveAll(absTarget); err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося видалити: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	pathParam := r.URL.Query().Get("path")
	inline := r.URL.Query().Get("inline") == "1"
	absTarget, _, err := s.resolveSafePath(pathParam)
	if err != nil || absTarget == s.RootDir {
		http.Error(w, "Файл не знайдено", http.StatusNotFound)
		return
	}
	info, err := os.Stat(absTarget)
	if err != nil || info.IsDir() {
		http.Error(w, "Файл не знайдено", http.StatusNotFound)
		return
	}
	disp := "attachment"
	if inline {
		disp = "inline"
	}
	encodedName := url.PathEscape(info.Name())
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, disp, strings.ReplaceAll(info.Name(), `"`, ""), encodedName))
	http.ServeFile(w, r, absTarget)
}

func (s *Server) handleZip(w http.ResponseWriter, r *http.Request) {
	dirParam := r.URL.Query().Get("dir")
	selectedPaths := r.URL.Query()["path"]
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		if len(r.Form["dir"]) > 0 && dirParam == "" {
			dirParam = r.FormValue("dir")
		}
		if len(r.Form["path"]) > 0 {
			selectedPaths = append(selectedPaths, r.Form["path"]...)
		}
	}

	absDir, relDir, err := s.resolveSafePath(dirParam)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	type zipTarget struct {
		absPath string
		info    os.FileInfo
	}
	var targets []zipTarget
	for _, rawP := range selectedPaths {
		rawP = strings.TrimSpace(rawP)
		if rawP == "" {
			continue
		}
		absT, _, err := s.resolveSafePath(rawP)
		if err != nil || absT == s.RootDir {
			continue
		}
		if st, statErr := os.Stat(absT); statErr == nil {
			targets = append(targets, zipTarget{absPath: absT, info: st})
		}
	}
	if len(selectedPaths) > 0 && len(targets) == 0 {
		http.Error(w, "Вибрані елементи не знайдено", http.StatusNotFound)
		return
	}

	zipName := "Domashnya_Papka.zip"
	if len(targets) == 1 {
		base := targets[0].info.Name()
		if targets[0].info.IsDir() {
			zipName = base + ".zip"
		} else {
			stem := strings.TrimSuffix(base, filepath.Ext(base))
			if stem == "" {
				stem = base
			}
			zipName = stem + ".zip"
		}
	} else if len(targets) > 1 {
		if relDir != "" {
			zipName = filepath.Base(absDir) + "_vybrane.zip"
		} else {
			zipName = "Domashnya_Papka_vybrane.zip"
		}
	} else if relDir != "" {
		zipName = filepath.Base(absDir) + ".zip"
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, strings.ReplaceAll(zipName, `"`, ""), url.PathEscape(zipName)))

	zw := zip.NewWriter(w)
	defer func() { _ = zw.Close() }()

	seen := make(map[string]bool)
	addEntry := func(absFile string, info os.FileInfo, baseDir string) {
		if strings.HasPrefix(info.Name(), ".") {
			return
		}
		rel, err := filepath.Rel(baseDir, absFile)
		if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
			rel = info.Name()
		}
		relSlash := strings.Trim(filepath.ToSlash(rel), "/")
		if relSlash == "" {
			return
		}
		if info.IsDir() {
			dirKey := relSlash + "/"
			if seen[dirKey] {
				return
			}
			seen[dirKey] = true
			hdr, err := zip.FileInfoHeader(info)
			if err != nil {
				return
			}
			hdr.Name = dirKey
			_, _ = zw.CreateHeader(hdr)
			return
		}
		if seen[relSlash] {
			return
		}
		seen[relSlash] = true
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return
		}
		hdr.Name = relSlash
		hdr.Method = zip.Store
		writer, err := zw.CreateHeader(hdr)
		if err != nil {
			return
		}
		f, err := os.Open(absFile)
		if err != nil {
			return
		}
		_, _ = io.Copy(writer, f)
		_ = f.Close()
	}

	walkTree := func(rootToWalk string, baseForRel string) {
		_ = filepath.Walk(rootToWalk, func(path string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if path != rootToWalk && strings.HasPrefix(info.Name(), ".") {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if path == baseForRel {
				return nil
			}
			addEntry(path, info, baseForRel)
			return nil
		})
	}

	if len(targets) > 0 {
		for _, t := range targets {
			baseForRel := absDir
			if relCheck, err := filepath.Rel(absDir, t.absPath); err != nil || strings.HasPrefix(relCheck, "..") {
				baseForRel = filepath.Dir(t.absPath)
			}
			if t.info.IsDir() {
				walkTree(t.absPath, baseForRel)
			} else {
				addEntry(t.absPath, t.info, baseForRel)
			}
		}
		return
	}

	walkTree(absDir, absDir)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

var uiTmpl = template.Must(template.New("ui").Parse(`<!DOCTYPE html>
<html lang="uk">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>Домашня папка — Спільне сховище файлів</title>
<style>
  :root { color-scheme: light; }
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Inter, Roboto, sans-serif; background: #f1f5f9; color: #0f172a; min-height: 100vh; }
  .topbar { background: #0f172a; color: #fff; padding: 14px 18px; position: sticky; top: 0; z-index: 20; box-shadow: 0 4px 14px rgba(15,23,42,.18); }
  .topbar-inner { max-width: 1120px; margin: 0 auto; display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; }
  .brand { display: flex; align-items: center; gap: 10px; }
  .brand-badge { width: 38px; height: 38px; border-radius: 12px; background: linear-gradient(135deg,#10b981,#06b6d4); color: #022c22; font-weight: 900; display: flex; align-items: center; justify-content: center; font-size: 18px; }
  .brand h1 { font-size: 16px; font-weight: 800; line-height: 1.2; }
  .brand p { font-size: 11px; color: #94a3b8; }
  .disk-pill { background: #1e293b; border: 1px solid #334155; padding: 6px 12px; border-radius: 10px; font-size: 12px; color: #cbd5e1; }
  .disk-pill strong { color: #34d399; }
  .wrap { max-width: 1120px; margin: 0 auto; padding: 18px; display: flex; flex-direction: column; gap: 16px; }
  .card { background: #fff; border: 1px solid #e2e8f0; border-radius: 18px; padding: 16px; box-shadow: 0 1px 3px rgba(15,23,42,.04); }
  .actions { display: flex; flex-wrap: wrap; gap: 10px; align-items: center; justify-content: space-between; }
  .btn-group { display: flex; flex-wrap: wrap; gap: 8px; }
  .btn { border: none; border-radius: 12px; padding: 11px 16px; font-size: 13px; font-weight: 700; cursor: pointer; display: inline-flex; align-items: center; gap: 7px; text-decoration: none; transition: .15s; }
  .btn-primary { background: #10b981; color: #022c22; box-shadow: 0 4px 12px rgba(16,185,129,.25); }
  .btn-primary:hover { background: #34d399; }
  .btn-dark { background: #0f172a; color: #fff; }
  .btn-dark:hover { background: #1e293b; }
  .btn-light { background: #f1f5f9; color: #334155; border: 1px solid #cbd5e1; }
  .btn-light:hover { background: #e2e8f0; }
  .dropzone { border: 2px dashed #10b981; background: #ecfdf5; border-radius: 16px; padding: 18px; text-align: center; color: #065f46; font-size: 13px; font-weight: 600; cursor: pointer; transition: .15s; }
  .dropzone.drag { background: #d1fae5; border-color: #059669; transform: scale(1.005); }
  .progress-wrap { display: none; margin-top: 12px; background: #e2e8f0; border-radius: 999px; height: 10px; overflow: hidden; }
  .progress-bar { height: 100%; width: 0%; background: linear-gradient(90deg,#10b981,#06b6d4); transition: width .12s; }
  .progress-text { display: none; margin-top: 6px; font-size: 12px; font-weight: 700; color: #0f766e; text-align: center; }
  .crumbs { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; font-size: 13px; font-weight: 700; }
  .crumb-btn { background: #f1f5f9; border: 1px solid #e2e8f0; border-radius: 8px; padding: 5px 10px; cursor: pointer; font-weight: 700; font-size: 12px; color: #0f172a; }
  .crumb-btn:hover { background: #e2e8f0; }
  .list { display: flex; flex-direction: column; divide-y: 1px solid #f1f5f9; }
  .row { display: flex; align-items: center; justify-content: space-between; gap: 8px; padding: 7px 8px; border-bottom: 1px solid #f1f5f9; }
  .row:last-child { border-bottom: none; }
  .row:hover { background: #f8fafc; border-radius: 10px; }
  .item-main { display: flex; align-items: center; gap: 9px; min-width: 0; flex: 1; cursor: pointer; }
  .icon { width: 30px; height: 30px; border-radius: 8px; display: flex; align-items: center; justify-content: center; font-size: 15px; flex-shrink: 0; background: #f1f5f9; }
  .icon.dir { background: #fef3c7; }
  .meta { min-width: 0; flex: 1; }
  .name { font-size: 13px; font-weight: 700; color: #0f172a; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .sub { font-size: 11px; color: #64748b; margin-top: 1px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .row-actions { display: flex; align-items: center; gap: 4px; flex-shrink: 0; }
  .icon-btn { border: 1px solid #e2e8f0; background: #fff; border-radius: 8px; padding: 5px 8px; font-size: 11.5px; font-weight: 700; cursor: pointer; color: #334155; text-decoration: none; }
  .icon-btn:hover { background: #f1f5f9; }
  .icon-btn.del:hover { background: #fee2e2; color: #b91c1c; border-color: #fca5a5; }
  .empty { text-align: center; padding: 36px 16px; color: #64748b; font-size: 13px; }
  .help-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 10px; margin-top: 10px; font-size: 12px; }
  .help-box { background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 12px; padding: 11px; line-height: 1.5; }
  .code { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; background: #0f172a; color: #34d399; padding: 3px 7px; border-radius: 6px; font-weight: 700; font-size: 11.5px; user-select: all; display: inline-block; margin-top: 3px; }
  .toast { position: fixed; bottom: 18px; right: 18px; background: #0f172a; color: #fff; padding: 11px 16px; border-radius: 12px; font-size: 12.5px; font-weight: 700; box-shadow: 0 10px 25px rgba(0,0,0,.2); display: none; z-index: 50; }
  @media (max-width: 640px) {
    .wrap { padding: 10px; }
    .card { padding: 11px; }
    .btn { flex: 1; justify-content: center; }
    .btn-group { width: 100%; }
    .row { gap: 6px; padding: 6px 4px; }
    .icon-btn { padding: 4px 6px; font-size: 11px; }
    .hide-xs { display: none; }
  }
</style>
</head>
<body>
  <header class="topbar">
    <div class="topbar-inner">
      <div class="brand">
        <div class="brand-badge">📂</div>
        <div>
          <h1>Домашня папка</h1>
          <p>Спільне сховище файлів на домашньому сервері</p>
        </div>
      </div>
      <div class="disk-pill" id="diskInfo">Завантаження...</div>
    </div>
  </header>

  <main class="wrap">
    <section class="card">
      <div class="actions">
        <div class="btn-group">
          <button class="btn btn-primary" onclick="document.getElementById('fileInput').click()">📤 Завантажити файли / фото</button>
          <button class="btn btn-dark" onclick="createFolder()">📁 Нова папка</button>
          <button class="btn btn-light" id="zipBtn" onclick="downloadZip()">📦 Скачати всю папку ZIP</button>
          <button class="btn btn-light" id="clearSelBtn" style="display:none" onclick="clearSelection()">✕ Скинути вибір</button>
        </div>
        <button class="btn btn-light" onclick="toggleConnectHelp()">📱 Як підключити диск на ПК / Телефоні</button>
      </div>

      <input type="file" id="fileInput" multiple style="display:none" onchange="uploadFiles(this.files)" />

      <div id="dropzone" class="dropzone" style="margin-top:12px" onclick="document.getElementById('fileInput').click()">
        Натисніть сюди, щоб обрати фото/відео/документи з телефона, або перетягніть файли мишкою з ноутбука
      </div>
      <div class="progress-wrap" id="progWrap"><div class="progress-bar" id="progBar"></div></div>
      <div class="progress-text" id="progText"></div>

      <div id="connectHelp" style="display:none; margin-top:14px; padding-top:12px; border-top:1px solid #e2e8f0;">
        <div style="font-size:13px; font-weight:800; color:#0f172a;">Підключення спільної папки в домашній Wi-Fi мережі:</div>
        <div class="help-grid">
          <div class="help-box">
            <strong>📱 Будь-який телефон або браузер:</strong><br/>
            Відкрийте у Safari / Chrome:<br/>
            <span class="code" id="hlpWeb">—</span>
          </div>
          <div class="help-box">
            <strong>💻 Ноутбук Windows 10 / 11 (Провідник):</strong><br/>
            Вставте в адресний рядок Провідника:<br/>
            <span class="code" id="hlpWin">—</span><br/>
            <span style="color:#64748b;">Логін: <b id="hlpUsr">home</b> • Пароль: <b id="hlpPwd">home</b></span>
          </div>
          <div class="help-box">
            <strong>🍏 iPhone («Файли») / macOS / Android:</strong><br/>
            Підключення до сервера SMB:<br/>
            <span class="code" id="hlpSmb">—</span><br/>
            <span style="color:#64748b;">Як <b>Гість (Guest)</b> або <b id="hlpUsr2">home</b> / <b id="hlpPwd2">home</b></span>
          </div>
        </div>
      </div>
    </section>

    <section class="card">
      <div style="display:flex; align-items:center; justify-content:space-between; gap:10px; padding-bottom:10px; border-bottom:1px solid #e2e8f0; margin-bottom:6px;">
        <div class="crumbs" id="breadcrumbs"></div>
        <div style="display:flex; align-items:center; gap:8px;">
          <button class="crumb-btn" id="selectAllBtn" onclick="toggleSelectAll()">☑️ Вибрати всі</button>
          <button class="crumb-btn" onclick="loadDir(currentDir)">↻ Оновити</button>
        </div>
      </div>
      <div id="fileList" class="list"></div>
    </section>
  </main>

  <div class="toast" id="toast"></div>

<script>
let currentDir = '';
let currentItems = [];
let selectedPaths = new Set();

function updateZipButtonState() {
  const btn = document.getElementById('zipBtn');
  const clr = document.getElementById('clearSelBtn');
  const selAll = document.getElementById('selectAllBtn');
  if (selectedPaths.size > 0) {
    btn.textContent = '📦 Скачати вибране ZIP (' + selectedPaths.size + ')';
    btn.style.background = '#2563eb';
    btn.style.color = '#fff';
    btn.style.borderColor = '#2563eb';
    clr.style.display = 'inline-flex';
  } else {
    btn.textContent = '📦 Скачати всю папку ZIP';
    btn.style.background = '';
    btn.style.color = '';
    btn.style.borderColor = '';
    clr.style.display = 'none';
  }
  if (selAll) {
    const allChecked = currentItems.length > 0 && currentItems.every((it) => selectedPaths.has(it.relPath));
    selAll.textContent = allChecked ? '☑️ Зняти всі' : '☑️ Вибрати всі';
  }
}

function clearSelection() {
  selectedPaths.clear();
  renderItems(currentItems);
  updateZipButtonState();
}

function toggleSelectAll() {
  const allChecked = currentItems.length > 0 && currentItems.every((it) => selectedPaths.has(it.relPath));
  if (allChecked) {
    selectedPaths.clear();
  } else {
    currentItems.forEach((it) => selectedPaths.add(it.relPath));
  }
  renderItems(currentItems);
  updateZipButtonState();
}

function downloadZip() {
  if (selectedPaths.size === 0) {
    window.location.href = '/api/zip?dir=' + encodeURIComponent(currentDir);
    return;
  }
  const form = document.createElement('form');
  form.method = 'POST';
  form.action = '/api/zip';
  form.style.display = 'none';
  const dirIn = document.createElement('input');
  dirIn.type = 'hidden';
  dirIn.name = 'dir';
  dirIn.value = currentDir;
  form.appendChild(dirIn);
  selectedPaths.forEach((p) => {
    const inp = document.createElement('input');
    inp.type = 'hidden';
    inp.name = 'path';
    inp.value = p;
    form.appendChild(inp);
  });
  document.body.appendChild(form);
  form.submit();
  document.body.removeChild(form);
}

function showToast(msg) {
  const t = document.getElementById('toast');
  t.textContent = msg;
  t.style.display = 'block';
  clearTimeout(window.__toastTimer);
  window.__toastTimer = setTimeout(() => { t.style.display = 'none'; }, 3200);
}

function toggleConnectHelp() {
  const el = document.getElementById('connectHelp');
  el.style.display = el.style.display === 'none' ? 'block' : 'none';
}

function fileIcon(it) {
  if (it.isDir) return '📁';
  const e = it.ext;
  if (['jpg','jpeg','png','webp','gif','heic','svg'].includes(e)) return '🖼️';
  if (['mp4','mov','mkv','avi','webm'].includes(e)) return '🎬';
  if (['mp3','wav','flac','m4a','ogg'].includes(e)) return '🎵';
  if (['pdf'].includes(e)) return '📕';
  if (['xls','xlsx','csv'].includes(e)) return '📊';
  if (['doc','docx','txt','md'].includes(e)) return '📄';
  if (['zip','rar','7z','tar','gz'].includes(e)) return '🗜️';
  return '📦';
}

function canInlinePreview(ext) {
  return ['jpg','jpeg','png','webp','gif','svg','pdf','mp4','webm','mp3','txt'].includes(ext);
}

async function loadDir(dir = '') {
  try {
    const res = await fetch('/api/list?dir=' + encodeURIComponent(dir));
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || 'Помилка читання папки');
    const nextDir = data.currentDir || '';
    if (nextDir !== currentDir) {
      selectedPaths.clear();
    }
    currentDir = nextDir;
    currentItems = data.items || [];
    const validSet = new Set(currentItems.map((it) => it.relPath));
    Array.from(selectedPaths).forEach((p) => { if (!validSet.has(p)) selectedPaths.delete(p); });
    updateZipButtonState();

    if (data.disk && data.disk.totalHuman) {
      document.getElementById('diskInfo').innerHTML = 'Вільно: <strong>' + data.disk.freeHuman + '</strong> із ' + data.disk.totalHuman;
    } else {
      document.getElementById('diskInfo').textContent = 'Локальна мережа Wi-Fi';
    }

    if (data.connection) {
      document.getElementById('hlpWeb').textContent = data.connection.webUrl;
      document.getElementById('hlpWin').textContent = data.connection.smbWin;
      document.getElementById('hlpSmb').textContent = data.connection.smbUnix;
      document.getElementById('hlpUsr').textContent = data.connection.smbUser;
      document.getElementById('hlpPwd').textContent = data.connection.smbPass;
      document.getElementById('hlpUsr2').textContent = data.connection.smbUser;
      document.getElementById('hlpPwd2').textContent = data.connection.smbPass;
    }

    renderBreadcrumbs(currentDir);
    renderItems(data.items || []);
  } catch (err) {
    showToast(err.message);
  }
}

function renderBreadcrumbs(dir) {
  const box = document.getElementById('breadcrumbs');
  box.innerHTML = '';
  const rootBtn = document.createElement('button');
  rootBtn.className = 'crumb-btn';
  rootBtn.textContent = '🏠 Головна папка';
  rootBtn.onclick = () => loadDir('');
  box.appendChild(rootBtn);

  if (!dir) return;
  const parts = dir.split('/');
  let acc = '';
  parts.forEach((p) => {
    acc = acc ? acc + '/' + p : p;
    const sep = document.createElement('span');
    sep.textContent = '/';
    sep.style.color = '#94a3b8';
    box.appendChild(sep);

    const target = acc;
    const btn = document.createElement('button');
    btn.className = 'crumb-btn';
    btn.textContent = p;
    btn.onclick = () => loadDir(target);
    box.appendChild(btn);
  });
}

function renderItems(items) {
  const box = document.getElementById('fileList');
  box.innerHTML = '';

  if (currentDir) {
    const upParts = currentDir.split('/');
    upParts.pop();
    const parentDir = upParts.join('/');
    const upRow = document.createElement('div');
    upRow.className = 'row';
    upRow.innerHTML = '<div class="item-main"><div class="icon dir">⬆️</div><div class="meta"><div class="name">.. (На рівень вище)</div></div></div>';
    upRow.onclick = () => loadDir(parentDir);
    box.appendChild(upRow);
  }

  if (items.length === 0) {
    const emp = document.createElement('div');
    emp.className = 'empty';
    emp.textContent = 'Папка поки порожня. Завантажте сюди перший файл із телефона або ноутбука!';
    box.appendChild(emp);
    return;
  }

  items.forEach((it) => {
    const row = document.createElement('div');
    row.className = 'row';
    if (selectedPaths.has(it.relPath)) {
      row.style.background = '#eff6ff';
      row.style.borderRadius = '12px';
    }

    const cb = document.createElement('input');
    cb.type = 'checkbox';
    cb.checked = selectedPaths.has(it.relPath);
    cb.style.width = '18px';
    cb.style.height = '18px';
    cb.style.cursor = 'pointer';
    cb.style.accentColor = '#2563eb';
    cb.style.flexShrink = '0';
    cb.onchange = () => {
      if (cb.checked) selectedPaths.add(it.relPath);
      else selectedPaths.delete(it.relPath);
      updateZipButtonState();
      row.style.background = cb.checked ? '#eff6ff' : '';
      row.style.borderRadius = cb.checked ? '12px' : '';
    };

    const main = document.createElement('div');
    main.className = 'item-main';
    main.onclick = () => {
      if (it.isDir) {
        loadDir(it.relPath);
      } else if (canInlinePreview(it.ext)) {
        window.open('/api/download?inline=1&path=' + encodeURIComponent(it.relPath), '_blank');
      } else {
        window.location.href = '/api/download?path=' + encodeURIComponent(it.relPath);
      }
    };

    const ic = document.createElement('div');
    ic.className = 'icon' + (it.isDir ? ' dir' : '');
    ic.textContent = fileIcon(it);

    const meta = document.createElement('div');
    meta.className = 'meta';
    const nm = document.createElement('div');
    nm.className = 'name';
    nm.textContent = it.name;
    const sb = document.createElement('div');
    sb.className = 'sub';
    sb.textContent = it.sizeHuman + ' • ' + it.modTimeStr;
    meta.appendChild(nm);
    meta.appendChild(sb);
    main.appendChild(ic);
    main.appendChild(meta);

    const acts = document.createElement('div');
    acts.className = 'row-actions';

    if (it.isDir) {
      const zp = document.createElement('a');
      zp.className = 'icon-btn';
      zp.href = '/api/zip?dir=' + encodeURIComponent(currentDir) + '&path=' + encodeURIComponent(it.relPath);
      zp.innerHTML = '📦<span class="hide-xs"> ZIP</span>';
      zp.title = 'Скачати цю папку у ZIP';
      acts.appendChild(zp);
    } else {
      const dl = document.createElement('a');
      dl.className = 'icon-btn';
      dl.href = '/api/download?path=' + encodeURIComponent(it.relPath);
      dl.textContent = '⬇️';
      dl.title = 'Скачати на пристрій';
      acts.appendChild(dl);
    }

    const rn = document.createElement('button');
    rn.className = 'icon-btn';
    rn.textContent = '✏️';
    rn.title = 'Перейменувати';
    rn.onclick = () => renameItem(it);
    acts.appendChild(rn);

    const del = document.createElement('button');
    del.className = 'icon-btn del';
    del.textContent = '🗑️';
    del.title = 'Видалити';
    del.onclick = () => deleteItem(it);
    acts.appendChild(del);

    row.appendChild(cb);
    row.appendChild(main);
    row.appendChild(acts);
    box.appendChild(row);
  });
}

async function createFolder() {
  const name = prompt('Введіть назву нової папки:');
  if (!name || !name.trim()) return;
  const res = await fetch('/api/mkdir', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ dir: currentDir, name: name.trim() })
  });
  const data = await res.json();
  if (!res.ok) { showToast(data.error || 'Помилка'); return; }
  showToast('Папку «' + data.created + '» створено!');
  loadDir(currentDir);
}

async function renameItem(it) {
  const next = prompt('Нова назва:', it.name);
  if (!next || !next.trim() || next.trim() === it.name) return;
  const res = await fetch('/api/rename', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ path: it.relPath, newName: next.trim() })
  });
  const data = await res.json();
  if (!res.ok) { showToast(data.error || 'Помилка'); return; }
  showToast('Перейменовано на «' + data.renamed + '»');
  loadDir(currentDir);
}

async function deleteItem(it) {
  if (!confirm('Видалити «' + it.name + '»?')) return;
  const res = await fetch('/api/delete', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ path: it.relPath })
  });
  const data = await res.json();
  if (!res.ok) { showToast(data.error || 'Помилка'); return; }
  showToast('Видалено: ' + it.name);
  loadDir(currentDir);
}

function uploadFiles(fileList) {
  if (!fileList || fileList.length === 0) return;
  const fd = new FormData();
  for (let i = 0; i < fileList.length; i++) {
    fd.append('files', fileList[i]);
  }
  const wrap = document.getElementById('progWrap');
  const bar = document.getElementById('progBar');
  const txt = document.getElementById('progText');
  wrap.style.display = 'block';
  txt.style.display = 'block';
  bar.style.width = '0%';
  txt.textContent = 'Завантаження ' + fileList.length + ' файл(ів)... 0%';

  const xhr = new XMLHttpRequest();
  xhr.open('POST', '/api/upload?dir=' + encodeURIComponent(currentDir));
  xhr.upload.onprogress = (e) => {
    if (e.lengthComputable) {
      const pct = Math.round((e.loaded / e.total) * 100);
      bar.style.width = pct + '%';
      txt.textContent = 'Завантаження... ' + pct + '%';
    }
  };
  xhr.onload = () => {
    wrap.style.display = 'none';
    txt.style.display = 'none';
    document.getElementById('fileInput').value = '';
    if (xhr.status >= 200 && xhr.status < 300) {
      showToast('Успішно збережено файлів: ' + fileList.length);
      loadDir(currentDir);
    } else {
      showToast('Помилка завантаження файлу');
    }
  };
  xhr.onerror = () => {
    wrap.style.display = 'none';
    txt.style.display = 'none';
    showToast('Помилка мережі під час передачі файлу');
  };
  xhr.send(fd);
}

const dz = document.getElementById('dropzone');
['dragenter','dragover'].forEach((ev) => dz.addEventListener(ev, (e) => { e.preventDefault(); dz.classList.add('drag'); }));
['dragleave','drop'].forEach((ev) => dz.addEventListener(ev, (e) => { e.preventDefault(); dz.classList.remove('drag'); }));
dz.addEventListener('drop', (e) => {
  if (e.dataTransfer && e.dataTransfer.files.length > 0) {
    uploadFiles(e.dataTransfer.files);
  }
});

loadDir('');
</script>
</body>
</html>`))

func (s *Server) handleUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = uiTmpl.Execute(w, nil)
}
