package vault

import "testing"

func TestHandoverCopy(t *testing.T) {
	dir := t.TempDir()
	const oldPw, newPw = "correct horse battery staple", "another long passphrase here 42"
	v, err := Create(dir+"/empresa.db", oldPw, fast)
	if err != nil {
		t.Fatal(err)
	}
	_ = v.Update(func(d *Data) error {
		if err := d.SetVar("loja", "prod", "DB_URL", "v1"); err != nil {
			return err
		}
		if err := d.SetVar("loja", "prod", "DB_URL", "v2"); err != nil { // creates history
			return err
		}
		d.Settings.ShareKey = []byte("private-receiving-key")
		d.Settings.RenderKeys = []RenderKey{{Label: "w", Key: "rnd_secret"}}
		d.Audit = append(d.Audit, AuditEntry{Action: "x"})
		return nil
	})

	dst := dir + "/entrega.db"
	opt := HandoverOptions{DropHistory: true, DropAudit: true, DropTrash: true, DropConnectors: true}
	if err := v.WriteHandoverCopy(dst, newPw, opt, fast); err != nil {
		t.Fatal(err)
	}
	if err := v.WriteHandoverCopy(dst, newPw, opt, fast); err == nil {
		t.Fatal("não deve sobrescrever um arquivo existente")
	}
	if _, err := Open(dst, oldPw); err == nil {
		t.Fatal("a senha antiga não deve abrir a cópia de entrega")
	}
	c, err := Open(dst, newPw)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Lock()
	_ = c.View(func(d *Data) error {
		s := d.Projects["loja"].Envs["prod"].Vars["DB_URL"]
		if s == nil || s.Value != "v2" {
			t.Fatalf("valor atual deve ir na cópia: %+v", s)
		}
		if len(s.History) != 0 {
			t.Fatal("histórico deveria ter sido removido")
		}
		if d.Settings.ShareKey != nil || len(d.Settings.RenderKeys) != 0 {
			t.Fatal("chave de recebimento e tokens não devem ir na cópia")
		}
		for _, a := range d.Audit {
			if a.Action == "x" {
				t.Fatal("log de auditoria deveria ter sido removido")
			}
		}
		return nil
	})
	// the original is untouched
	_ = v.View(func(d *Data) error {
		if len(d.Projects["loja"].Envs["prod"].Vars["DB_URL"].History) == 0 || d.Settings.ShareKey == nil {
			t.Fatal("o cofre original foi alterado")
		}
		return nil
	})
}

func TestHandoverPartial(t *testing.T) {
	dir := t.TempDir()
	const pw, np = "correct horse battery staple", "another long passphrase here 42"
	v, err := Create(dir+"/a.db", pw, fast)
	if err != nil {
		t.Fatal(err)
	}
	_ = v.Update(func(d *Data) error {
		_ = d.SetSecret("Senhas", "Gmail", "x-Gmail-1!")
		_ = d.SetSecret("Senhas", "Banco", "x-Banco-1!")
		_ = d.SetSecret("Outro", "K", "v")
		d.Projects["Senhas"].Secrets["Gmail"].Category = "E-mail"
		d.Projects["Senhas"].Secrets["Banco"].Category = "Bancos"
		return nil
	})
	if err := v.WriteHandoverCopy(dir+"/p.db", np, HandoverOptions{Category: "E-mail"}, fast); err != nil {
		t.Fatal(err)
	}
	nv, err := Open(dir+"/p.db", np)
	if err != nil {
		t.Fatal(err)
	}
	_ = nv.View(func(d *Data) error {
		if len(d.Projects) != 1 || len(d.Projects["Senhas"].Secrets) != 1 || d.Projects["Senhas"].Secrets["Gmail"] == nil {
			t.Errorf("partial copy leaked: %+v", d.Projects)
		}
		return nil
	})
}
