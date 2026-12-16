package vault

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
)

// Ensaio de recuperação: abre um backup (ou qualquer arquivo de cofre) só em memória, com as credenciais
// que ele exige, e diz o que há dentro (contagens e nomes que casam com uma busca), sem mostrar nenhum
// valor. Nada é gravado: não há cópia temporária, o backup e o cofre ativo não são tocados, e a chave de
// dados é apagada da memória ao terminar.

// RehearsalCreds são as credenciais do backup. Se RecoveryKey estiver preenchida, ela é usada no lugar
// da senha e do arquivo-chave.
type RehearsalCreds struct {
	Password    string
	KeyFile     []byte
	RecoveryKey string
}

// RehearsalMatch é um item cujo nome casa com a busca (nunca traz o valor).
type RehearsalMatch struct {
	Project string `json:"project"`
	Env     string `json:"env,omitempty"`
	Name    string `json:"name"`
	Kind    string `json:"kind"` // var, secret, login, card...
}

// Rehearsal é o resultado do ensaio.
type Rehearsal struct {
	Projects int              `json:"projects"`
	Envs     int              `json:"envs"`
	Vars     int              `json:"vars"`
	Secrets  int              `json:"secrets"`
	Matches  []RehearsalMatch `json:"matches"`
	MatchesN int              `json:"matches_total"` // total que casou (Matches traz os primeiros)
	Searched bool             `json:"searched"`
}

const maxRehearsalMatches = 50

// BackupFileInfo lê só o cabeçalho (sem abrir nada) para dizer o que o arquivo exige.
func BackupFileInfo(file string) (needsKeyFile, hasRecovery bool, err error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return false, false, err
	}
	if !bytes.Contains(raw[:min(len(raw), 64)], []byte("version")) {
		return false, false, errors.New("não parece um arquivo de cofre do Ferrolho")
	}
	var h fileFormat
	if err := json.Unmarshal(raw, &h); err != nil {
		return false, false, err
	}
	return h.KeyFile, h.Recovery != nil, nil
}

// RehearseBackup abre file com c e procura query (parte do nome, sem diferenciar maiúsculas) em
// projetos, ambientes, variáveis e itens. query vazia só conta.
func RehearseBackup(file string, c RehearsalCreds, query string) (*Rehearsal, error) {
	if _, _, err := BackupFileInfo(file); err != nil {
		return nil, err
	}
	var v *Vault
	var err error
	if strings.TrimSpace(c.RecoveryKey) != "" {
		v, err = OpenWithRecovery(file, strings.TrimSpace(c.RecoveryKey))
	} else {
		v, err = OpenWithKeyFile(file, c.Password, c.KeyFile)
	}
	if err != nil {
		return nil, err
	}
	defer v.Lock() // apaga a chave de dados da memória
	q := strings.ToLower(strings.TrimSpace(query))
	r := &Rehearsal{Matches: []RehearsalMatch{}, Searched: q != ""}
	add := func(m RehearsalMatch) {
		if q == "" {
			return
		}
		if strings.Contains(strings.ToLower(m.Name), q) || strings.Contains(strings.ToLower(m.Project), q) || (m.Env != "" && strings.Contains(strings.ToLower(m.Env), q)) {
			r.MatchesN++
			if len(r.Matches) < maxRehearsalMatches {
				r.Matches = append(r.Matches, m)
			}
		}
	}
	_ = v.View(func(d *Data) error {
		r.Projects = len(d.Projects)
		for _, pn := range SortedKeys(d.Projects) {
			p := d.Projects[pn]
			for _, en := range SortedKeys(p.Envs) {
				r.Envs++
				for _, k := range SortedKeys(p.Envs[en].Vars) {
					r.Vars++
					add(RehearsalMatch{Project: pn, Env: en, Name: k, Kind: "var"})
				}
			}
			for _, k := range SortedKeys(p.Secrets) {
				r.Secrets++
				kind := p.Secrets[k].Kind
				if kind == "" {
					kind = "secret"
				}
				add(RehearsalMatch{Project: pn, Name: k, Kind: kind})
			}
		}
		return nil
	})
	return r, nil
}
