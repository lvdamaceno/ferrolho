package vault

import (
	"fmt"
	"testing"
	"time"
)

func TestTOTPRFC6238(t *testing.T) {
	seed := "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ" // "12345678901234567890"
	for _, c := range []struct {
		unix int64
		want string
	}{{59, "287082"}, {1111111109, "081804"}, {1234567890, "005924"}} {
		got, left, err := TOTPCode(seed, time.Unix(c.unix, 0))
		if err != nil || got != c.want || left < 1 || left > 30 {
			t.Errorf("t=%d: %q %d %v (esperado %s)", c.unix, got, left, err, c.want)
		}
	}
	u := "otpauth://totp/x:me?secret=" + seed + "&digits=8&issuer=x"
	if got, _, _ := TOTPCode(u, time.Unix(59, 0)); got != "94287082" {
		t.Errorf("otpauth 8 dígitos: %q", got)
	}
	if _, _, err := TOTPCode("not base32!", time.Now()); err == nil {
		t.Error("seed inválida aceita")
	}
}

func TestTrashRestore(t *testing.T) {
	d := newData()
	_ = d.SetVar("p", "e", "K", "v1")
	_ = d.SetSecret("p", "tok", "s1")
	_ = d.DeleteVar("p", "e", "K")
	_ = d.DeleteSecret("p", "tok")
	if len(d.Trash) != 2 {
		t.Fatalf("lixeira: %d", len(d.Trash))
	}
	_ = d.SetVar("p", "e", "K", "novo") // name clash on restore
	for _, tr := range append([]TrashItem{}, d.Trash...) {
		if err := d.RestoreTrash(tr.ID); err != nil {
			t.Fatal(err)
		}
	}
	if s, _ := d.GetVar("p", "e", "K_RESTAURADO"); s == nil || s.Value != "v1" {
		t.Fatal("var restaurada com sufixo esperada")
	}
	if s, _ := d.GetSecret("p", "tok"); s == nil || s.Value != "s1" {
		t.Fatal("segredo restaurado esperado")
	}
	_ = d.DeleteEnv("p", "")
	if _, err := d.Project("p"); err == nil {
		t.Fatal("projeto deveria ter sumido")
	}
	_ = d.RestoreTrash(d.Trash[len(d.Trash)-1].ID)
	if _, err := d.Project("p"); err != nil {
		t.Fatal("projeto deveria voltar")
	}
	// old trash is purged
	d.Trash = append(d.Trash, TrashItem{ID: "old", Kind: "var", DeletedAt: time.Now().Add(-31 * 24 * time.Hour)})
	d.normalize()
	for _, tr := range d.Trash {
		if tr.ID == "old" {
			t.Fatal("item antigo deveria ser removido")
		}
	}
}

func TestMetaAndHealth(t *testing.T) {
	d := newData()
	_ = d.SetSecret("p", "a", "123456")
	_ = d.SetSecret("p", "b", "Correct-Horse-9!")
	_ = d.SetSecret("p", "c", "Correct-Horse-9!")
	_ = d.SetSecret("p", "ssh", "KEY")
	exp := time.Now().Add(5 * 24 * time.Hour)
	for _, n := range []string{"a", "b", "c"} {
		if err := d.SetMeta("p", "", n, MetaUpdate{Kind: "login", Tags: []string{"Banco", "banco", " web "}, Favorite: true,
			Fields: []Field{{Name: "usuário", Value: "ana"}}}); err != nil {
			t.Fatal(err)
		}
	}
	_ = d.SetMeta("p", "", "ssh", MetaUpdate{Kind: "ssh", RotateDays: 30, ExpiresAt: &exp})
	s, _ := d.GetSecret("p", "a")
	if len(s.Tags) != 2 || s.Tags[0] != "banco" || !s.Favorite {
		t.Fatalf("tags/favorito: %+v", s)
	}
	if err := d.SetMeta("p", "", "a", MetaUpdate{Kind: "xyz"}); err == nil {
		t.Fatal("tipo inválido aceito")
	}
	d.Projects["p"].Secrets["ssh"].UpdatedAt = time.Now().Add(-40 * 24 * time.Hour)
	h := d.Health(time.Now())
	if len(h.Weak) != 1 || h.Weak[0].Name != "a" {
		t.Errorf("fracas: %+v", h.Weak)
	}
	if len(h.Reused) != 1 || len(h.Reused[0]) != 2 {
		t.Errorf("repetidas: %+v", h.Reused)
	}
	if len(h.Old) != 1 || h.Old[0].Name != "ssh" {
		t.Errorf("antigas: %+v", h.Old)
	}
	if len(h.Expiring) != 1 || h.Expiring[0].Name != "ssh" {
		t.Errorf("expirando: %+v", h.Expiring)
	}
	if err := d.AddAttachment("p", "", "a", "nota.txt", []byte("oi")); err != nil {
		t.Fatal(err)
	}
	if err := d.AddAttachment("p", "", "a", "grande.bin", make([]byte, maxAttachSize+1)); err == nil {
		t.Fatal("anexo grande aceito")
	}
	if err := d.RemoveAttachment("p", "", "a", "nota.txt"); err != nil {
		t.Fatal(err)
	}
}

func TestBackupAndImport(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/v.db"
	v, err := Create(path, "correct horse battery staple", fast)
	if err != nil {
		t.Fatal(err)
	}
	_ = v.Update(func(d *Data) error { d.Settings.Backup = BackupSettings{Keep: 2}; return d.SetVar("p", "e", "K", "v") })
	now := time.Now()
	b1, err := v.BackupIfDue(now)
	if err != nil || b1 == "" {
		t.Fatalf("1º backup: %q %v", b1, err)
	}
	if b, _ := v.BackupIfDue(now.Add(time.Hour)); b != "" {
		t.Fatal("não deveria fazer backup antes do intervalo")
	}
	for i := 1; i <= 3; i++ {
		_ = v.Update(func(d *Data) error { return d.SetVar("p", "e", "K", fmt.Sprint("v", i)) })
		if _, err := v.BackupNow(now.Add(time.Duration(i) * time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	list, _ := ListBackups(path)
	if len(list) != 2 {
		t.Fatalf("rotação: %d backups", len(list))
	}
	n, err := VerifyBackup(list[0], "correct horse battery staple", nil)
	if err != nil || n != 1 {
		t.Fatalf("verificação: %d %v", n, err)
	}
	if _, err := VerifyBackup(list[0], "senha errada errada errada", nil); err == nil {
		t.Fatal("senha errada deveria falhar")
	}
	v.Lock()
}
