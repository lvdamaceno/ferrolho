package web

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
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
	lanMaxTotal = 30 // palpites somados, de qualquer origem, por código
	// Aparelho sem uso por tanto tempo deixa de valer (precisa parear de novo).
	lanDeviceTTL = 90 * 24 * time.Hour
	// A data de "visto por último" só é regravada depois deste intervalo.
	lanTouchEvery = time.Hour
	// Faltando menos que isto, ligar o modo gera outro certificado (e os celulares precisam confiar de novo).
	lanCertRenewWithin = 30 * 24 * time.Hour
	// O app avisa com esta antecedência.
	lanCertWarnWithin = 60 * 24 * time.Hour
	lanCookie         = "ferrolho_device"
	lanCertDays       = 365
)

type lanCtxKey struct{}

func isLANReq(r *http.Request) bool { return r.Context().Value(lanCtxKey{}) != nil }

type lanDevice struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Hash    string    `json:"hash,omitempty"`
	Created time.Time `json:"created"`
	// LastSeen é o último uso do aparelho (vazio em aparelhos pareados por versões antigas).
	LastSeen time.Time `json:"last_seen,omitempty"`
	// Expired só é preenchido na listagem.
	Expired bool `json:"expired,omitempty"`
}

// lanDevMu serializa toda leitura-alteração-gravação de devices.json (pareamento, revogação e
// "visto por último"), inclusive a de `ferrolho lan revoke` feita neste mesmo processo.
var lanDevMu sync.Mutex

func readLANDevices(dir string) []lanDevice {
	var d []lanDevice
	if b, err := os.ReadFile(filepath.Join(dir, "devices.json")); err == nil {
		_ = json.Unmarshal(b, &d)
	}
	return d
}

// lanDevUpdate lê a lista, aplica fn e grava, tudo sob o mesmo trinco.
func lanDevUpdate(dir string, fn func([]lanDevice) ([]lanDevice, error)) error {
	lanDevMu.Lock()
	defer lanDevMu.Unlock()
	out, err := fn(readLANDevices(dir))
	if err != nil {
		return err
	}
	return saveLANDevices(dir, out)
}

func lanDevExpired(d lanDevice, now time.Time) bool {
	return !d.LastSeen.IsZero() && now.Sub(d.LastSeen) > lanDeviceTTL
}

type lanState struct {
	dir   string
	port  int
	cert  tls.Certificate
	der   []byte
	fp    string
	hosts map[string]bool // host:port aceitos (minúsculas)
	ips   []net.IP

	notAfter time.Time

	mu    sync.Mutex // código de pareamento
	code  string
	exp   time.Time
	tries map[string]int // palpites por endereço de origem
	total int
}

