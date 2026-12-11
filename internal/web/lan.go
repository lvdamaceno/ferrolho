package web

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// Modo de rede local (opcional, desligado por padrão): o celular abre o Ferrolho pelo
// Wi-Fi de casa, sem nenhum programa de terceiros.
//
//   - Escuta (além de 127.0.0.1) só nos endereços privados deste computador, só com HTTPS.
//   - O certificado é gerado aqui, vale só para os nomes deste computador (restrição de
//     nomes) e é guardado com permissão 0600. O celular o instala e confia uma vez.
//   - Antes de parear, um aparelho só alcança a página de pareamento e o certificado.
//     O pareamento exige um código de uso único mostrado no computador.
//   - Depois de pareado, vale o mesmo perfil restrito do acesso remoto (remote.go), mais
//     a senha mestra, o limite de tentativas, o bloqueio por inatividade e a reautenticação.

const (
	lanCodeTTL  = 2 * time.Minute
	lanMaxTries = 5
	lanMaxDevs  = 10
	lanCookie   = "ferrolho_device"
	lanCertDays = 365
)

type lanCtxKey struct{}

func isLANReq(r *http.Request) bool { return r.Context().Value(lanCtxKey{}) != nil }

type lanDevice struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Hash    string    `json:"hash,omitempty"`
	Created time.Time `json:"created"`
}

type lanState struct {
	dir   string
	port  int
	cert  tls.Certificate
	der   []byte
	fp    string
	hosts map[string]bool // host:port aceitos (minúsculas)
	ips   []net.IP

	mu    sync.Mutex // código de pareamento
	code  string
	exp   time.Time
	tries int

	devMu  sync.Mutex
	devs   []lanDevice
	devMod time.Time
}

// LANInfo é o que o comando mostra ao ligar o modo.
type LANInfo struct {
	URLs        []string
	Fingerprint string
	CertPath    string
}

// LANDir é a pasta do certificado e dos aparelhos pareados, ao lado do cofre.
func LANDir(vaultPath string) string { return filepath.Join(filepath.Dir(vaultPath), "lan") }

func privateIPv4s() []net.IP {
	var out []net.IP
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok {
			if ip := n.IP.To4(); ip != nil && ip.IsPrivate() {
				out = append(out, ip)
			}
		}
	}
	return out
}

func lanHostName() string {
	h, _ := os.Hostname()
	h = strings.ToLower(strings.TrimSuffix(strings.SplitN(h, ".", 2)[0], ".local"))
	if h == "" {
		h = "ferrolho"
	}
	return h + ".local"
}

func fingerprint(der []byte) string {
	sum := sha256.Sum256(der)
	h := strings.ToUpper(hex.EncodeToString(sum[:]))
	parts := make([]string, 0, 32)
	for i := 0; i < len(h); i += 2 {
		parts = append(parts, h[i:i+2])
	}
	return strings.Join(parts, ":")
}

// loadOrCreateLANCert reaproveita o certificado salvo se ainda cobrir os nomes e não estiver
// perto de vencer; senão gera outro (o celular precisará confiar nele de novo).
func loadOrCreateLANCert(dir string, names []string, ips []net.IP) (tls.Certificate, []byte, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return tls.Certificate{}, nil, err
	}
	certPath, keyPath := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if c, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil {
		if leaf, err := x509.ParseCertificate(c.Certificate[0]); err == nil && time.Until(leaf.NotAfter) > 30*24*time.Hour {
			ok := true
			for _, n := range names {
				if leaf.VerifyHostname(n) != nil {
					ok = false
				}
			}
			if ok {
				return c, c.Certificate[0], nil
			}
		}
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	tpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "Ferrolho (rede local)", Organization: []string{"Ferrolho"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(lanCertDays * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true, // o celular só confia em certificados de CA; as restrições abaixo limitam o alcance
		MaxPathLen:            0,
		MaxPathLenZero:        true,
		DNSNames:              names,
		IPAddresses:           ips,
		// Mesmo que a chave vazasse, este certificado só poderia falar por estes nomes.
		PermittedDNSDomainsCritical: true,
		PermittedDNSDomains:         names,
	}
	for _, ip := range ips {
		m := net.CIDRMask(32, 32)
		tpl.PermittedIPRanges = append(tpl.PermittedIPRanges, &net.IPNet{IP: ip, Mask: m})
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	kb, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}), 0o600); err != nil {
		return tls.Certificate{}, nil, err
	}
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		return tls.Certificate{}, nil, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, der, nil
}

