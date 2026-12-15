package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// Política do front-end: a interface monta o DOM com createElement/textContent. Os únicos pontos que escrevem HTML
// são os abaixo, e cada um só recebe texto nosso (SVG do gerador de QR, que só tem números e caminhos; traduções
// fixas da página do celular). Qualquer ponto novo quebra este teste e precisa ser revisado de propósito.
var htmlSinkAllowed = map[string][]string{
	"app.js": {"QR.svg("},
	"lan.js": {"T[el.dataset.i]"},
}

var htmlSink = regexp.MustCompile(`\.innerHTML\s*[+]?=|\.outerHTML\s*=|insertAdjacentHTML\s*\(|document\.write(ln)?\s*\(|\beval\s*\(|new Function\s*\(|\.srcdoc\s*=|createContextualFragment\s*\(`)

func TestFrontEndHTMLSinksAreAllowlisted(t *testing.T) {
	err := fs.WalkDir(staticFS, "static", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".js") || strings.HasSuffix(path, "brands.js") {
			return err
		}
		b, err := staticFS.ReadFile(path)
		if err != nil {
			return err
		}
		file := path[strings.LastIndex(path, "/")+1:]
		for n, line := range strings.Split(string(b), "\n") {
			code := line
			if i := strings.Index(code, "//"); i >= 0 && !strings.Contains(code[:i], "'") && !strings.Contains(code[:i], `"`) {
				code = code[:i] // comentário de linha inteira ou final
			}
			if !htmlSink.MatchString(code) {
				continue
			}
			ok := false
			for _, allowed := range htmlSinkAllowed[file] {
				if strings.Contains(code, allowed) {
					ok = true
				}
			}
			if !ok {
				t.Errorf("%s:%d escreve HTML fora da lista permitida: %s", path, n+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// O CSP não pode voltar a permitir script ou estilo inline: é a segunda barreira se algum HTML escapar.
func TestCSPForbidsInlineScript(t *testing.T) {
	ts := newTestSrv(t)
	csp := ts.raw("GET", "/", goodHost, nil, nil).Header().Get("Content-Security-Policy")
	if csp == "" {
		t.Fatal("sem Content-Security-Policy")
	}
	for _, bad := range []string{"unsafe-inline", "unsafe-eval", "*"} {
		if strings.Contains(csp, bad) {
			t.Errorf("CSP contém %q: %s", bad, csp)
		}
	}
	for _, want := range []string{"default-src 'none'", "script-src 'self'", "frame-ancestors 'none'", "base-uri 'none'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP sem %q: %s", want, csp)
		}
	}
}
