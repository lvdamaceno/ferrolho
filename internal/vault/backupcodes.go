package vault

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Códigos de recuperação de 2FA: uma lista de códigos de uso único por item (por exemplo, os 10 códigos
// que um site entrega ao ativar o 2FA). Revelar ou copiar um código NÃO o consome: só a ação explícita
// MarkBackupCodeUsed, depois de o site aceitá-lo. Os valores ficam só dentro do cofre cifrado; a auditoria
// registra quantos e quando, nunca os códigos.

const (
	maxBackupCodes   = 100
	minBackupCodeLen = 3
	maxBackupCodeLen = 64
)

// BackupCode é um código de uso único.
type BackupCode struct {
	ID     string     `json:"id"`
	Code   string     `json:"code"`
	UsedAt *time.Time `json:"used_at,omitempty"`
}

var codeListMarker = regexp.MustCompile(`^\s*(?:\d{1,3}\s*[.)\-:]\s+|[-*•]\s+)`)

// ParseBackupCodes extrai códigos de um texto colado: um por linha (ou separados por vírgula ou ponto e
// vírgula), ignorando numeração de lista, linhas vazias e repetidos.
func ParseBackupCodes(text string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, line := range strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' || r == ',' || r == ';' }) {
		c := strings.TrimSpace(codeListMarker.ReplaceAllString(line, ""))
		if c == "" || seen[c] {
			continue
		}
		if n := len([]rune(c)); n < minBackupCodeLen || n > maxBackupCodeLen {
			return nil, fmt.Errorf("código fora do tamanho aceito (%d a %d caracteres)", minBackupCodeLen, maxBackupCodeLen)
		}
		seen[c] = true
		out = append(out, c)
	}
	if len(out) == 0 {
		return nil, errors.New("nenhum código encontrado no texto")
	}
	if len(out) > maxBackupCodes {
		return nil, fmt.Errorf("códigos demais (máximo %d por item)", maxBackupCodes)
	}
	return out, nil
}

// BackupCodeCounts devolve quantos códigos estão disponíveis e quantos já foram usados.
func BackupCodeCounts(s *Secret) (left, used int) {
	for _, c := range s.BackupCodes {
		if c.UsedAt == nil {
			left++
		} else {
			used++
		}
	}
	return
}

func newCodeID() string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ImportBackupCodes guarda os códigos no item. Com replace, troca toda a lista; sem ele, acrescenta os
// que ainda não existem (ignora repetidos, inclusive os já usados). Devolve quantos entraram.
func (d *Data) ImportBackupCodes(project, name string, codes []string, replace bool) (int, error) {
	s, err := d.GetSecret(project, name)
	if err != nil {
		return 0, err
	}
	have := map[string]bool{}
	if !replace {
		for _, c := range s.BackupCodes {
			have[c.Code] = true
		}
	}
	list := append([]BackupCode(nil), s.BackupCodes...)
	if replace {
		list = nil
	}
	added := 0
	for _, c := range codes {
		if have[c] {
			continue
		}
		have[c] = true
		list = append(list, BackupCode{ID: newCodeID(), Code: c})
		added++
	}
	if len(list) > maxBackupCodes {
		return 0, fmt.Errorf("códigos demais (máximo %d por item)", maxBackupCodes)
	}
	s.BackupCodes = list
	d.addAudit("codes.import", fmt.Sprintf("%s %s (%d códigos)", project, name, added))
	return added, nil
}

// NextBackupCode devolve o próximo código ainda não usado (na ordem em que foram importados) e quantos
// restam, contando este. Não altera a disponibilidade: o código só é consumido por MarkBackupCodeUsed.
func (d *Data) NextBackupCode(project, name string) (id, code string, left int, err error) {
	s, err := d.GetSecret(project, name)
	if err != nil {
		return "", "", 0, err
	}
	left, _ = BackupCodeCounts(s)
	for _, c := range s.BackupCodes {
		if c.UsedAt == nil {
			d.addAudit("codes.reveal", project+" "+name)
			return c.ID, c.Code, left, nil
		}
	}
	return "", "", 0, errors.New("não há códigos disponíveis neste item")
}

func (d *Data) codeByID(project, name, id string) (*Secret, *BackupCode, error) {
	s, err := d.GetSecret(project, name)
	if err != nil {
		return nil, nil, err
	}
	for i := range s.BackupCodes {
		if s.BackupCodes[i].ID == id {
			return s, &s.BackupCodes[i], nil
		}
	}
	return nil, nil, errors.New("código não encontrado")
}

// MarkBackupCodeUsed marca o código como usado (ação explícita, depois de o site aceitá-lo).
func (d *Data) MarkBackupCodeUsed(project, name, id string) error {
	_, c, err := d.codeByID(project, name, id)
	if err != nil {
		return err
	}
	if c.UsedAt == nil {
		now := time.Now().UTC()
		c.UsedAt = &now
		d.addAudit("codes.use", project+" "+name)
	}
	return nil
}

// UndoBackupCodeUsed devolve à lista um código marcado como usado por engano.
func (d *Data) UndoBackupCodeUsed(project, name, id string) error {
	_, c, err := d.codeByID(project, name, id)
	if err != nil {
		return err
	}
	if c.UsedAt != nil {
		c.UsedAt = nil
		d.addAudit("codes.undo", project+" "+name)
	}
	return nil
}

// ClearBackupCodes apaga todos os códigos do item.
func (d *Data) ClearBackupCodes(project, name string) error {
	s, err := d.GetSecret(project, name)
	if err != nil {
		return err
	}
	if len(s.BackupCodes) > 0 {
		s.BackupCodes = nil
		d.addAudit("codes.clear", project+" "+name)
	}
	return nil
}
