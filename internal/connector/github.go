package connector

import (
	"context"
	crand "crypto/rand"
	"encoding/base64"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/crypto/nacl/box"
)

type ghActions struct{ a *api }

func NewGitHubActions(base string) Connector {
	return &ghActions{newAPI(base, map[string]string{"Accept": "application/vnd.github+json", "X-GitHub-Api-Version": "2022-11-28"})}
}

func (ghActions) Info() Info {
	return Info{ID: "github", Name: "GitHub Actions", Caps: Caps{false, true},
		Description:   "Secrets dos repositórios (Actions). O GitHub nunca devolve os valores: o Ferrolho só consegue enviar, já criptografados.",
		DescriptionEN: "Repository secrets (Actions). GitHub never returns the values: Ferrolho can only send them, already encrypted.",
		TokenURL:      "https://github.com/settings/personal-access-tokens/new",
		TokenHelp:     "Crie um fine-grained token com permissão Repository → Secrets: Read and write nos repositórios desejados (ou um classic com escopo repo)."}
}

func (g *ghActions) Services(ctx context.Context, tok string) ([]Service, error) {
	var out []Service
	for page := 1; page <= 30; page++ {
		var repos []struct {
			Name     string `json:"name"`
			FullName string `json:"full_name"`
			Owner    struct{ Login string }
		}
		path := fmt.Sprintf("/user/repos?per_page=100&page=%d&affiliation=owner,collaborator,organization_member&sort=full_name", page)
		if err := g.a.do(ctx, tok, "GET", path, nil, &repos); err != nil {
			return nil, err
		}
		for _, r := range repos {
			out = append(out, Service{ID: r.FullName, Name: r.Name, Type: "repo", Workspace: r.Owner.Login, Env: r.Name})
		}
		if len(repos) < 100 {
			break
		}
	}
	return out, nil
}

func (g *ghActions) GetVars(context.Context, string, Service) (map[string]string, error) {
	return nil, ErrWriteOnly
}

var ghName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func (g *ghActions) SetVars(ctx context.Context, tok string, s Service, vars map[string]string) error {
	if len(vars) == 0 {
		return nil
	}
	base := "/repos/" + s.ID + "/actions/secrets"
	var pk struct {
		KeyID string `json:"key_id"`
		Key   string `json:"key"`
	}
	if err := g.a.do(ctx, tok, "GET", base+"/public-key", nil, &pk); err != nil {
		return err
	}
	raw, err := base64.StdEncoding.DecodeString(pk.Key)
	if err != nil || len(raw) != 32 {
		return fmt.Errorf("chave pública inválida recebida do GitHub")
	}
	var pub [32]byte
	copy(pub[:], raw)
	for _, k := range sortedKeys(vars) {
		if !ghName.MatchString(k) || strings.HasPrefix(strings.ToUpper(k), "GITHUB_") {
			return fmt.Errorf("%s: nome inválido para secret do GitHub (use letras, números e _, sem prefixo GITHUB_)", k)
		}
		enc, err := box.SealAnonymous(nil, []byte(vars[k]), &pub, crand.Reader)
		if err != nil {
			return err
		}
		body := map[string]string{"encrypted_value": base64.StdEncoding.EncodeToString(enc), "key_id": pk.KeyID}
		if err := g.a.do(ctx, tok, "PUT", base+"/"+url.PathEscape(k), body, nil); err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
	}
	return nil
}
