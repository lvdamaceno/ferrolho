// Package connector defines how Ferrolho talks to hosting platforms (Vercel,
// Netlify, Heroku, ...). Each connector can list services and read/write their
// environment variables with a user-supplied API token. Nothing here runs
// unless the user enabled the connector and stored a token.
package connector

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Service is one deployable thing on a platform whose variables Ferrolho can manage.
type Service struct {
	ID        string `json:"id"` // opaque; connectors may pack extra context into it
	Name      string `json:"name"`
	Type      string `json:"type,omitempty"`
	Workspace string `json:"workspace,omitempty"` // account / team / org
	Project   string `json:"project,omitempty"`   // layout: project folder ("" = none)
	Env       string `json:"env"`                 // layout: environment name inside the project
}

// Caps says what a platform's API allows.
type Caps struct {
	Read  bool `json:"read"`  // variable values can be read back
	Write bool `json:"write"` // variables can be sent
}

// Info describes a connector to the UI/CLI.
type Info struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	DescriptionEN string `json:"description_en"`
	TokenURL      string `json:"token_url"`
	TokenHelp     string `json:"token_help"`
	Caps          Caps   `json:"caps"`
}

// ErrWriteOnly is returned when the platform never reveals values.
var ErrWriteOnly = errors.New("esta plataforma não permite ler valores de volta (só enviar)")

// Connector is implemented once per platform.
type Connector interface {
	Info() Info
	Services(ctx context.Context, token string) ([]Service, error)
	GetVars(ctx context.Context, token string, s Service) (map[string]string, error)
	// SetVars upserts the given variables; it never deletes variables that are absent from vars.
	SetVars(ctx context.Context, token string, s Service, vars map[string]string) error
}

// Registry returns all connectors with their production endpoints, in display order.
func Registry() []Connector {
	return []Connector{
		NewVercel("https://api.vercel.com"),
		NewNetlify("https://api.netlify.com/api/v1"),
		NewHeroku("https://api.heroku.com"),
		NewRailway("https://backboard.railway.com/graphql/v2"),
		NewDigitalOcean("https://api.digitalocean.com/v2"),
		NewCloudflarePages("https://api.cloudflare.com/client/v4"),
		NewFly("https://api.fly.io/graphql"),
		NewGitHubActions("https://api.github.com"),
	}
}

// Get finds a connector by id in the production registry.
func Get(id string) (Connector, bool) {
	for _, c := range Registry() {
		if c.Info().ID == id {
			return c, true
		}
	}
	return nil, false
}

// ---- shared HTTP plumbing ----

// StatusError carries the HTTP status of a failed call (never the token).
type StatusError struct {
	Status int
	Msg    string
}

func (e *StatusError) Error() string { return fmt.Sprintf("HTTP %d: %s", e.Status, e.Msg) }

type api struct {
	base    string
	headers map[string]string
	hc      *http.Client
}

func newAPI(base string, headers map[string]string) *api {
	return &api{base: strings.TrimRight(base, "/"), headers: headers, hc: &http.Client{Timeout: 30 * time.Second}}
}

func (a *api) do(ctx context.Context, token, method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.base+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range a.headers {
		req.Header.Set(k, v)
	}
	resp, err := a.hc.Do(req)
	if err != nil {
		return fmt.Errorf("falha de rede: %w", errors.Unwrap(err))
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if resp.StatusCode >= 400 {
		msg := strings.TrimSpace(string(raw))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		switch resp.StatusCode {
		case 401, 403:
			msg = "token inválido ou sem permissão (" + msg + ")"
		}
		return &StatusError{resp.StatusCode, msg}
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// gql runs a GraphQL operation and returns data into out.
func (a *api) gql(ctx context.Context, token, query string, vars map[string]any, out any) error {
	var resp struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := a.do(ctx, token, "POST", "", map[string]any{"query": query, "variables": vars}, &resp); err != nil {
		return err
	}
	if len(resp.Errors) > 0 {
		return errors.New(resp.Errors[0].Message)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(resp.Data, out)
}

func sortedKeys[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

func splitID(id string, n int) ([]string, error) {
	p := strings.SplitN(id, "|", n)
	if len(p) != n {
		return nil, fmt.Errorf("id de serviço inválido: %q", id)
	}
	return p, nil
}
