package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	releaseDownloadPrefix = "https://github.com/lvdamaceno/ferrolho/releases/download/"
	maxUpdateSize         = 200 << 20
)

// assetNameFor devolve o nome do pacote desta plataforma na release (ver scripts/package.sh).
func assetNameFor(goos, goarch string) string {
	switch goos {
	case "darwin":
		return "Ferrolho-macos.zip"
	case "windows":
		if goarch == "arm64" {
			return "ferrolho-windows-arm64.zip"
		}
		return "ferrolho-windows-amd64.zip"
	case "linux":
		if goarch == "arm64" {
			return "ferrolho-linux-arm64.tar.gz"
		}
		return "ferrolho-linux-amd64.tar.gz"
	}
	return ""
}

// parseSums lê um SHA256SUMS.txt ("hash  arquivo") e devolve o hash do arquivo pedido.
func parseSums(sums, name string) string {
	for _, ln := range strings.Split(sums, "\n") {
		f := strings.Fields(ln)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name && len(f[0]) == 64 {
			return strings.ToLower(f[0])
		}
	}
	return ""
}

func safeAssetURL(u string) bool {
	p, err := url.Parse(u)
	return err == nil && p.Scheme == "https" && strings.HasPrefix(u, releaseDownloadPrefix)
}

// downloadsDir é a pasta Downloads do usuário (ou a pasta pessoal, se não existir).
func downloadsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return os.TempDir()
	}
	if d := filepath.Join(home, "Downloads"); dirExists(d) {
		return d
	}
	return home
}

func dirExists(p string) bool { st, err := os.Stat(p); return err == nil && st.IsDir() }

func revealInFolder(path string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", "-R", path)
	case "windows":
		c = exec.Command("explorer", "/select,"+path)
	default:
		c = exec.Command("xdg-open", filepath.Dir(path))
	}
	_ = c.Start()
}

func httpGet(r *http.Request, rawURL string, limit int64, timeout time.Duration) (io.ReadCloser, error) {
	req, _ := http.NewRequestWithContext(r.Context(), "GET", rawURL, nil)
	req.Header.Set("User-Agent", "ferrolho")
	resp, err := (&http.Client{Timeout: timeout}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("sem conexão com o GitHub")
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil, fmt.Errorf("o GitHub respondeu %d", resp.StatusCode)
	}
	return struct {
		io.Reader
		io.Closer
	}{io.LimitReader(resp.Body, limit+1), resp.Body}, nil
}

// updateDownload baixa o pacote da última release para Downloads e confere o SHA-256 com
// o SHA256SUMS.txt da mesma release. Não instala nem substitui nada: abre a pasta e o
// usuário instala. Só roda quando o usuário clica (como a verificação de versão).
func (s *Server) updateDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		jsonErr(w, 405, "método não permitido")
		return
	}
	name := assetNameFor(runtime.GOOS, runtime.GOARCH)
	if name == "" {
		jsonErr(w, 400, "sem pacote para este sistema")
		return
	}
	markEgress(r, egUpdate)
	req, _ := http.NewRequestWithContext(r.Context(), "GET", latestReleaseURL, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ferrolho")
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		jsonErr(w, 502, "sem conexão com o GitHub")
		return
	}
	defer resp.Body.Close()
	var rel struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
			Size int64  `json:"size"`
		} `json:"assets"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(http.MaxBytesReader(w, resp.Body, 1<<20)).Decode(&rel) != nil || rel.Tag == "" {
		jsonErr(w, 502, fmt.Sprintf("resposta inesperada do GitHub (%d)", resp.StatusCode))
		return
	}
	if _, ok := parseVersion(rel.Tag); !ok || strings.ContainsAny(rel.Tag, `/\`) {
		jsonErr(w, 502, "versão da release inválida")
		return
	}
	var pkgURL, sumsURL string
	var pkgSize int64
	for _, a := range rel.Assets {
		if a.Name == name {
			pkgURL, pkgSize = a.URL, a.Size
		}
		if a.Name == "SHA256SUMS.txt" {
			sumsURL = a.URL
		}
	}
	if pkgURL == "" || sumsURL == "" || !safeAssetURL(pkgURL) || !safeAssetURL(sumsURL) {
		jsonErr(w, 502, "a release não tem o pacote ou o SHA256SUMS.txt desta plataforma")
		return
	}
	if pkgSize <= 0 || pkgSize > maxUpdateSize {
		jsonErr(w, 502, "tamanho do pacote inesperado")
		return
	}
	sb, err := httpGet(r, sumsURL, 64<<10, 15*time.Second)
	if err != nil {
		jsonErr(w, 502, err.Error())
		return
	}
	sumsB, _ := io.ReadAll(sb)
	sb.Close()
	want := parseSums(string(sumsB), name)
	if want == "" {
		jsonErr(w, 502, "o SHA256SUMS.txt não lista "+name)
		return
	}
	body, err := httpGet(r, pkgURL, maxUpdateSize, 10*time.Minute)
	if err != nil {
		jsonErr(w, 502, err.Error())
		return
	}
	defer body.Close()
	dir := downloadsDir()
	tmp, err := os.CreateTemp(dir, ".ferrolho-download-*")
	if err != nil {
		jsonErr(w, 500, "não foi possível gravar em "+dir)
		return
	}
	tmpName := tmp.Name()
	h := sha256.New()
	n, cerr := io.Copy(io.MultiWriter(tmp, h), body)
	tmp.Close()
	if cerr != nil || n > maxUpdateSize || n != pkgSize || hex.EncodeToString(h.Sum(nil)) != want {
		os.Remove(tmpName)
		jsonErr(w, 502, "o download não confere com o SHA256SUMS.txt (descartado)")
		return
	}
	final := filepath.Join(dir, strings.TrimSuffix(strings.TrimSuffix(name, ".zip"), ".tar.gz")+"-"+rel.Tag+filepath.Ext(name))
	if strings.HasSuffix(name, ".tar.gz") {
		final = filepath.Join(dir, strings.TrimSuffix(name, ".tar.gz")+"-"+rel.Tag+".tar.gz")
	}
	if err := os.Rename(tmpName, final); err != nil {
		os.Remove(tmpName)
		jsonErr(w, 500, "não foi possível salvar o arquivo")
		return
	}
	_ = os.Chmod(final, 0o644)
	revealInFolder(final)
	writeJSON(w, map[string]any{"path": final, "version": rel.Tag, "sha256": want})
}
