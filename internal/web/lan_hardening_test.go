package web

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// lanReqFrom é lanReq com origem (RemoteAddr) e cookies à escolha.
func (ts *testSrv) lanReqFrom(remote, method, path string, body any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	r := httptest.NewRequest(method, path, bytes.NewReader(b))
	r = r.WithContext(context.WithValue(r.Context(), lanCtxKey{}, true))
	r.Host, r.RemoteAddr = lanHost, remote
	r.Header.Set("X-Ferrolho", "1")
	if method == "POST" {
		r.Header.Set("Origin", "https://"+lanHost)
	}
	for _, c := range cookies {
		r.AddCookie(c)
	}
	rr := httptest.NewRecorder()
	ts.h.ServeHTTP(rr, r)
	return rr
}

// openVault abre um cofre de verdade na sessão do servidor e devolve o cookie da sessão.
func openVault(t *testing.T, ts *testSrv, pw string) *http.Cookie {
	t.Helper()
	v, err := vault.CreateWithKeyFile(ts.s.Path, pw, nil, ts.s.KDF)
	if err != nil {
		t.Fatal(err)
	}
	ts.s.mu.Lock()
	ts.s.startSession(httptest.NewRecorder(), v)
	sess := ts.s.session
	ts.s.mu.Unlock()
	return &http.Cookie{Name: "ferrolho_session", Value: sess}
}

func TestLANWrongUnlockDoesNotLockDesktop(t *testing.T) {
	ts, _ := lanSrv(t)
	ck := pairDevice(t, ts)
	openVault(t, ts, "senha-mestra-longa-123")
	if rr := ts.lanReqFrom("192.168.1.50:1", "POST", "/api/unlock", map[string]any{"Password": "errada-errada-errada"}, ck); rr.Code != 401 {
		t.Fatalf("senha errada: %d", rr.Code)
	}
	ts.s.mu.Lock()
	open := ts.s.v != nil
	ts.s.mu.Unlock()
	if !open {
		t.Fatal("uma senha errada digitada no celular não pode travar o cofre aberto no computador")
	}
}

func TestLANReauthRefusesTouchID(t *testing.T) {
	ts, _ := lanSrv(t)
	ck := pairDevice(t, ts)
	sess := openVault(t, ts, "senha-mestra-longa-123")
	rr := ts.lanReqFrom("192.168.1.50:1", "POST", "/api/reauth", map[string]any{"Touchid": true}, ck, sess)
	if rr.Code != 403 || !strings.Contains(rr.Body.String(), "Touch ID") {
		t.Fatalf("Touch ID pelo celular deve ser recusado: %d %s", rr.Code, rr.Body)
	}
}

func TestLANTrashPurgeOnlyOnComputer(t *testing.T) {
	ts, _ := lanSrv(t)
	ck := pairDevice(t, ts)
	sess := openVault(t, ts, "senha-mestra-longa-123")
	for _, a := range []string{"purge", "empty"} {
		if rr := ts.lanReqFrom("192.168.1.50:1", "POST", "/api/trash", map[string]any{"Action": a, "ID": "x"}, ck, sess); rr.Code != 403 {
			t.Fatalf("%s pelo celular: %d", a, rr.Code)
		}
	}
	// restaurar continua permitido (passa do portão; o item não existe, então erro de negócio, não 403)
	if rr := ts.lanReqFrom("192.168.1.50:1", "POST", "/api/trash", map[string]any{"Action": "restore", "ID": "x"}, ck, sess); rr.Code == 403 {
		t.Fatalf("restaurar deve seguir liberado: %d", rr.Code)
	}
	// no computador, esvaziar a lixeira funciona
	rr, _ := ts.do("/api/trash", "http://127.0.0.1:47821", "", sess, map[string]any{"Action": "empty"})
	if rr.Code != 200 {
		t.Fatalf("esvaziar no computador: %d %s", rr.Code, rr.Body)
	}
}