// LANInfo é o que o comando mostra ao ligar o modo.
type LANInfo struct {
	URLs        []string
	Fingerprint string
	CertPath    string
	CertExpires time.Time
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
func loadOrCreateLANCert(dir string, names []string, ips []net.IP, needIPs bool) (tls.Certificate, []byte, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return tls.Certificate{}, nil, err
	}
	certPath, keyPath := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if c, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil {
		if leaf, err := x509.ParseCertificate(c.Certificate[0]); err == nil && time.Until(leaf.NotAfter) > lanCertRenewWithin {
			ok := true
			for _, n := range names {
				if leaf.VerifyHostname(n) != nil {
					ok = false
				}
			}
			// Com aparelhos já pareados, trocar de IP não refaz o certificado: refazer faria cada celular
			// confiar de novo. O endereço pelo nome (.local) segue valendo; só o endereço por IP fica sem cobertura.
			for _, ip := range ips {
				if needIPs && leaf.VerifyHostname(ip.String()) != nil {
					ok = false // sem aparelhos pareados: o certificado cobre o IP atual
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
	// Só a sub-rede (/24) de cada endereço atual deste computador: se a chave vazasse, não serviria para
	// falsificar outros aparelhos da rede (roteador, impressora...) diante do celular.
	seen := map[string]bool{}
	for _, ip := range ips {
		if v4 := ip.To4(); v4 != nil {
			n := &net.IPNet{IP: v4.Mask(net.CIDRMask(24, 32)), Mask: net.CIDRMask(24, 32)}
			if !seen[n.String()] {
				seen[n.String()] = true
				tpl.PermittedIPRanges = append(tpl.PermittedIPRanges, n)
			}
		}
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
	cert, der, err := loadOrCreateLANCert(dir, []string{name}, ips, len(LANDevices(dir)) == 0)
	if err != nil {
		return nil, err
	}
	l := &lanState{dir: dir, port: port, cert: cert, der: der, fp: fingerprint(der), hosts: map[string]bool{}, ips: ips}
	if leaf, err := x509.ParseCertificate(der); err == nil {
		l.notAfter = leaf.NotAfter
	}
	info := &LANInfo{Fingerprint: l.fp, CertPath: filepath.Join(dir, "cert.pem"), CertExpires: l.notAfter}
	l.hosts[fmt.Sprintf("%s:%d", name, port)] = true
	info.URLs = append(info.URLs, fmt.Sprintf("https://%s:%d/lan.html", name, port))
	for _, ip := range ips {
		l.hosts[fmt.Sprintf("%s:%d", ip, port)] = true
		info.URLs = append(info.URLs, fmt.Sprintf("https://%s:%d/lan.html", ip, port))
	}
	s.lan.Store(l)
	return info, nil
}

// NewLANCode cria um código de pareamento (uso único, 2 min, 5 tentativas por origem).
func (s *Server) NewLANCode() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(100000000))
	code := fmt.Sprintf("%08d", n.Int64())
	if l := s.lan.Load(); l != nil {
		l.mu.Lock()
		l.code, l.exp, l.tries, l.total = code, time.Now().Add(lanCodeTTL), map[string]int{}, 0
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
	return s.startLANLocked(parent, l)
}

func (s *Server) startLANLocked(parent context.Context, l *lanState) error {
	if s.lanCancel != nil {
		return nil // já está escutando
	}
	cfg := &tls.Config{Certificates: []tls.Certificate{l.cert}, MinVersion: tls.VersionTLS12}
	var lns []net.Listener
	var lastErr error
	// A porta pode levar um instante para ser liberada quando o servidor anterior acabou de ser fechado
	// (ao religar depois de trocar de rede); tenta de novo por ~2 s antes de desistir.
	for try := 0; try < 10 && len(lns) == 0; try++ {
		if try > 0 {
			time.Sleep(200 * time.Millisecond)
		}
		for _, ip := range l.ips {
			ln, err := net.Listen("tcp", net.JoinHostPort(ip.String(), fmt.Sprint(l.port)))
			if err != nil {
				lastErr = err
				continue
			}
			lns = append(lns, tls.NewListener(ln, cfg))
		}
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
	go s.lanWatch(ctx, parent, l)
	return nil
}

func sameIPs(a, b []net.IP) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[string]bool{}
	for _, ip := range a {
		m[ip.String()] = true
	}
	for _, ip := range b {
		if !m[ip.String()] {
			return false
		}
	}
	return true
}

// lanWatch acompanha a rede: se o computador mudar de Wi-Fi ou o IP mudar, refaz as portas
// (e o certificado, se preciso) para o endereço mostrado na tela continuar valendo.
func (s *Server) lanWatch(ctx, parent context.Context, l *lanState) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if now := privateIPv4s(); len(now) > 0 && !sameIPs(now, l.ips) {
				s.lanRebind(parent)
				return
			}
		}
	}
}

func (s *Server) lanRebind(parent context.Context) {
	s.lanMu.Lock()
	defer s.lanMu.Unlock()
	old := s.lan.Load()
	if old == nil || s.lanCancel == nil {
		return // foi desligado enquanto isso
	}
	s.lanCancel()
	s.lanCancel = nil
	if _, err := s.EnableLAN(old.dir, old.port); err != nil {
		log.Printf("rede local: não consegui religar depois da troca de rede: %v", err)
		s.lan.Store(nil) // não finge estar ligado com as portas fechadas
		return
	}
	if err := s.startLANLocked(parent, s.lan.Load()); err != nil {
		log.Printf("rede local: não consegui reabrir a porta: %v", err)
		s.lan.Store(nil)
	}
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
	CertExpires time.Time   `json:"cert_expires"`
	CertDays    int         `json:"cert_days"`   // dias até vencer (negativo se já venceu)
	CertWarn    bool        `json:"cert_warn"`   // vence em breve: avisar
	DeviceDays  int         `json:"device_days"` // dias sem uso até o aparelho deixar de valer
}

func (s *Server) lanViewNow() lanView {
	l := s.lan.Load()
	if l == nil {
		return lanView{Devices: []lanDevice{}}
	}
	v := lanView{Enabled: true, Port: l.port, Fingerprint: l.fp, Devices: LANDevices(l.dir), DeviceDays: int(lanDeviceTTL / (24 * time.Hour))}
	if !l.notAfter.IsZero() {
		v.CertExpires = l.notAfter
		v.CertDays = int(time.Until(l.notAfter).Hours() / 24)
		if time.Until(l.notAfter) < 0 {
			v.CertDays = -1
		}
		v.CertWarn = time.Until(l.notAfter) < lanCertWarnWithin
	}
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
	if r.Method != "POST" {
		jsonErr(w, 405, "método não permitido")
		return
	}
	if s.needReauth(w) {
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
	if r.Method != "POST" {
		jsonErr(w, 405, "método não permitido")
		return
	}
	if s.needReauth(w) {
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

// devices lê a lista do disco a cada chamada. O arquivo é minúsculo e não há cache: remover um aparelho
// (pelo app ou por `ferrolho lan revoke`, outro processo) vale na hora, sem depender da data de modificação
// do arquivo, que no Windows tem resolução grosseira.
func (l *lanState) devices() []lanDevice { return readLANDevices(l.dir) }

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
	now := time.Now()
	for _, d := range l.devices() {
		if subtle.ConstantTimeCompare([]byte(d.Hash), []byte(h)) != 1 {
			continue
		}
		if lanDevExpired(d, now) {
			return false // sem uso por muito tempo: parear de novo
		}
		if d.LastSeen.IsZero() || now.Sub(d.LastSeen) > lanTouchEvery {
			id := d.ID
			_ = lanDevUpdate(l.dir, func(all []lanDevice) ([]lanDevice, error) {
				for i := range all {
					if all[i].ID == id {
						all[i].LastSeen = now.UTC()
					}
				}
				return all, nil
			})
		}
		return true
	}
	return false
}

// LANDevices lista os aparelhos pareados (sem o token).
func LANDevices(dir string) []lanDevice {
	d := readLANDevices(dir)
	now := time.Now()
	for i := range d {
		d[i].Hash = ""
		d[i].Expired = lanDevExpired(d[i], now)
	}
	return d
}

// LANRevoke remove um aparelho pelo ID; o servidor em execução percebe na próxima requisição.
func LANRevoke(dir, id string) error {
	return lanDevUpdate(dir, func(d []lanDevice) ([]lanDevice, error) {
		if len(d) == 0 {
			return nil, errors.New("nenhum aparelho pareado")
		}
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
			return nil, fmt.Errorf("aparelho %q não encontrado", id)
		}
		return out, nil
	})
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
		// Aparelho já pareado que abre a página de pareamento (QR do endereço, favorito antigo): vai para o app.
		if r.Method == http.MethodGet && p == "/lan.html" {
			http.Redirect(w, r, "/", http.StatusFound)
			return false
		}
		if !remoteAllowed(r) {
			jsonErr(w, http.StatusForbidden, "indisponível pela rede local; use o Ferrolho no computador")
			return false
		}
		return true
	}
	// Aparelho ainda não pareado: só a página de pareamento e o certificado.
	switch {
	case r.Method == http.MethodGet && (p == "/lan.html" || p == "/lan.js" || p == "/lan.css" || p == "/favicon.svg" || p == "/icon.png" ||
		// o iOS busca o ícone e o manifesto sem o cookie de pareamento: são arquivos públicos
		p == "/apple-touch-icon.png" || p == "/icon-512.png" || p == "/icon-maskable.png" || p == "/favicon.ico" || p == "/manifest.webmanifest" ||
		p == "/lan/cert.crt" || p == "/lan/ferrolho.mobileconfig" || p == "/lan/info"),
		r.Method == http.MethodPost && p == "/api/lan/pair":
		return true
	case r.Method == http.MethodGet && p == "/":
		http.Redirect(w, r, "/lan.html", http.StatusFound)
		return false
	}
	jsonErr(w, http.StatusForbidden, "aparelho não pareado")
	return false
}

// lanPageWithIcon devolve a página (index ou pareamento) com o ícone de telefone embutido como data URI.
func lanPageWithIcon(path string) []byte {
	name := "static/index.html"
	if path == "/lan.html" {
		name = "static/lan.html"
	}
	page, err1 := staticFS.ReadFile(name)
	icon, err2 := staticFS.ReadFile("static/phone/apple-touch-icon.png")
	const link = `href="apple-touch-icon.png?v=2"`
	if err1 != nil || err2 != nil || !bytes.Contains(page, []byte(link)) {
		return nil
	}
	return bytes.Replace(page, []byte(link), []byte(`href="data:image/png;base64,`+base64.StdEncoding.EncodeToString(icon)+`"`), 1)
}

// phoneIcons são os ícones que, na rede local, têm a versão com selo de telefone (static/phone/).
var phoneIcons = map[string]bool{"/icon.png": true, "/icon-512.png": true, "/icon-maskable.png": true, "/apple-touch-icon.png": true, "/favicon.svg": true}

// lanProfile é o perfil do iPhone com o certificado: um toque instala (ainda é preciso ligar a
// confiança em Ajustes, regra do iOS). Os UUIDs saem da impressão digital, então são estáveis.
func (s *Server) lanProfile(w http.ResponseWriter, r *http.Request) {
	l := s.lan.Load()
	if !isLANReq(r) || l == nil {
		http.NotFound(w, r)
		return
	}
	sum := sha256.Sum256(l.der)
	uuid := func(off int) string {
		b := sum[off : off+16]
		return strings.ToUpper(fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]))
	}
	w.Header().Set("Content-Type", "application/x-apple-aspen-config")
	w.Header().Set("Content-Disposition", `attachment; filename="ferrolho.mobileconfig"`)
	fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>PayloadContent</key><array><dict>
