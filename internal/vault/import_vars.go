package vault

import "fmt"

// Modos para uma variável importada (Render, conectores) que já existe com outro valor.
const (
	VarKeep   = "keep"   // mantém o valor atual (padrão: nunca sobrescreve em silêncio)
	VarUpdate = "update" // troca pelo valor importado; o antigo vai para o histórico
)

// VarImportOptions controla como ImportVar trata uma variável já existente com valor diferente.
type VarImportOptions struct {
	OnConflict string                   // VarKeep (padrão) ou VarUpdate
	Decide     func(VarConflict) string // opcional: decide a cada conflito (vazio usa OnConflict)
}

// VarConflict descreve um conflito sem expor valores.
type VarConflict struct{ Project, Env, Key string }

// Resultado de ImportVar.
const (
	VarNew     = "new"
	VarSame    = "same"
	VarUpdated = "updated"
	VarKept    = "kept"
)

// ImportVar grava uma variável vinda de fora. Se ela já existir com outro valor,
// o resultado depende das opções; sem opções, o valor atual é mantido.
func (d *Data) ImportVar(project, env, key, value string, o VarImportOptions) (string, error) {
	if e, err := d.Env(project, env); err == nil {
		if cur, ok := e.Vars[key]; ok {
			if cur.Value == value {
				return VarSame, nil
			}
			mode := o.OnConflict
			if o.Decide != nil {
				if m := o.Decide(VarConflict{project, env, key}); m != "" {
					mode = m
				}
			}
			switch mode {
			case "", VarKeep:
				return VarKept, nil
			case VarUpdate:
				if err := d.SetVar(project, env, key, value); err != nil {
					return "", err
				}
				return VarUpdated, nil
			default:
				return "", fmt.Errorf("modo inválido %q (use keep ou update)", mode)
			}
		}
	}
	if err := d.SetVar(project, env, key, value); err != nil {
		return "", err
	}
	return VarNew, nil
}