func TestLANPairTriesPerOrigin(t *testing.T) {
	ts, _ := lanSrv(t)
	code := ts.s.NewLANCode()
	for i := 0; i < lanMaxTries+2; i++ { // um intruso queima as tentativas dele
		ts.lanReqFrom("192.168.1.66:9", "POST", "/api/lan/pair", map[string]any{"Code": "11111111"})
	}
	if rr := ts.lanReqFrom("192.168.1.66:9", "POST", "/api/lan/pair", map[string]any{"Code": code}); rr.Code != 403 {
		t.Fatalf("o intruso esgotou as tentativas: %d", rr.Code)
	}
	// mas o dono, de outro endereço, ainda usa o código
	if rr := ts.lanReqFrom("192.168.1.50:9", "POST", "/api/lan/pair", map[string]any{"Code": code, "Name": "iPhone"}); rr.Code != 200 {
		t.Fatalf("o dono não pode ser bloqueado pelo intruso: %d %s", rr.Code, rr.Body)
	}
	// o teto geral mata o código mesmo com muitas origens
	code = ts.s.NewLANCode()
	for i := 0; i < lanMaxTotal; i++ {
		ts.lanReqFrom("10.1.1."+string(rune('0'+i%10))+":1", "POST", "/api/lan/pair", map[string]any{"Code": "22222222"})
	}
	if rr := ts.lanReqFrom("192.168.1.77:9", "POST", "/api/lan/pair", map[string]any{"Code": code}); rr.Code != 403 {
		t.Fatalf("depois do teto geral o código deve morrer: %d", rr.Code)
	}
}

func TestLANDeviceLastSeenAndExpiry(t *testing.T) {
	ts, dir := lanSrv(t)
	ck := pairDevice(t, ts)
	d := LANDevices(dir)
	if len(d) != 1 || d[0].LastSeen.IsZero() || d[0].Expired {
		t.Fatalf("recém pareado: %+v", d)
	}
	// uso depois de um tempo atualiza o "visto por último"
	setSeen := func(when time.Time) {
		t.Helper()
		if err := lanDevUpdate(dir, func(all []lanDevice) ([]lanDevice, error) { all[0].LastSeen = when; return all, nil }); err != nil {
			t.Fatal(err)
		}
	}
	setSeen(time.Now().Add(-5 * 24 * time.Hour))
	if rr := ts.lanReq("GET", "/api/state", lanHost, ck, nil); rr.Code != 200 {
		t.Fatalf("pareado: %d", rr.Code)
	}
	if got := LANDevices(dir)[0].LastSeen; time.Since(got) > time.Minute {
		t.Fatalf("visto por último não foi atualizado: %v", got)
	}
	// sem uso por mais que o prazo: deixa de valer e aparece como expirado
	setSeen(time.Now().Add(-lanDeviceTTL - time.Hour))
	if !LANDevices(dir)[0].Expired {
		t.Fatal("deveria constar como expirado")
	}
	if rr := ts.lanReq("GET", "/api/state", lanHost, ck, nil); rr.Code != 403 {
		t.Fatalf("aparelho expirado deve voltar ao pareamento: %d", rr.Code)
	}
	// aparelho antigo, sem LastSeen, continua valendo e ganha a data no primeiro uso
	setSeen(time.Time{})
	if rr := ts.lanReq("GET", "/api/state", lanHost, ck, nil); rr.Code != 200 {
		t.Fatalf("sem LastSeen deve valer: %d", rr.Code)
	}
	if LANDevices(dir)[0].LastSeen.IsZero() {
		t.Fatal("o primeiro uso deve gravar a data")
	}
}

func TestLANExpiredDevicesFreeSlots(t *testing.T) {
	ts, dir := lanSrv(t)
	old := time.Now().Add(-lanDeviceTTL - time.Hour)
	var devs []lanDevice
	for i := 0; i < lanMaxDevs; i++ {
		devs = append(devs, lanDevice{ID: randHex(4), Name: "velho", Hash: randHex(8), Created: old, LastSeen: old})
	}
	if err := saveLANDevices(dir, devs); err != nil {
		t.Fatal(err)
	}
	pairDevice(t, ts) // com 10 vencidos, ainda cabe um novo
	if got := LANDevices(dir); len(got) != 1 {
		t.Fatalf("os vencidos devem sair: %+v", got)
	}
}

