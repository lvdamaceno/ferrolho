// Package render is a minimal client for the Render public API (services and env vars).
package render

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const defaultBase = "https://api.render.com/v1"

type Client struct {
	APIKey string
	Base   string // overridable for tests
	HTTP   *http.Client
}

func New(apiKey string) *Client {
	return &Client{APIKey: apiKey, Base: defaultBase, HTTP: &http.Client{Timeout: 30 * time.Second}}
}

type Service struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	OwnerID   string `json:"ownerId"`
	OwnerName string `json:"-"` // workspace name, filled by Services

	EnvironmentID string `json:"environmentId"`
	ProjectName   string `json:"-"` // Render project, filled by Annotate ("" = service has no project)
	EnvName       string `json:"-"` // Render environment (production, staging...), filled by Annotate
}

type Project struct{ ID, Name string }
type Environment struct{ ID, Name, ProjectID string }

// Projects lists Render projects (needs the "Projects and environments: Read" permission).
func (c *Client) Projects(ctx context.Context) ([]Project, error) {
	var all []Project
	cursor := ""
	for page := 0; page < 50; page++ {
		q := url.Values{"limit": {"100"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var items []struct {
			Cursor  string `json:"cursor"`
			Project struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"project"`
		}
		if err := c.do(ctx, "GET", "/projects?"+q.Encode(), nil, &items); err != nil {
			return nil, err
		}
		for _, it := range items {
			all = append(all, Project{it.Project.ID, it.Project.Name})
			cursor = it.Cursor
		}
		if len(items) < 100 {
			break
		}
	}
	return all, nil
}

// Environments lists the environments of the given projects.
func (c *Client) Environments(ctx context.Context, projectIDs []string) ([]Environment, error) {
	var all []Environment
	for start := 0; start < len(projectIDs); start += 20 {
		end := min(start+20, len(projectIDs))
		esc := make([]string, 0, end-start)
		for _, id := range projectIDs[start:end] {
			esc = append(esc, url.QueryEscape(id))
		}
		cursor := ""
		for page := 0; page < 50; page++ {
			path := "/environments?limit=100&projectId=" + strings.Join(esc, ",")
			if cursor != "" {
				path += "&cursor=" + url.QueryEscape(cursor)
			}
			var items []struct {
				Cursor      string `json:"cursor"`
				Environment struct {
					ID        string `json:"id"`
					Name      string `json:"name"`
					ProjectID string `json:"projectId"`
				} `json:"environment"`
			}
			if err := c.do(ctx, "GET", path, nil, &items); err != nil {
				return nil, err
			}
			for _, it := range items {
				all = append(all, Environment{it.Environment.ID, it.Environment.Name, it.Environment.ProjectID})
				cursor = it.Cursor
			}
			if len(items) < 100 {
				break
			}
		}
	}
	return all, nil
}

// Annotate fills ProjectName/EnvName so services can be grouped like in the Render dashboard.
func (c *Client) Annotate(ctx context.Context, svcs []Service) error {
	need := false
	for _, s := range svcs {
		if s.EnvironmentID != "" {
			need = true
			break
		}
	}
	if !need {
		return nil
	}
	projects, err := c.Projects(ctx)
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(projects))
	pname := map[string]string{}
	for _, p := range projects {
		ids = append(ids, p.ID)
		pname[p.ID] = p.Name
	}
	envs, err := c.Environments(ctx, ids)
	if err != nil {
		return err
	}
	byID := map[string]Environment{}
	for _, e := range envs {
		byID[e.ID] = e
	}
	for i := range svcs {
		if e, ok := byID[svcs[i].EnvironmentID]; ok {
			svcs[i].EnvName, svcs[i].ProjectName = e.Name, pname[e.ProjectID]
		}
	}
	return nil
}

// Owners returns workspace id -> name for every workspace the key can see.
func (c *Client) Owners(ctx context.Context) (map[string]string, error) {
	var items []struct {
		Owner struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"owner"`
	}
	if err := c.do(ctx, "GET", "/owners?limit=100", nil, &items); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, it := range items {
		out[it.Owner.ID] = it.Owner.Name
	}
	return out, nil
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("Render recusou a API key (401)")
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("Render respondeu %d: %.200s", resp.StatusCode, string(data))
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// Services lists all services visible to the API key.
func (c *Client) Services(ctx context.Context) ([]Service, error) {
	var all []Service
	cursor := ""
	for page := 0; page < 50; page++ {
		q := url.Values{"limit": {"100"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var items []struct {
			Cursor  string  `json:"cursor"`
			Service Service `json:"service"`
		}
		if err := c.do(ctx, "GET", "/services?"+q.Encode(), nil, &items); err != nil {
			return nil, err
		}
		for _, it := range items {
			all = append(all, it.Service)
			cursor = it.Cursor
		}
		if len(items) < 100 {
			break
		}
	}
	// Scoped keys may not be allowed to list workspaces; names are cosmetic, so ignore failure.
	owners, _ := c.Owners(ctx)
	for i := range all {
		all[i].OwnerName = owners[all[i].OwnerID]
		if all[i].OwnerName == "" {
			all[i].OwnerName = all[i].OwnerID
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].OwnerName != all[j].OwnerName {
			return all[i].OwnerName < all[j].OwnerName
		}
		return all[i].Name < all[j].Name
	})
	return all, nil
}

// EnvVars returns the service's environment variables.
func (c *Client) EnvVars(ctx context.Context, serviceID string) (map[string]string, error) {
	out := map[string]string{}
	cursor := ""
	for page := 0; page < 50; page++ {
		q := url.Values{"limit": {"100"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var items []struct {
			Cursor string `json:"cursor"`
			EnvVar struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"envVar"`
		}
		if err := c.do(ctx, "GET", "/services/"+url.PathEscape(serviceID)+"/env-vars?"+q.Encode(), nil, &items); err != nil {
			return nil, err
		}
		for _, it := range items {
			out[it.EnvVar.Key] = it.EnvVar.Value
			cursor = it.Cursor
		}
		if len(items) < 100 {
			break
		}
	}
	return out, nil
}

// SetEnvVars REPLACES all env vars of the service with vars (Render PUT semantics).
func (c *Client) SetEnvVars(ctx context.Context, serviceID string, vars map[string]string) error {
	type kv struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	body := make([]kv, 0, len(vars))
	for k, v := range vars {
		body = append(body, kv{k, v})
	}
	sort.Slice(body, func(i, j int) bool { return body[i].Key < body[j].Key })
	return c.do(ctx, "PUT", "/services/"+url.PathEscape(serviceID)+"/env-vars", body, nil)
}

// Diff describes the changes needed to turn remote into local.
type Diff struct {
	Added, Changed, Removed []string // keys only: never contains values
}

func (d Diff) Empty() bool { return len(d.Added)+len(d.Changed)+len(d.Removed) == 0 }

// Compare computes what pushing local over remote would do.
func Compare(local, remote map[string]string) Diff {
	var d Diff
	for k, v := range local {
		rv, ok := remote[k]
		switch {
		case !ok:
			d.Added = append(d.Added, k)
		case rv != v:
			d.Changed = append(d.Changed, k)
		}
	}
	for k := range remote {
		if _, ok := local[k]; !ok {
			d.Removed = append(d.Removed, k)
		}
	}
	sort.Strings(d.Added)
	sort.Strings(d.Changed)
	sort.Strings(d.Removed)
	return d
}

// Keyed is a stored API key with its user-chosen label.
type Keyed struct{ Label, Key string }

// KeyedService is a service plus the label of the key that can reach it.
type KeyedService struct {
	Service
	KeyLabel string
}

// AllServices lists services across every key (one key per workspace).
// Keys that fail are reported in errs without hiding the others.
func AllServices(ctx context.Context, keys []Keyed) (out []KeyedService, errs []error) {
	seen := map[string]bool{}
	for _, k := range keys {
		c := New(k.Key)
		svcs, err := c.Services(ctx)
		if err != nil {
			errs = append(errs, fmt.Errorf("key %q: %w", k.Label, err))
			continue
		}
		if err := c.Annotate(ctx, svcs); err != nil {
			errs = append(errs, fmt.Errorf("key %q: não foi possível ler os projetos do Render (%v). Dê a permissão \"Projects and environments → Read\" à key para agrupar como no Render; por enquanto os serviços ficam agrupados por workspace", k.Label, err))
		}
		for _, s := range svcs {
			if seen[s.ID] {
				continue
			}
			seen[s.ID] = true
			if s.OwnerName == s.OwnerID || s.OwnerName == "" {
				s.OwnerName = k.Label // fall back to the label the user gave the key
			}
			out = append(out, KeyedService{Service: s, KeyLabel: k.Label})
		}
	}
	return
}