// EnableLAN prepara o modo de rede local; a escuta começa em Serve.
func (s *Server) EnableLAN(dir string, port int) (*LANInfo, error) {
	ips := privateIPv4s()
	if len(ips) == 0 {
		return nil, errors.New("nenhum endereço de rede local encontrado (o computador está no Wi-Fi?)")
	}
	if port <= 0 || port > 65535 {
		return nil, errors.New("porta inválida para o modo de rede local")
	}
	name := lanHostName()
	cert, der, err := loadOrCreateLANCert(dir, []string{name}, ips)
	if err != nil {
		return nil, err
	}
	l := &lanState{dir: dir, port: port, cert: cert, der: der, fp: fingerprint(der), hosts: map[string]bool{}, ips: ips}
	info := &LANInfo{Fingerprint: l.fp, CertPath: filepath.Join(dir, "cert.pem")}
	l.hosts[fmt.Sprintf("%s:%d", name, port)] = true
	info.URLs = append(info.URLs, fmt.Sprintf("https://%s:%d/lan.html", name, port))
	for _, ip := range ips {
		l.hosts[fmt.Sprintf("%s:%d", ip, port)] = true
		info.URLs = append(info.URLs, fmt.Sprintf("https://%s:%d/lan.html", ip, port))
	}
	s.lan.Store(l)
	return info, nil
}

// NewLANCode cria um código de pareamento (uso único, 2 min, 5 tentativas).
func (s *Server) NewLANCode() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(100000000))
	code := fmt.Sprintf("%08d", n.Int64())
	if l := s.lan.Load(); l != nil {
		l.mu.Lock()
		l.code, l.exp, l.tries = code, time.Now().Add(lanCodeTTL), 0
		l.mu.Unlock()
	}
	return code
}

// startLAN escuta em cada endereço privado, só com HTTPS, até ctx terminar ou LANStop.
// Falha se nenhuma porta puder ser aberta.
func (s *Server) startLAN(parent context.Context) error {
	l := s.lan.Load()
	if l == nil {
		return errors.New("modo de rede local não preparado")
	}
	s.lanMu.Lock()
	defer s.lanMu.Unlock()
	if s.lanCancel != nil {
		return nil // já está escutando
	}
	cfg := &tls.Config{Certificates: []tls.Certificate{l.cert}, MinVersion: tls.VersionTLS12}
	var lns []net.Listener
	var lastErr error
	for _, ip := range l.ips {
		ln, err := net.Listen("tcp", net.JoinHostPort(ip.String(), fmt.Sprint(l.port)))
		if err != nil {
			lastErr = err
			continue
		}
		lns = append(lns, tls.NewListener(ln, cfg))
	}
	if len(lns) == 0 {
		return fmt.Errorf("não foi possível abrir a porta %d na rede local: %v", l.port, lastErr)
	}
	srv := &http.Server{
		Handler:           s.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ConnContext:       func(c context.Context, _ net.Conn) context.Context { return context.WithValue(c, lanCtxKey{}, true) },
	}
	ctx, cancel := context.WithCancel(parent)
	s.lanCancel = cancel
	for _, ln := range lns {
		go func(ln net.Listener) { _ = srv.Serve(ln) }(ln)
	}
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	return nil
}

// LANStart prepara (se preciso) e liga o modo de rede local em tempo de execução.
func (s *Server) LANStart() error {
	if s.lan.Load() == nil {
		if _, err := s.EnableLAN(LANDir(s.Path), s.LANPort); err != nil {
			return err
		}
	}
	root := s.rootCtx
	if root == nil {
		root = context.Background()
	}
	return s.startLAN(root)
}

// LANStop desliga o modo: fecha as portas e recusa tudo que vier pela rede.
func (s *Server) LANStop() {
	s.lanMu.Lock()
	if s.lanCancel != nil {
		s.lanCancel()
		s.lanCancel = nil
	}
	s.lanMu.Unlock()
	s.lan.Store(nil)
}