func TestLANDevicesConcurrentUpdates(t *testing.T) {
	dir := t.TempDir()
	if err := saveLANDevices(dir, nil); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = lanDevUpdate(dir, func(d []lanDevice) ([]lanDevice, error) { return append(d, lanDevice{ID: randHex(4)}), nil })
		}()
	}
	wg.Wait()
	if n := len(LANDevices(dir)); n != 8 {
		t.Fatalf("atualizações concorrentes perderam aparelhos: %d de 8", n)
	}
	// revogar sob concorrência com gravações não ressuscita o removido
	id := LANDevices(dir)[0].ID
	if err := LANRevoke(dir, id); err != nil {
		t.Fatal(err)
	}
	for _, x := range LANDevices(dir) {
		if x.ID == id {
			t.Fatal("aparelho revogado voltou")
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "devices.json")); err != nil {
		t.Fatal(err)
	}
}

func TestLANViewCertExpiry(t *testing.T) {
	ts, _ := lanSrv(t)
	l := ts.s.lan.Load()
	l.notAfter = time.Now().Add(200 * 24 * time.Hour)
	if v := ts.s.lanViewNow(); v.CertWarn || v.CertDays < 199 || v.CertDays > 200 {
		t.Fatalf("200 dias: %+v", v)
	}
	l.notAfter = time.Now().Add(20 * 24 * time.Hour)
	if v := ts.s.lanViewNow(); !v.CertWarn || v.CertDays < 19 || v.CertDays > 20 {
		t.Fatalf("20 dias deve avisar: %+v", v)
	}
	l.notAfter = time.Now().Add(-time.Hour)
	if v := ts.s.lanViewNow(); !v.CertWarn || v.CertDays >= 0 {
		t.Fatalf("vencido: %+v", v)
	}
}

func TestLANMaskableIcon(t *testing.T) {
	ts, _ := lanSrv(t)
	// o manifesto declara o ícone maskable e ele abre sem pareamento (o Android busca o manifesto por fora)
	if rr := ts.lanReq("GET", "/manifest.webmanifest", lanHost, nil, nil); rr.Code != 200 || !strings.Contains(rr.Body.String(), `"maskable"`) {
		t.Fatalf("manifesto: %d %s", rr.Code, rr.Body)
	}
	rr := ts.lanReq("GET", "/icon-maskable.png", lanHost, nil, nil)
	if rr.Code != 200 || rr.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("ícone maskable: %d %v", rr.Code, rr.Header())
	}
	// no celular é a versão com selo de telefone, diferente da do computador
	local, _ := staticFS.ReadFile("static/icon-maskable.png")
	if bytes.Equal(rr.Body.Bytes(), local) {
		t.Fatal("na rede local o ícone maskable deve ter o selo de telefone")
	}
}

func TestQuitButtonInUIMode(t *testing.T) {
	o := newOpened(t)
	// sem Quit definido (servidor de teste) não há botão nem rota
	if _, st := o.call("GET", "/api/state", nil); st["quit"] != false {
		t.Fatalf("state sem Quit: %v", st["quit"])
	}
	if rr, _ := o.call("POST", "/api/quit", map[string]any{}); rr.Code != 405 {
		t.Fatalf("quit sem Quit: %d", rr.Code)
	}
	// `ferrolho ui` (AppMode desligado) define Quit: botão e rota passam a existir
	quit := make(chan struct{}, 1)
	o.s.Quit = func() { quit <- struct{}{} }
	if _, st := o.call("GET", "/api/state", nil); st["quit"] != true || st["app"] != false {
		t.Fatalf("state com Quit no modo ui: quit=%v app=%v", st["quit"], st["app"])
	}
	if rr, _ := o.call("POST", "/api/quit", map[string]any{}); rr.Code != 200 {
		t.Fatalf("quit: %d", rr.Code)
	}
	select {
	case <-quit:
	case <-time.After(2 * time.Second):
		t.Fatal("Quit não foi chamado")
	}
}

func TestQuitNotForPhone(t *testing.T) {
	ts, _ := lanSrv(t)
	ts.s.Quit = func() { t.Error("o celular não pode encerrar o servidor") }
	ck := pairDevice(t, ts)
	if rr := ts.lanReqFrom("192.168.1.50:1", "POST", "/api/quit", map[string]any{}, ck); rr.Code != 403 {
		t.Fatalf("quit pelo celular: %d", rr.Code)
	}
	if rr := ts.lanReqFrom("192.168.1.50:1", "GET", "/api/state", nil, ck); strings.Contains(rr.Body.String(), `"quit":true`) {
		t.Fatalf("o celular não deve ver o botão: %s", rr.Body)
	}
}
