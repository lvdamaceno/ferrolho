package web

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStaleBinaryNotice(t *testing.T) {
	o := newOpened(t)
	if _, st := o.call("GET", "/api/state", nil); st["stale"] != false {
		t.Fatalf("sem troca do arquivo não há aviso: %v", st["stale"])
	}
	exe := filepath.Join(t.TempDir(), "ferrolho")
	if err := os.WriteFile(exe, []byte("v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	o.s.exe = stampExe(exe)
	if o.s.binaryReplaced() {
		t.Fatal("arquivo igual ao da partida")
	}
	// a atualização troca o arquivo: tamanho e data mudam
	if err := os.WriteFile(exe, []byte("versao-nova"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.Chtimes(exe, time.Now().Add(time.Hour), time.Now().Add(time.Hour))
	if _, st := o.call("GET", "/api/state", nil); st["stale"] != true {
		t.Fatalf("arquivo trocado deveria avisar: %v", st["stale"])
	}
	// arquivo removido durante a troca também conta; caminho desconhecido desliga o aviso
	_ = os.Remove(exe)
	if !o.s.binaryReplaced() {
		t.Fatal("arquivo sumido deveria avisar")
	}
	o.s.exe = nil
	if o.s.binaryReplaced() {
		t.Fatal("sem carimbo não avisa")
	}
}