// ---------- rotas locais do app (não existem para o celular) ----------

type lanView struct {
	Enabled     bool        `json:"enabled"`
	Port        int         `json:"port"`
	Fingerprint string      `json:"fingerprint"`
	URLName     string      `json:"url_name"` // endereço pelo nome (iPhone e computadores)
	URLIP       string      `json:"url_ip"`   // endereço pelo IP (Android costuma não resolver .local)
	Devices     []lanDevice `json:"devices"`
}

func (s *Server) lanViewNow() lanView {
	l := s.lan.Load()
	if l == nil {
		return lanView{Devices: []lanDevice{}}
	}
	v := lanView{Enabled: true, Port: l.port, Fingerprint: l.fp, Devices: LANDevices(l.dir)}
	if v.Devices == nil {
		v.Devices = []lanDevice{}
	}
	if len(l.ips) > 0 {
		v.URLIP = fmt.Sprintf("https://%s:%d/lan.html", l.ips[0], l.port)
	}
	for h := range l.hosts {
		if strings.Contains(h, ".local:") {
			v.URLName = "https://" + h + "/lan.html"
		}
	}
	return v
}

func (s *Server) lanStatusAPI(w http.ResponseWriter, r *http.Request, _ *vault.Vault) {
	writeJSON(w, s.lanViewNow())
}

func (s *Server) lanEnableAPI(w http.ResponseWriter, r *http.Request, _ *vault.Vault) {
	if r.Method != "POST" || s.needReauth(w) {
		return
	}
	if err := s.LANStart(); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, s.lanViewNow())
}

func (s *Server) lanDisableAPI(w http.ResponseWriter, r *http.Request, _ *vault.Vault) {
	if r.Method != "POST" {
		jsonErr(w, 405, "método não permitido")
		return
	}
	s.LANStop()
	writeJSON(w, s.lanViewNow())
}

func (s *Server) lanCodeAPI(w http.ResponseWriter, r *http.Request, _ *vault.Vault) {
	if r.Method != "POST" || s.needReauth(w) {
		return
	}
	if s.lan.Load() == nil {
		jsonErr(w, 400, "ligue o acesso pelo celular primeiro")
		return
	}
	code := s.NewLANCode()
	v := s.lanViewNow()
	out := map[string]any{"code": code, "expires_in": int(lanCodeTTL.Seconds()), "url_name": "", "url_ip": ""}
	if v.URLName != "" {
		out["url_name"] = v.URLName + "#" + code
	}
	if v.URLIP != "" {
		out["url_ip"] = v.URLIP + "#" + code
	}
	writeJSON(w, out)
}

func (s *Server) lanRevokeAPI(w http.ResponseWriter, r *http.Request, _ *vault.Vault) {
	var in struct{ ID string }
	l := s.lan.Load()
	if r.Method != "POST" || readJSON(r, &in) != nil || l == nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	if err := LANRevoke(l.dir, in.ID); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, s.lanViewNow())
}

// ---------- aparelhos pareados ----------

func (l *lanState) devFile() string { return filepath.Join(l.dir, "devices.json") }

// devices relê o arquivo quando ele muda (assim `ferrolho lan revoke` vale na hora).
func (l *lanState) devices() []lanDevice {
	l.devMu.Lock()
	defer l.devMu.Unlock()
	st, err := os.Stat(l.devFile())
	if err != nil {
		l.devs, l.devMod = nil, time.Time{}
		return nil
	}
	if !st.ModTime().Equal(l.devMod) {
		var d []lanDevice
		if b, err := os.ReadFile(l.devFile()); err == nil {
			_ = json.Unmarshal(b, &d)
		}
		l.devs, l.devMod = d, st.ModTime()
	}
	return append([]lanDevice(nil), l.devs...)
}

func saveLANDevices(dir string, d []lanDevice) error {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "devices.json.tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "devices.json"))
}

func (l *lanState) paired(r *http.Request) bool {
	c, err := r.Cookie(lanCookie)
	if err != nil || c.Value == "" {
		return false
	}
	h := sha256hex(c.Value)
	ok := false
	for _, d := range l.devices() {
		if subtle.ConstantTimeCompare([]byte(d.Hash), []byte(h)) == 1 {
			ok = true
		}
	}
	return ok
}

