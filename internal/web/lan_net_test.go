package web

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

// freePort devolve uma porta livre no IP dado.
func freePort(t *testing.T, ip net.IP) int {
	t.Helper()
	ln, err := net.Listen("tcp", net.JoinHostPort(ip.String(), "0"))
	if err != nil {
		t.Skipf("não consegui abrir porta em %v: %v", ip, err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func tlsDial(ip net.IP, port int) error {
	d := &tls.Dialer{NetDialer: &net.Dialer{Timeout: time.Second}, Config: &tls.Config{InsecureSkipVerify: true}}
	c, err := d.Dial("tcp", net.JoinHostPort(ip.String(), fmt.Sprint(port)))
	if err == nil {
		c.Close()
	}
	return err
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if ok() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("tempo esgotado: %s", what)
}

// Ligar o modo de rede local abre a porta com TLS nos IPs privados; religar (troca de rede) e desligar também funcionam.
func TestLANRuntime(t *testing.T) {
	ips := privateIPv4s()
	if len(ips) == 0 {
		t.Skip("sem endereço de rede privado nesta máquina")
	}
	port := freePort(t, ips[0])
	s := New(filepath.Join(t.TempDir(), "v.db"), time.Hour)
	s.LANPort = port
	s.rootCtx = context.Background()

	if _, err := s.EnableLAN(t.TempDir(), 0); err == nil {
		t.Error("porta 0 deveria ser recusada")
	}
	if err := s.startLAN(context.Background()); err == nil {
		t.Error("startLAN sem EnableLAN deveria falhar")
	}

	if err := s.LANStart(); err != nil {
		t.Fatal(err)
	}
	defer s.LANStop()
	if err := s.LANStart(); err != nil { // já escutando: não faz nada
		t.Errorf("segunda chamada: %v", err)
	}
	waitFor(t, "porta aberta", func() bool { return tlsDial(ips[0], port) == nil })
	if v := s.lanViewNow(); !v.Enabled || v.Port != port || v.URLIP == "" {
		t.Errorf("status = %+v", v)
	}

	// pela porta da rede local, sem pareamento, o app não responde com dados
	cl := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	resp, err := cl.Get(fmt.Sprintf("https://%s:%d/api/state", ips[0], port))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Errorf("/api/state sem pareamento pela rede local: %d, esperado 403", resp.StatusCode)
	}

	s.lanRebind(context.Background())
	waitFor(t, "porta reaberta", func() bool { return tlsDial(ips[0], port) == nil })

	s.LANStop()
	waitFor(t, "porta fechada", func() bool { return tlsDial(ips[0], port) != nil })
	if s.lanViewNow().Enabled {
		t.Error("deveria estar desligado")
	}
	s.lanRebind(context.Background()) // desligado: não religa por conta própria
	if s.lan.Load() != nil {
		t.Error("lanRebind religou um modo desligado")
	}
}

// A rota do app liga o modo; sem rede ou sem cofre aberto, recusa.
func TestLANEnableAPI(t *testing.T) {
	ips := privateIPv4s()
	if len(ips) == 0 {
		t.Skip("sem endereço de rede privado nesta máquina")
	}
	o := newOpened(t)
	o.s.LANPort = freePort(t, ips[0])
	o.s.Path = filepath.Join(t.TempDir(), "v.db")
	defer o.s.LANStop()
	if rr, _ := o.call("GET", "/api/lan/enable", nil); rr.Code != 405 {
		t.Errorf("GET em enable: %d, esperado 405", rr.Code)
	}
	if rr, _ := o.call("GET", "/api/lan/code", nil); rr.Code != 405 {
		t.Errorf("GET em code: %d, esperado 405", rr.Code)
	}
	if o.s.lan.Load() != nil {
		t.Error("GET não deveria ligar o modo")
	}
	rr, out := o.call("POST", "/api/lan/enable", map[string]any{})
	if rr.Code != 200 || out["enabled"] != true {
		t.Fatalf("ligar: %d %s", rr.Code, rr.Body)
	}
	o.expireReauth()
	if rr, _ := o.call("POST", "/api/lan/enable", map[string]any{}); rr.Code != 403 {
		t.Errorf("ligar sem reconfirmar: %d, esperado 403", rr.Code)
	}
}

func TestSameIPsAndLanWatchStops(t *testing.T) {
	a, b := net.ParseIP("192.168.0.1"), net.ParseIP("10.0.0.2")
	if !sameIPs([]net.IP{a, b}, []net.IP{b, a}) || sameIPs([]net.IP{a}, []net.IP{b}) || sameIPs([]net.IP{a}, []net.IP{a, b}) {
		t.Error("sameIPs errado")
	}
	s := New(filepath.Join(t.TempDir(), "v.db"), time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() { s.lanWatch(ctx, ctx, &lanState{ips: []net.IP{a}}); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("lanWatch não parou com o contexto cancelado")
	}
}

// Listen/Serve: sobe no loopback, responde e termina quando o contexto é cancelado.
func TestListenServe(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "v.db"), time.Hour)
	ln, err := s.Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()
	resp, err := http.Get("http://" + ln.Addr().String() + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode >= 500 {
		t.Errorf("GET /: %d", resp.StatusCode)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Serve devolveu %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Serve não terminou")
	}
}
