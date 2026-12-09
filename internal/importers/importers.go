// Package importers reads exports from other password managers (Bitwarden,
// 1Password, Chrome/Edge/Brave, LastPass, KeePass) into a neutral item list.
package importers

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type Field struct {
	Name, Value string
	Secret      bool
}

// Item is one imported entry.
type Item struct {
	Folder   string
	Name     string
	Kind     string // login, note, card, identity
	Value    string // the main secret (password, note text, card number)
	Fields   []Field
	TOTP     string
	Favorite bool
}

// Formats lists what Parse understands ("auto" detects it).
var Formats = []string{"auto", "bitwarden-json", "csv"}

// Parse reads data in the given format ("auto" to detect).
func Parse(format string, data []byte) ([]Item, error) {
	trim := strings.TrimSpace(string(data))
	if trim == "" {
		return nil, errors.New("arquivo vazio")
	}
	switch format {
	case "bitwarden-json":
		return parseBitwardenJSON(data)
	case "csv":
		return parseCSV(data)
	case "", "auto":
		if strings.HasPrefix(trim, "{") {
			return parseBitwardenJSON(data)
		}
		return parseCSV(data)
	}
	return nil, fmt.Errorf("formato desconhecido %q", format)
}

// ---------- Bitwarden JSON ----------

func parseBitwardenJSON(data []byte) ([]Item, error) {
	var in struct {
		Encrypted bool `json:"encrypted"`
		Folders   []struct{ ID, Name string }
		Items     []struct {
			FolderID string `json:"folderId"`
			Type     int    `json:"type"`
			Name     string `json:"name"`
			Notes    string `json:"notes"`
			Favorite bool   `json:"favorite"`
			Login    *struct {
				Username string `json:"username"`
				Password string `json:"password"`
				TOTP     string `json:"totp"`
				URIs     []struct {
					URI string `json:"uri"`
				} `json:"uris"`
			} `json:"login"`
			Card *struct {
				Holder, Brand, Number, ExpMonth, ExpYear, Code string
			} `json:"card"`
			Identity map[string]any `json:"identity"`
			Fields   []struct {
				Name, Value string
				Type        int
			} `json:"fields"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if in.Encrypted {
		return nil, errors.New("esta exportação do Bitwarden está criptografada; exporte novamente como .json sem criptografia")
	}
	folders := map[string]string{}
	for _, f := range in.Folders {
		folders[f.ID] = f.Name
	}
	var out []Item
	for _, it := range in.Items {
		x := Item{Folder: folders[it.FolderID], Name: it.Name, Favorite: it.Favorite}
		add := func(n, v string, secret bool) {
			if strings.TrimSpace(v) != "" {
				x.Fields = append(x.Fields, Field{n, v, secret})
			}
		}
		switch it.Type {
		case 1:
			x.Kind = "login"
			if it.Login != nil {
				x.Value, x.TOTP = it.Login.Password, it.Login.TOTP
				add("usuário", it.Login.Username, false)
				for i, u := range it.Login.URIs {
					n := "URL"
					if i > 0 {
						n = fmt.Sprintf("URL %d", i+1)
					}
					add(n, u.URI, false)
				}
			}
		case 2:
			x.Kind, x.Value = "note", it.Notes
		case 3:
			x.Kind = "card"
			if it.Card != nil {
				x.Value = it.Card.Number
				add("titular", it.Card.Holder, false)
				add("bandeira", it.Card.Brand, false)
				add("validade", strings.Trim(it.Card.ExpMonth+"/"+it.Card.ExpYear, "/"), false)
				add("código (CVV)", it.Card.Code, true)
			}
		case 4:
			x.Kind = "identity"
			for k, v := range it.Identity {
				if s, ok := v.(string); ok {
					add(k, s, false)
				}
			}
		default:
			continue
		}
		for _, f := range it.Fields {
			add(f.Name, f.Value, f.Type == 1)
		}
		if x.Kind != "note" {
			add("Notas", it.Notes, false)
		}
		if x.Name == "" {
			x.Name = "sem nome"
		}
		out = append(out, x)
	}
	return out, nil
}

// ---------- CSV (Bitwarden, 1Password, Chrome, LastPass, KeePass...) ----------

var aliases = map[string][]string{
	"name":   {"name", "title", "nome", "titulo", "título"},
	"url":    {"url", "website", "web site", "login_uri", "site", "login url"},
	"user":   {"username", "login_username", "user", "login name", "login", "usuário", "usuario"},
	"pass":   {"password", "login_password", "senha"},
	"notes":  {"notes", "note", "extra", "comments", "notas", "observações"},
	"totp":   {"totp", "login_totp", "otpauth", "otp", "one-time password"},
	"folder": {"folder", "grouping", "group", "pasta", "grupo", "vault"},
	"fav":    {"fav", "favorite", "favorito"},
	"type":   {"type", "tipo"},
}

func parseCSV(data []byte) ([]Item, error) {
	text := strings.TrimPrefix(string(data), "\xef\xbb\xbf")
	r := csv.NewReader(strings.NewReader(text))
	r.LazyQuotes, r.FieldsPerRecord = true, -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV inválido: %w", err)
	}
	if len(rows) < 2 {
		return nil, errors.New("CSV sem linhas de dados")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		h = strings.ToLower(strings.TrimSpace(h))
		for k, list := range aliases {
			for _, a := range list {
				if h == a {
					if _, taken := col[k]; !taken {
						col[k] = i
					}
				}
			}
		}
	}
	if _, ok := col["pass"]; !ok {
		if _, ok := col["name"]; !ok {
			return nil, errors.New("não reconheci as colunas do CSV (preciso de nome/título e senha)")
		}
	}
	get := func(row []string, k string) string {
		if i, ok := col[k]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	var out []Item
	for _, row := range rows[1:] {
		x := Item{Folder: get(row, "folder"), Name: get(row, "name"), Value: get(row, "pass"), TOTP: get(row, "totp"), Kind: "login"}
		if f := strings.ToLower(get(row, "fav")); f == "1" || f == "true" || f == "yes" || f == "sim" {
			x.Favorite = true
		}
		if x.Name == "" {
			x.Name = get(row, "url")
		}
		if x.Name == "" && x.Value == "" {
			continue
		}
		if x.Name == "" {
			x.Name = "sem nome"
		}
		typ := strings.ToLower(get(row, "type"))
		if (typ == "note" || typ == "secure note" || typ == "securenote" || typ == "nota") && x.Value == "" {
			x.Kind, x.Value = "note", get(row, "notes")
		} else {
			for _, f := range [][2]string{{"usuário", "user"}, {"URL", "url"}, {"Notas", "notes"}} {
				if v := get(row, f[1]); v != "" {
					x.Fields = append(x.Fields, Field{f[0], v, false})
				}
			}
		}
		if strings.HasPrefix(strings.ToLower(x.TOTP), "otpauth://") || x.TOTP != "" {
			// kept as-is; the vault validates it
		}
		out = append(out, x)
	}
	if len(out) == 0 {
		return nil, errors.New("nenhum item encontrado")
	}
	return out, nil
}