// LANDevices lista os aparelhos pareados (sem o token).
func LANDevices(dir string) []lanDevice {
	var d []lanDevice
	if b, err := os.ReadFile(filepath.Join(dir, "devices.json")); err == nil {
		_ = json.Unmarshal(b, &d)
	}
	for i := range d {
		d[i].Hash = ""
	}
	return d
}

// LANRevoke remove um aparelho pelo ID; o servidor em execução percebe na próxima requisição.
func LANRevoke(dir, id string) error {
	var d []lanDevice
	b, err := os.ReadFile(filepath.Join(dir, "devices.json"))
	if err != nil {
		return errors.New("nenhum aparelho pareado")
	}
	_ = json.Unmarshal(b, &d)
	out := d[:0]
	found := false
	for _, x := range d {
		if x.ID == id {
			found = true
			continue
		}
		out = append(out, x)
	}
	if !found {
		return fmt.Errorf("aparelho %q não encontrado", id)
	}
	return saveLANDevices(dir, out)
}

// ---------- portão de pareamento ----------

// lanGuard roda para toda requisição que chega pela rede local. Responde e devolve false se recusar.
func (s *Server) lanGuard(w http.ResponseWriter, r *http.Request) bool {
	l := s.lan.Load()
	if l == nil || !l.hosts[strings.ToLower(r.Host)] {
		http.Error(w, "host inválido", http.StatusForbidden)
		return false
	}
	p := r.URL.Path
	if l.paired(r) {
		if !remoteAllowed(r) {
			jsonErr(w, http.StatusForbidden, "indisponível pela rede local; use o Ferrolho no computador")
			return false
		}
		return true
	}
	// Aparelho ainda não pareado: só a página de pareamento e o certificado.
	switch {
	case r.Method == http.MethodGet && (p == "/lan.html" || p == "/lan.js" || p == "/lan/cert.crt"),
		r.Method == http.MethodPost && p == "/api/lan/pair":
		return true
	case r.Method == http.MethodGet && p == "/":
		http.Redirect(w, r, "/lan.html", http.StatusFound)
		return false
	}
	jsonErr(w, http.StatusForbidden, "aparelho não pareado")
	return false
}

func (s *Server) lanCert(w http.ResponseWriter, r *http.Request) {
	l := s.lan.Load()
	if !isLANReq(r) || l == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	w.Header().Set("Content-Disposition", `attachment; filename="ferrolho.crt"`)
	_, _ = w.Write(l.der)
}

func (s *Server) lanPair(w http.ResponseWriter, r *http.Request) {
	l := s.lan.Load()
	if !isLANReq(r) || l == nil || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	var in struct{ Code, Name string }
	if readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	l.mu.Lock()
	valid := l.code != "" && time.Now().Before(l.exp)
	if valid {
		l.tries++
		if l.tries > lanMaxTries {
			l.code, valid = "", false // palpites demais: o código morre
		}
	}
	match := valid && subtle.ConstantTimeCompare([]byte(strings.TrimSpace(in.Code)), []byte(l.code)) == 1
	if match {
		l.code = "" // uso único
	}
	l.mu.Unlock()
	if !match {
		jsonErr(w, http.StatusForbidden, "código inválido ou expirado")
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len([]rune(name)) > 60 {
		name = "Celular"
	}
	devs := l.devices()
	if len(devs) >= lanMaxDevs {
		jsonErr(w, 400, "aparelhos demais pareados (máximo 10): remova algum com `ferrolho lan revoke`")
		return
	}
	token := randHex(32)
	devs = append(devs, lanDevice{ID: randHex(4), Name: name, Hash: sha256hex(token), Created: time.Now().UTC()})
	l.devMu.Lock()
	err := saveLANDevices(l.dir, devs)
	l.devMod = time.Time{} // força reler
	l.devMu.Unlock()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	http.SetCookie(w, &http.Cookie{Name: lanCookie, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 365 * 24 * 3600})
	writeJSON(w, map[string]bool{"ok": true})
}
