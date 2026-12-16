package vault

import (
	"errors"
	"testing"

	"github.com/lvdamaceno/ferrolho/internal/share"
)

func sealFor(t *testing.T, addr, name, value string) string {
	t.Helper()
	text, err := share.Seal(addr, share.Payload{Name: name, Value: value, Note: "FICT-nota"})
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func TestReceiveCollisions(t *testing.T) {
	v, err := Create(t.TempDir()+"/v.db", "senha-mestra-de-teste-1", fast)
	if err != nil {
		t.Fatal(err)
	}
	var addr string
	if err := v.Update(func(d *Data) (err error) { addr, err = d.ShareAddress(); return }); err != nil {
		t.Fatal(err)
	}
	const old, novo = "FICT-valor-antigo", "FICT-valor-novo"
	if err := v.Update(func(d *Data) error { return d.SetSecret("proj", "TOKEN", old) }); err != nil {
		t.Fatal(err)
	}
	msg := sealFor(t, addr, "TOKEN", novo)

	// pré-visualizar não grava nada, informa a colisão e nunca devolve o valor
	var pv *ReceivePreview
	if err := v.View(func(d *Data) (err error) { pv, err = d.PreviewSealed(msg, "proj", "", ""); return }); err != nil {
		t.Fatal(err)
	}
	if !pv.Exists || pv.Name != "TOKEN" || pv.Kind != "secret" || pv.ReplaceToken == "" || pv.NewProject || !pv.HasNote {
		t.Fatalf("pré-visualização inesperada: %+v", pv)
	}
	get := func() string {
		var val string
		_ = v.View(func(d *Data) error {
			s, err := d.GetSecret("proj", "TOKEN")
			if err == nil {
				val = s.Value
			}
			return nil
		})
		return val
	}
	if get() != old {
		t.Fatal("a pré-visualização não pode gravar")
	}

	// 1) sem autorização, colisão é erro e o cofre não muda
	err = v.Update(func(d *Data) error { _, _, e := d.ReceiveSealed(msg, "proj", "", "", ReceiveOpts{}); return e })
	if !errors.Is(err, ErrReceiveCollision) || get() != old {
		t.Fatalf("colisão deveria ser recusada sem mudar nada: %v / %q", err, get())
	}
	// 2) mensagem repetida (já recebida com outro nome) também colide
	if err := v.Update(func(d *Data) error { _, _, e := d.ReceiveSealed(msg, "proj", "", "OUTRO", ReceiveOpts{}); return e }); err != nil {
		t.Fatal(err)
	}
	err = v.Update(func(d *Data) error { _, _, e := d.ReceiveSealed(msg, "proj", "", "OUTRO", ReceiveOpts{}); return e })
	if !errors.Is(err, ErrReceiveCollision) {
		t.Fatalf("mensagem repetida deveria colidir: %v", err)
	}
	// 3) alteração concorrente: o item muda depois da pré-visualização; o token antigo é recusado
	if err := v.Update(func(d *Data) error { return d.SetSecret("proj", "TOKEN", "FICT-valor-do-colega") }); err != nil {
		t.Fatal(err)
	}
	err = v.Update(func(d *Data) error {
		_, _, e := d.ReceiveSealed(msg, "proj", "", "", ReceiveOpts{ReplaceAt: pv.ReplaceToken})
		return e
	})
	if !errors.Is(err, ErrReceiveCollision) || get() != "FICT-valor-do-colega" {
		t.Fatalf("token vencido deveria ser recusado sem gravar: %v / %q", err, get())
	}
	// 4) o item é apagado depois da pré-visualização: o token também é recusado (não vira criação silenciosa)
	var pv2 *ReceivePreview
	_ = v.View(func(d *Data) (err error) { pv2, err = d.PreviewSealed(msg, "proj", "", ""); return })
	if err := v.Update(func(d *Data) error { return d.DeleteSecret("proj", "TOKEN") }); err != nil {
		t.Fatal(err)
	}
	err = v.Update(func(d *Data) error {
		_, _, e := d.ReceiveSealed(msg, "proj", "", "", ReceiveOpts{ReplaceAt: pv2.ReplaceToken})
		return e
	})
	if !errors.Is(err, ErrReceiveCollision) {
		t.Fatalf("item apagado com token deveria ser recusado: %v", err)
	}
	// 5) sem colisão, grava; depois, com o token atual, substitui e o valor antigo vai para o histórico
	if err := v.Update(func(d *Data) error { _, _, e := d.ReceiveSealed(msg, "proj", "", "", ReceiveOpts{}); return e }); err != nil || get() != novo {
		t.Fatalf("sem colisão deveria gravar: %v / %q", err, get())
	}
	msg2 := sealFor(t, addr, "TOKEN", "FICT-valor-v3")
	_ = v.View(func(d *Data) (err error) { pv, err = d.PreviewSealed(msg2, "proj", "", ""); return })
	if err := v.Update(func(d *Data) error {
		_, _, e := d.ReceiveSealed(msg2, "proj", "", "", ReceiveOpts{ReplaceAt: pv.ReplaceToken})
		return e
	}); err != nil || get() != "FICT-valor-v3" {
		t.Fatalf("substituição autorizada deveria funcionar: %v / %q", err, get())
	}
	_ = v.View(func(d *Data) error {
		s, _ := d.GetSecret("proj", "TOKEN")
		if len(s.History) == 0 || s.History[len(s.History)-1].Value != novo {
			t.Errorf("o valor substituído deveria ir para o histórico: %+v", s.History)
		}
		return nil
	})
	// 6) Replace explícito (CLI --overwrite) substitui sem token
	msg3 := sealFor(t, addr, "TOKEN", "FICT-valor-v4")
	if err := v.Update(func(d *Data) error {
		_, _, e := d.ReceiveSealed(msg3, "proj", "", "", ReceiveOpts{Replace: true})
		return e
	}); err != nil || get() != "FICT-valor-v4" {
		t.Fatalf("Replace deveria substituir: %v / %q", err, get())
	}
	// 7) variáveis seguem a mesma regra
	msgV := sealFor(t, addr, "api-key", "FICT-var")
	if err := v.Update(func(d *Data) error { _, _, e := d.ReceiveSealed(msgV, "proj", "prod", "", ReceiveOpts{}); return e }); err != nil {
		t.Fatal(err)
	}
	err = v.Update(func(d *Data) error { _, _, e := d.ReceiveSealed(msgV, "proj", "prod", "", ReceiveOpts{}); return e })
	if !errors.Is(err, ErrReceiveCollision) {
		t.Fatalf("variável repetida deveria colidir: %v", err)
	}
}

// Várias gravações simultâneas da mesma mensagem: só uma vence; as outras recebem colisão e nada é perdido.
func TestReceiveConcurrentOnlyOneWins(t *testing.T) {
	v, err := Create(t.TempDir()+"/v.db", "senha-mestra-de-teste-1", fast)
	if err != nil {
		t.Fatal(err)
	}
	var addr string
	_ = v.Update(func(d *Data) (err error) { addr, err = d.ShareAddress(); return })
	msg := sealFor(t, addr, "TOKEN", "FICT-valor")
	const n = 8
	res := make(chan error, n)
	for i := 0; i < n; i++ {
		go func() {
			res <- v.Update(func(d *Data) error { _, _, e := d.ReceiveSealed(msg, "proj", "", "", ReceiveOpts{}); return e })
		}()
	}
	ok := 0
	for i := 0; i < n; i++ {
		switch err := <-res; {
		case err == nil:
			ok++
		case !errors.Is(err, ErrReceiveCollision):
			t.Fatalf("erro inesperado: %v", err)
		}
	}
	if ok != 1 {
		t.Fatalf("exatamente uma gravação deveria vencer, vieram %d", ok)
	}
}