<key>PayloadCertificateFileName</key><string>ferrolho.cer</string>
<key>PayloadContent</key><data>%s</data>
<key>PayloadDescription</key><string>Certificado do Ferrolho neste computador (rede local)</string>
<key>PayloadDisplayName</key><string>Ferrolho (rede local)</string>
<key>PayloadIdentifier</key><string>app.ferrolho.lan.cert.%s</string>
<key>PayloadType</key><string>com.apple.security.root</string>
<key>PayloadUUID</key><string>%s</string>
<key>PayloadVersion</key><integer>1</integer>
</dict></array>
<key>PayloadDescription</key><string>Permite abrir o Ferrolho deste computador pelo celular, na sua rede.</string>
<key>PayloadDisplayName</key><string>Ferrolho (rede local)</string>
<key>PayloadIdentifier</key><string>app.ferrolho.lan.%s</string>
<key>PayloadRemovalDisallowed</key><false/>
<key>PayloadType</key><string>Configuration</string>
<key>PayloadUUID</key><string>%s</string>
<key>PayloadVersion</key><integer>1</integer>
</dict></plist>
`, base64.StdEncoding.EncodeToString(l.der), uuid(0)[:8], uuid(0), uuid(16)[:8], uuid(16))
}

// lanInfo devolve a impressão digital para a verificação opcional na página do celular.
func (s *Server) lanInfo(w http.ResponseWriter, r *http.Request) {
	l := s.lan.Load()
	if !isLANReq(r) || l == nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, map[string]string{"fingerprint": l.fp})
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
	src, _, _ := net.SplitHostPort(r.RemoteAddr)
	l.mu.Lock()
	valid := l.code != "" && time.Now().Before(l.exp)
	if valid {
		if l.tries == nil {
			l.tries = map[string]int{}
		}
		l.tries[src]++
		l.total++
		if l.total > lanMaxTotal {
			l.code, valid = "", false // palpites demais, somando todas as origens: o código morre
		} else if l.tries[src] > lanMaxTries {
			valid = false // esta origem esgotou as tentativas; as outras (e o dono) ainda podem usar o código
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
	token := randHex(32)
	errTooMany := errors.New("aparelhos demais pareados (máximo 10): remova algum com `ferrolho lan revoke`")
	err := lanDevUpdate(l.dir, func(devs []lanDevice) ([]lanDevice, error) {
		now := time.Now()
		keep := devs[:0]
		for _, d := range devs {
			if !lanDevExpired(d, now) { // aparelhos vencidos por falta de uso liberam a vaga
				keep = append(keep, d)
			}
		}
		if len(keep) >= lanMaxDevs {
			return nil, errTooMany
		}
		return append(keep, lanDevice{ID: randHex(4), Name: name, Hash: sha256hex(token), Created: now.UTC(), LastSeen: now.UTC()}), nil
	})
	if errors.Is(err, errTooMany) {
		jsonErr(w, 400, err.Error())
		return
	}
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	http.SetCookie(w, &http.Cookie{Name: lanCookie, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 365 * 24 * 3600})
	writeJSON(w, map[string]bool{"ok": true})
}
