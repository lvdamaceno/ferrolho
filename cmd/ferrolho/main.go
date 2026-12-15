// Command ferrolho is a local, encrypted manager for env vars, keys and secrets.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/lvdamaceno/ferrolho/internal/connector"
	"github.com/lvdamaceno/ferrolho/internal/connimport"
	"github.com/lvdamaceno/ferrolho/internal/importers"
	"github.com/lvdamaceno/ferrolho/internal/macapp"
	"github.com/lvdamaceno/ferrolho/internal/render"
	"github.com/lvdamaceno/ferrolho/internal/renderimport"
	"github.com/lvdamaceno/ferrolho/internal/share"
	"github.com/lvdamaceno/ferrolho/internal/touchid"
	"github.com/lvdamaceno/ferrolho/internal/vault"
	"github.com/lvdamaceno/ferrolho/internal/web"
	"github.com/lvdamaceno/ferrolho/internal/wintray"
)

// version is set at build time (-X main.version=vX.Y.Z, see scripts/package.sh and the
// VERSION file); a plain `go build` reports "dev".
var version = "dev"

// With `go install ...@vX.Y.Z` there is no -X flag; the module version recorded by the
// toolchain is used instead, so the CLI reports its real version.
func init() {
	if version != "dev" {
		return
	}
	if bi, ok := debug.ReadBuildInfo(); ok && strings.HasPrefix(bi.Main.Version, "v") && !strings.Contains(bi.Main.Version, "devel") && !strings.Contains(bi.Main.Version, "+dirty") {
		version = bi.Main.Version
	}
}

// defaultApp is set to "1" at build time for the double-click desktop build
// (Windows GUI executable, macOS app): with no arguments it runs `app`.
var defaultApp = ""

const usage = `Ferrolho — cofre local e criptografado para variáveis, chaves e segredos.

Uso: ferrolho [--vault CAMINHO] <comando> [argumentos]

Primeiros passos:
  init                          cria o cofre (pede a senha mestra)
  ui [--port N] [--no-open]     abre a interface no navegador (só localhost)
  app                           modo aplicativo: abre a interface e reaproveita a instância já aberta

Variáveis (ALVO = projeto/ambiente, ex.: meuapp/production):
  set ALVO CHAVE [VALOR]        grava (sem VALOR: pergunta oculto; "-" lê do stdin)
  get ALVO CHAVE                imprime o valor
  ls [ALVO|PROJETO]             lista projetos, ambientes ou chaves (--show mostra valores)
  rm ALVO CHAVE                 remove uma variável
  rmenv ALVO                    remove ambiente (ou projeto inteiro se só PROJETO)
  run ALVO -- comando args      executa o comando com as variáveis no ambiente (nada em disco)
  import ALVO ARQUIVO.env       importa um .env
  export ALVO                   escreve o .env na saída (--json para JSON)

Segredos livres (tokens, chaves, notas — por projeto):
  secret set PROJETO NOME [VALOR]   |   secret get PROJETO NOME
  secret ls PROJETO                 |   secret rm PROJETO NOME

Render:
  render key [ROTULO]           guarda uma API key do Render (uma por workspace; ROTULO ex.: nome do workspace)
  render keys                   lista os rótulos das keys guardadas
  render key-rm ROTULO          remove uma key
  render services               lista seus serviços
  render import-all             importa TODOS os serviços, agrupados como no Render (não altera o Render)
  render link ALVO SERVICO      liga a um serviço: id srv-..., nome ou Workspace/nome
  render diff ALVO              mostra diferenças (só nomes de chaves)
  render pull ALVO              traz as variáveis do Render para o cofre
  render push ALVO [--yes]      SUBSTITUI as variáveis do serviço pelas do cofre

Conectores de hospedagem (Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io, GitHub Actions):
  connector list                lista os conectores e se estão ativos
  connector enable|disable ID   liga/desliga um conector (desligado = nunca conecta)
  connector token ID [ROTULO]   guarda um token (um por conta/time); liga o conector
  connector token-rm ID ROTULO  remove um token
  connector services ID         lista os serviços
  connector import-all ID       importa tudo (conectores que permitem ler)
  connector link ALVO ID SERVICO   liga um ambiente a um serviço (id, nome ou Conta/nome)
  connector diff|pull|push ALVO    compara / traz / envia (push só adiciona e altera, nunca apaga)

Segurança e organização:
  keyfile new ARQ | enable ARQ | disable   arquivo-chave: segundo fator além da senha (use --keyfile ARQ nos comandos)
  recovery create | remove | split N K   chave de recuperação (impressa) e partilha entre N pessoas (K bastam)
  recover | recovery-combine   recupera o acesso com a chave (ou com K partes) e define nova senha
  trash list | restore ID | purge ID | empty   lixeira (itens apagados ficam 30 dias)
  health                        auditor: senhas fracas, repetidas, antigas e prestes a vencer
  import-from [--format auto|bitwarden-json|csv] ARQ [--project NOME] [--on-duplicate keep|skip|update] [--dry-run]   importa de Bitwarden/1Password/Chrome/LastPass/KeePass
  totp PROJETO NOME             mostra o código de 2 etapas do item

Enviar/receber segredos com segurança (criptografado de ponta a ponta):
  share address                 mostra o SEU endereço de recebimento (pode mandar por WhatsApp)
  send --to ENDERECO [--name NOME] [--note TXT] [--out ARQ]   cria um arquivo criptografado só o dono do endereço abre (não precisa de cofre)
  receive ARQUIVO PROJETO [--env AMBIENTE] [--name NOME]      abre o arquivo e guarda no cofre

Outros:
  gen [TAMANHO] [--no-symbols]  gera senha forte
  touchid on|off|status         destravar com Touch ID (macOS; guarda a senha no Keychain)
  passwd                        troca a senha mestra
  backup ARQUIVO | now | list | verify ARQUIVO   cópia do cofre (já criptografada); backups automáticos ficam em ~/.ferrolho/backups
  audit                         histórico de ações (sem valores)
  version

Cofre padrão: ~/.ferrolho/vault.db (ou $FERROLHO_VAULT). Senha: pedida no terminal.`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func defaultPath() string {
	if p := os.Getenv("FERROLHO_VAULT"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ferrolho", "vault.db")
}

// keyFilePath is the optional key file (--keyfile or $FERROLHO_KEYFILE).
var keyFilePath = os.Getenv("FERROLHO_KEYFILE")

func readKeyFile() ([]byte, error) {
	if keyFilePath == "" {
		return nil, nil
	}
	b, err := os.ReadFile(keyFilePath)
	if err != nil {
		return nil, fmt.Errorf("arquivo-chave: %w", err)
	}
	return b, nil
}

func run(args []string) error {
	path := defaultPath()
	for len(args) >= 2 && (args[0] == "--vault" || args[0] == "--keyfile") {
		if args[0] == "--vault" {
			path = args[1]
		} else {
			keyFilePath = args[1]
		}
		args = args[2:]
	}
	if len(args) == 0 && defaultApp == "1" {
		args = []string{"app"}
	}
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Println(usage)
		return nil
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "version":
		fmt.Println("ferrolho", version)
		return nil
	case "init":
		return cmdInit(path)
	case "ui":
		return cmdUI(path, rest)
	case "app":
		return cmdApp(path)
	case "gen":
		return cmdGen(rest)
	case "touchid":
		return cmdTouchID(path, rest)
	case "send":
		return cmdSend(rest)
	case "recover":
		return cmdRecover(path)
	case "recovery-combine":
		return cmdRecoveryCombine(rest)
	case "lan":
		return cmdLAN(path, rest)
	case "keyfile":
		if len(rest) == 2 && rest[0] == "new" {
			return cmdKeyFileNew(rest[1])
		}
	}

	v, err := unlock(path)
	if err != nil {
		return err
	}
	defer v.Lock()
	switch cmd {
	case "set":
		return cmdSet(v, rest)
	case "get":
		return cmdGet(v, rest)
	case "ls":
		return cmdLs(v, rest)
	case "rm":
		return cmdRm(v, rest)
	case "rmenv":
		return cmdRmEnv(v, rest)
	case "run":
		return cmdRun(v, rest)
	case "import":
		return cmdImport(v, rest)
	case "export":
		return cmdExport(v, rest)
	case "secret":
		return cmdSecret(v, rest)
	case "render":
		return cmdRender(v, rest)
	case "connector":
		return cmdConnector(v, rest)
	case "keyfile":
		return cmdKeyFile(v, rest)
	case "recovery":
		return cmdRecovery(v, rest)
	case "trash":
		return cmdTrash(v, rest)
	case "health":
		return cmdHealth(v)
	case "import-from":
		return cmdImportFrom(v, rest)
	case "totp":
		return cmdTOTP(v, rest)
	case "share":
		return cmdShare(v, rest)
	case "receive":
		return cmdReceive(v, rest)
	case "passwd":
		return cmdPasswd(v)
	case "backup":
		return cmdBackup(v, rest)
	case "audit":
		return v.View(func(d *vault.Data) error {
			for _, a := range d.Audit {
				fmt.Printf("%s  %-16s %s\n", a.At.Local().Format("2006-01-02 15:04:05"), a.Action, a.Detail)
			}
			return nil
		})
	}
	return fmt.Errorf("comando desconhecido %q (veja: ferrolho help)", cmd)
}

// ---------- helpers ----------

func readPassword(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	return string(b), err
}

var stdinReader = bufio.NewReader(os.Stdin)

// readSecret lê um segredo sem eco quando stdin é um terminal; com stdin
// redirecionado (pipe), lê uma linha. O valor nunca aparece nos argumentos.
func readSecret(prompt string) (string, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		return readPassword(prompt)
	}
	fmt.Fprint(os.Stderr, prompt)
	line, err := stdinReader.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func unlock(path string) (*vault.Vault, error) {
	if !vault.Exists(path) {
		return nil, fmt.Errorf("cofre não encontrado em %s — rode: ferrolho init", path)
	}
	kf, err := readKeyFile()
	if err != nil {
		return nil, err
	}
	if need, _ := vault.NeedsKeyFile(path); need && kf == nil {
		return nil, errors.New("este cofre exige um arquivo-chave: use --keyfile CAMINHO (ou $FERROLHO_KEYFILE)")
	}
	if touchid.Enabled(path) {
		if pw, err := touchid.Get(path); err == nil {
			if v, err := vault.OpenWithKeyFile(path, pw, kf); err == nil {
				return v, nil
			} else if errors.Is(err, vault.ErrWrongPassword) {
				fmt.Fprintln(os.Stderr, "A senha guardada no Keychain não vale mais. Rode: ferrolho touchid on")
			} else {
				return nil, err
			}
		} else {
			fmt.Fprintln(os.Stderr, "Touch ID não concluído (", err, ") — use a senha mestra.")
		}
	}
	pw, err := readPassword("Senha mestra: ")
	if err != nil {
		return nil, errors.New("não foi possível ler a senha (rode em um terminal interativo)")
	}
	return vault.OpenWithKeyFile(path, pw, kf)
}

func cmdTouchID(path string, args []string) error {
	if !touchid.Supported() {
		return touchid.ErrUnsupported
	}
	sub := "status"
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "status":
		if touchid.Enabled(path) {
			fmt.Println("Touch ID: ATIVADO")
		} else {
			fmt.Println("Touch ID: desativado (ative com: ferrolho touchid on)")
		}
	case "on":
		if !vault.Exists(path) {
			return errors.New("crie o cofre primeiro: ferrolho init")
		}
		fmt.Fprintln(os.Stderr, "A senha mestra ficará guardada no Keychain deste Mac e só será liberada após Touch ID (ou a senha de login do Mac).\n"+
			"Isso é mais prático, porém menos seguro que digitar a senha: quem usar seu Mac desbloqueado com sua digital/senha terá acesso ao cofre.\n"+
			"A senha mestra continua protegendo o arquivo do cofre se ele vazar.")
		pw, err := readPassword("Senha mestra: ")
		if err != nil {
			return err
		}
		kf, err := readKeyFile()
		if err != nil {
			return err
		}
		v, err := vault.OpenWithKeyFile(path, pw, kf) // validates the password before storing it
		if err != nil {
			return err
		}
		v.Lock()
		if err := touchid.Enable(path, pw); err != nil {
			return err
		}
		fmt.Println("Touch ID ativado.")
	case "off":
		touchid.Disable(path)
		fmt.Println("Touch ID desativado; a senha foi apagada do Keychain.")
	default:
		return errors.New("uso: ferrolho touchid on|off|status")
	}
	return nil
}

func target(s string) (project, env string) {
	project, env, _ = strings.Cut(s, "/")
	return
}

func needEnv(s string) (string, string, error) {
	p, e := target(s)
	if p == "" {
		return "", "", errors.New("informe PROJETO/AMBIENTE")
	}
	if e == "" {
		e = "default"
	}
	return p, e, nil
}

// valueArg returns args[0] if present, "-" reads stdin, otherwise prompts hidden.
func valueArg(args []string, prompt string) (string, error) {
	if len(args) > 0 {
		if args[0] == "-" {
			b, err := io.ReadAll(os.Stdin)
			return strings.TrimRight(string(b), "\r\n"), err
		}
		return strings.Join(args, " "), nil
	}
	return readPassword(prompt)
}

func writeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// ---------- commands ----------

func cmdInit(path string) error {
	if vault.Exists(path) {
		return vault.ErrExists
	}
	fmt.Fprintln(os.Stderr, "Crie a senha mestra. Ela NÃO pode ser recuperada se for esquecida. Use uma frase longa.")
	pw, err := readPassword("Nova senha mestra: ")
	if err != nil {
		return err
	}
	pw2, err := readPassword("Repita a senha: ")
	if err != nil {
		return err
	}
	if pw != pw2 {
		return errors.New("as senhas não conferem")
	}
	kf, err := readKeyFile()
	if err != nil {
		return err
	}
	v, err := vault.CreateWithKeyFile(path, pw, kf, vault.DefaultKDF)
	if err != nil {
		return err
	}
	v.Lock()
	fmt.Println("Cofre criado em", path)
	return nil
}

func printLANHelp(i *web.LANInfo, code string) {
	fmt.Println()
	fmt.Println("MODO REDE LOCAL ATIVO. No celular (mesmo Wi-Fi), abra um destes endereços:")
	for _, u := range i.URLs {
		fmt.Println("  ", u)
	}
	fmt.Println("Impressão digital do certificado (SHA-256), confira no celular ao instalá-lo:")
	fmt.Println("  ", i.Fingerprint)
	fmt.Println("Certificado:", i.CertPath)
	fmt.Printf("Código de pareamento (vale 2 min, 5 tentativas, uso único): %s\n", code)
	fmt.Println("Pressione Enter para gerar outro código. Aparelhos pareados: ferrolho lan devices | ferrolho lan revoke ID")
	fmt.Println()
}

func cmdLAN(path string, args []string) error {
	dir := web.LANDir(path)
	if len(args) == 0 {
		return errors.New("uso: ferrolho lan devices | ferrolho lan revoke ID   (para ligar o modo: ferrolho ui --lan)")
	}
	switch args[0] {
	case "devices":
		d := web.LANDevices(dir)
		if len(d) == 0 {
			fmt.Println("Nenhum aparelho pareado.")
		}
		for _, x := range d {
			fmt.Printf("%s  %-30s pareado em %s\n", x.ID, x.Name, x.Created.Local().Format("2006-01-02 15:04"))
		}
		return nil
	case "revoke":
		if len(args) != 2 {
			return errors.New("uso: ferrolho lan revoke ID")
		}
		if err := web.LANRevoke(dir, args[1]); err != nil {
			return err
		}
		fmt.Println("Aparelho removido; ele não passa mais da tela de pareamento.")
		return nil
	}
	return errors.New("uso: ferrolho lan devices | ferrolho lan revoke ID")
}

// applyRemote liga o acesso remoto opcional (Tailscale). Desligado se host estiver vazio.
func applyRemote(s *web.Server, host, login string) error {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return nil
	}
	if !web.ValidRemoteHost(host) {
		return fmt.Errorf("--remote-host deve ser um nome do Tailscale (xxx.ts.net), recebi %q", host)
	}
	s.RemoteHost, s.RemoteLogin = host, strings.TrimSpace(login)
	fmt.Fprintf(os.Stderr, "Acesso remoto ATIVO para %s (perfil restrito; sem exportar, backup, extensão, biometria e configurações de segurança).\n", host)
	if s.RemoteLogin == "" {
		fmt.Fprintln(os.Stderr, "dica: use --remote-login SUA-CONTA para aceitar só a sua conta do Tailscale.")
	}
	return nil
}

func cmdUI(path string, args []string) error {
	fs := flag.NewFlagSet("ui", flag.ExitOnError)
	port := fs.Int("port", 0, "porta (0 = aleatória)")
	noOpen := fs.Bool("no-open", false, "não abrir o navegador")
	static := fs.String("static-dir", "", "(desenvolvimento) servir a interface desta pasta; basta atualizar a página")
	idle := fs.Duration("idle", 10*time.Minute, "travar após inatividade")
	reauth := fs.Duration("reauth", 5*time.Minute, "pedir a senha de novo para ver valores após este tempo (0 desativa)")
	remoteHost := fs.String("remote-host", os.Getenv("FERROLHO_REMOTE_HOST"), "(opcional) nome xxx.ts.net do Tailscale para acesso pelo celular, com perfil restrito; veja `tailscale serve`")
	remoteLogin := fs.String("remote-login", os.Getenv("FERROLHO_REMOTE_LOGIN"), "(opcional) exige que o acesso remoto venha desta conta do Tailscale")
	lan := fs.Bool("lan", false, "(opcional) libera o celular na mesma rede Wi-Fi, com HTTPS, pareamento e perfil restrito")
	lanPort := fs.Int("lan-port", 47822, "porta do modo de rede local")
	_ = fs.Parse(args)
	s := web.New(path, *idle)
	s.Version = version
	if err := applyRemote(s, *remoteHost, *remoteLogin); err != nil {
		return err
	}
	var lanInfo *web.LANInfo
	s.LANPort = *lanPort // vale também para o acesso ligado depois, pela tela do app
	if *lan {
		var err error
		if lanInfo, err = s.EnableLAN(web.LANDir(path), *lanPort); err != nil {
			return err
		}
	}
	s.StaticDir = *static
	s.Reauth = *reauth
	ln, err := s.Listen(*port)
	if err != nil {
		return err
	}
	url := "http://" + ln.Addr().String()
	if lanInfo == nil {
		fmt.Println("Ferrolho rodando em", url, "(somente nesta máquina). Ctrl+C para encerrar.")
	} else {
		fmt.Println("Ferrolho rodando em", url, "e na rede local (perfil restrito, só aparelhos pareados). Ctrl+C para encerrar.")
		printLANHelp(lanInfo, s.NewLANCode())
		if term.IsTerminal(int(os.Stdin.Fd())) {
			go func() {
				for {
					if _, err := stdinReader.ReadString('\n'); err != nil {
						return
					}
					fmt.Fprintf(os.Stderr, "Novo código de pareamento: %s (vale 2 min)\n", s.NewLANCode())
				}
			}()
		}
	}
	if !*noOpen {
		openBrowser(url)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return s.Serve(ctx, ln)
}

// cmdApp runs Ferrolho as a desktop app: one instance on a fixed local port,
// opens the browser (or just focuses the running instance), no terminal needed.
func cmdApp(path string) error {
	port := 47821
	if p, err := strconv.Atoi(os.Getenv("FERROLHO_APP_PORT")); err == nil && p > 0 { // test hook
		port = p
	}
	url := fmt.Sprintf("http://127.0.0.1:%d", port)
	if ver, ok := runningVersion(url); ok {
		if ver == version {
			openBrowser(url)
			return nil
		}
		// An instance of another version is still running (e.g. right after an
		// update, which also stops macOS from replacing the .app): ask it to quit
		// and take over, instead of opening the old version.
		if !replaceRunning(url) {
			openBrowser(url)
			return nil
		}
	}
	s := web.New(path, 10*time.Minute)
	s.Version = version
	if err := applyRemote(s, os.Getenv("FERROLHO_REMOTE_HOST"), os.Getenv("FERROLHO_REMOTE_LOGIN")); err != nil {
		return err
	}
	s.AppMode = true
	ln, err := s.Listen(port)
	if err != nil {
		if ln, err = s.Listen(0); err != nil {
			return err
		}
	}
	url = "http://" + ln.Addr().String()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	s.Quit = stop
	openBrowser(url)
	if macapp.Available() {
		// macOS: run a real application loop on the main thread so that clicking
		// the app again (Finder/Dock) reopens the interface instead of failing.
		s.Quit = func() { stop(); macapp.Quit() }
		go func() { _ = s.Serve(ctx, ln); macapp.Quit() }()
		macapp.Run(func() { openBrowser(url) })
		return nil
	}
	if wintray.Available() {
		// Windows: the app has no window, so show an icon in the notification
		// area with "Open" and "Quit".
		s.Quit = func() { stop(); wintray.Quit() }
		go func() { _ = s.Serve(ctx, ln); wintray.Quit() }()
		wintray.Run(func() { openBrowser(url) }, stop)
		return nil
	}
	return s.Serve(ctx, ln)
}

// runningVersion reports whether a Ferrolho server already answers at url and
// which version it is ("" for versions that do not report one).
func runningVersion(url string) (string, bool) {
	req, err := http.NewRequest("GET", url+"/api/state", nil)
	if err != nil {
		return "", false
	}
	req.Header.Set("X-Ferrolho", "1")
	resp, err := (&http.Client{Timeout: 1500 * time.Millisecond}).Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	var st map[string]any
	if json.NewDecoder(resp.Body).Decode(&st) != nil || st["vault"] == nil {
		return "", false
	}
	v, _ := st["version"].(string)
	return v, true
}

// replaceRunning asks the running instance to quit and waits for its port to
// be freed. It reports whether the old instance is gone.
func replaceRunning(url string) bool {
	req, err := http.NewRequest("POST", url+"/api/quit", strings.NewReader("{}"))
	if err != nil {
		return false
	}
	req.Header.Set("X-Ferrolho", "1")
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	for i := 0; i < 30; i++ {
		time.Sleep(100 * time.Millisecond)
		if _, ok := runningVersion(url); !ok {
			return true
		}
	}
	return false
}

func openBrowser(url string) {
	if os.Getenv("FERROLHO_NO_BROWSER") != "" { // test hook
		return
	}
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	_ = c.Start()
}

func cmdGen(args []string) error {
	fs := flag.NewFlagSet("gen", flag.ExitOnError)
	noSym := fs.Bool("no-symbols", false, "só letras e números")
	// allow the length before flags
	n := 24
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		fmt.Sscanf(args[0], "%d", &n)
		args = args[1:]
	}
	_ = fs.Parse(args)
	p, err := vault.GeneratePassword(n, !*noSym)
	if err != nil {
		return err
	}
	fmt.Println(p)
	return nil
}

func cmdSet(v *vault.Vault, args []string) error {
	if len(args) < 2 {
		return errors.New("uso: ferrolho set PROJETO/AMBIENTE CHAVE [VALOR]")
	}
	p, e, err := needEnv(args[0])
	if err != nil {
		return err
	}
	val, err := valueArg(args[2:], "Valor: ")
	if err != nil {
		return err
	}
	return v.Update(func(d *vault.Data) error { return d.SetVar(p, e, args[1], val) })
}

func cmdGet(v *vault.Vault, args []string) error {
	if len(args) != 2 {
		return errors.New("uso: ferrolho get PROJETO/AMBIENTE CHAVE")
	}
	p, e, err := needEnv(args[0])
	if err != nil {
		return err
	}
	return v.Update(func(d *vault.Data) error {
		s, err := d.GetVar(p, e, args[1])
		if err != nil {
			return err
		}
		d.Log("var.read", p+"/"+e+" "+args[1])
		fmt.Println(s.Value)
		return nil
	})
}

func cmdLs(v *vault.Vault, args []string) error {
	fs := flag.NewFlagSet("ls", flag.ExitOnError)
	show := fs.Bool("show", false, "mostrar valores")
	asJSON := fs.Bool("json", false, "saída JSON")
	var tgt string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		tgt, args = args[0], args[1:]
	}
	_ = fs.Parse(args)
	return v.View(func(d *vault.Data) error {
		p, e := target(tgt)
		switch {
		case p == "":
			names := vault.SortedKeys(d.Projects)
			if *asJSON {
				return writeJSON(names)
			}
			for _, n := range names {
				pr := d.Projects[n]
				fmt.Printf("%s  (ambientes: %s; segredos: %d)\n", n, strings.Join(vault.SortedKeys(pr.Envs), ", "), len(pr.Secrets))
			}
		case e == "":
			pr, err := d.Project(p)
			if err != nil {
				return err
			}
			if *asJSON {
				return writeJSON(map[string]any{"envs": vault.SortedKeys(pr.Envs), "secrets": vault.SortedKeys(pr.Secrets)})
			}
			for _, n := range vault.SortedKeys(pr.Envs) {
				fmt.Printf("%s/%s  (%d variáveis)\n", p, n, len(pr.Envs[n].Vars))
			}
		default:
			env, err := d.Env(p, e)
			if err != nil {
				return err
			}
			out := map[string]string{}
			for k, s := range env.Vars {
				if *show {
					out[k] = s.Value
				} else {
					out[k] = "••••"
				}
			}
			if *asJSON {
				return writeJSON(out)
			}
			for _, k := range vault.SortedKeys(out) {
				fmt.Printf("%s=%s\n", k, out[k])
			}
		}
		return nil
	})
}

func cmdRm(v *vault.Vault, args []string) error {
	if len(args) != 2 {
		return errors.New("uso: ferrolho rm PROJETO/AMBIENTE CHAVE")
	}
	p, e, err := needEnv(args[0])
	if err != nil {
		return err
	}
	return v.Update(func(d *vault.Data) error { return d.DeleteVar(p, e, args[1]) })
}

func cmdRmEnv(v *vault.Vault, args []string) error {
	if len(args) != 1 {
		return errors.New("uso: ferrolho rmenv PROJETO[/AMBIENTE]")
	}
	p, e := target(args[0])
	if !confirm(fmt.Sprintf("Excluir %q definitivamente?", args[0])) {
		return errors.New("cancelado")
	}
	return v.Update(func(d *vault.Data) error { return d.DeleteEnv(p, e) })
}

func confirm(q string) bool {
	fmt.Fprintf(os.Stderr, "%s [s/N] ", q)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "s" || line == "y" || line == "sim" || line == "yes"
}

func cmdRun(v *vault.Vault, args []string) error {
	if len(args) < 3 || args[1] != "--" {
		return errors.New("uso: ferrolho run PROJETO/AMBIENTE -- comando [args]")
	}
	p, e, err := needEnv(args[0])
	if err != nil {
		return err
	}
	env := os.Environ()
	err = v.Update(func(d *vault.Data) error {
		en, err := d.Env(p, e)
		if err != nil {
			return err
		}
		for k, s := range en.Vars {
			env = append(env, k+"="+s.Value)
		}
		d.Log("run", p+"/"+e+" "+args[2])
		return nil
	})
	if err != nil {
		return err
	}
	v.Lock() // key is wiped before the child runs
	c := exec.Command(args[2], args[3:]...)
	c.Env, c.Stdin, c.Stdout, c.Stderr = env, os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			os.Exit(ee.ExitCode())
		}
		return err
	}
	return nil
}

func cmdImport(v *vault.Vault, args []string) error {
	if len(args) != 2 {
		return errors.New("uso: ferrolho import PROJETO/AMBIENTE ARQUIVO.env")
	}
	p, e, err := needEnv(args[0])
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	vars, err := vault.ParseDotenv(string(raw))
	if err != nil {
		return err
	}
	err = v.Update(func(d *vault.Data) error {
		for k, val := range vars {
			if err := d.SetVar(p, e, k, val); err != nil {
				return err
			}
		}
		d.Log("env.import", fmt.Sprintf("%s/%s (%d variáveis)", p, e, len(vars)))
		return nil
	})
	if err == nil {
		fmt.Printf("%d variáveis importadas para %s/%s\n", len(vars), p, e)
	}
	return err
}

func cmdExport(v *vault.Vault, args []string) error {
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "saída JSON")
	if len(args) == 0 {
		return errors.New("uso: ferrolho export PROJETO/AMBIENTE [--json]")
	}
	tgt := args[0]
	_ = fs.Parse(args[1:])
	p, e, err := needEnv(tgt)
	if err != nil {
		return err
	}
	return v.Update(func(d *vault.Data) error {
		en, err := d.Env(p, e)
		if err != nil {
			return err
		}
		m := map[string]string{}
		for k, s := range en.Vars {
			m[k] = s.Value
		}
		d.Log("env.export", p+"/"+e)
		if *asJSON {
			return writeJSON(m)
		}
		fmt.Print(vault.FormatDotenv(m))
		return nil
	})
}

func cmdSecret(v *vault.Vault, args []string) error {
	if len(args) < 2 {
		return errors.New("uso: ferrolho secret set|get|ls|rm PROJETO [NOME] [VALOR]")
	}
	sub, project := args[0], args[1]
	need := func() (string, error) {
		if len(args) < 3 {
			return "", errors.New("informe o NOME do segredo")
		}
		return args[2], nil
	}
	switch sub {
	case "set":
		name, err := need()
		if err != nil {
			return err
		}
		val, err := valueArg(args[3:], "Valor: ")
		if err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error { return d.SetSecret(project, name, val) })
	case "get":
		name, err := need()
		if err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error {
			s, err := d.GetSecret(project, name)
			if err != nil {
				return err
			}
			d.Log("secret.read", project+" "+name)
			fmt.Println(s.Value)
			return nil
		})
	case "ls":
		return v.View(func(d *vault.Data) error {
			p, err := d.Project(project)
			if err != nil {
				return err
			}
			for _, n := range vault.SortedKeys(p.Secrets) {
				fmt.Println(n)
			}
			return nil
		})
	case "rm":
		name, err := need()
		if err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error { return d.DeleteSecret(project, name) })
	}
	return fmt.Errorf("subcomando desconhecido %q", sub)
}

func cmdPasswd(v *vault.Vault) error {
	pw, err := readPassword("Nova senha mestra: ")
	if err != nil {
		return err
	}
	pw2, err := readPassword("Repita a senha: ")
	if err != nil {
		return err
	}
	if pw != pw2 {
		return errors.New("as senhas não conferem")
	}
	if err := v.ChangePassword(pw, vault.DefaultKDF); err != nil {
		return err
	}
	if touchid.Enabled(v.Path()) {
		return touchid.Store(v.Path(), pw) // keep Keychain copy in sync
	}
	return nil
}

func cmdBackup(v *vault.Vault, args []string) error {
	if len(args) >= 1 {
		switch args[0] {
		case "now":
			p, err := v.BackupNow(time.Now())
			if err != nil {
				return err
			}
			if p == "" {
				fmt.Println("Nada mudou desde o último backup.")
			} else {
				fmt.Println("Backup criado:", p)
			}
			return nil
		case "list":
			list, err := vault.ListBackups(v.Path())
			for _, f := range list {
				if fi, e := os.Stat(f); e == nil {
					fmt.Printf("%s  %8d bytes  %s\n", fi.ModTime().Format("2006-01-02 15:04:05"), fi.Size(), f)
				}
			}
			return err
		case "verify":
			if len(args) != 2 {
				return errors.New("uso: ferrolho backup verify ARQUIVO")
			}
			pw, err := readPassword("Senha mestra do backup: ")
			if err != nil {
				return err
			}
			kf, err := readKeyFile()
			if err != nil {
				return err
			}
			n, err := vault.VerifyBackup(args[1], pw, kf)
			if err != nil {
				return err
			}
			fmt.Printf("OK: backup íntegro e abre com a senha informada (%d projetos).\n", n)
			return nil
		}
	}
	if len(args) != 1 {
		return errors.New("uso: ferrolho backup ARQUIVO | now | list | verify ARQUIVO")
	}
	if _, err := os.Stat(args[0]); err == nil {
		return errors.New("o arquivo de destino já existe")
	}
	raw, err := os.ReadFile(v.Path())
	if err != nil {
		return err
	}
	if err := os.WriteFile(args[0], raw, 0o600); err != nil {
		return err
	}
	fmt.Println("Backup criptografado salvo em", args[0])
	return nil
}

// ---------- connectors ----------

func cmdConnector(v *vault.Vault, args []string) error {
	if len(args) == 0 {
		return errors.New("uso: ferrolho connector list|enable|disable|token|token-rm|services|import-all|link|diff|pull|push")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	sub, rest := args[0], args[1:]
	need := func(n int, usage string) error {
		if len(rest) < n {
			return errors.New("uso: ferrolho connector " + usage)
		}
		return nil
	}
	known := func(id string) error {
		if _, ok := connector.Get(id); !ok {
			return fmt.Errorf("conector %q desconhecido (veja: ferrolho connector list)", id)
		}
		return nil
	}
	switch sub {
	case "list":
		return v.View(func(d *vault.Data) error {
			fmt.Printf("%-13s %-26s %-8s %-7s %s\n", "ID", "NOME", "ESTADO", "LER?", "CONTAS")
			fmt.Printf("%-13s %-26s %-8s %-7s %s\n", "render", "Render", map[bool]string{true: "ativo", false: "off"}[d.ConnectorEnabled("render")], "sim", "(ferrolho render key)")
			for _, c := range connector.Registry() {
				i := c.Info()
				var labels []string
				if cfg := d.Settings.Connectors[i.ID]; cfg != nil {
					for _, a := range cfg.Accounts {
						labels = append(labels, a.Label)
					}
				}
				fmt.Printf("%-13s %-26s %-8s %-7s %s\n", i.ID, i.Name, map[bool]string{true: "ativo", false: "off"}[d.ConnectorEnabled(i.ID)], map[bool]string{true: "sim", false: "só enviar"}[i.Caps.Read], strings.Join(labels, ", "))
			}
			return nil
		})
	case "enable", "disable":
		if err := need(1, sub+" ID"); err != nil {
			return err
		}
		if rest[0] != "render" {
			if err := known(rest[0]); err != nil {
				return err
			}
		}
		return v.Update(func(d *vault.Data) error { d.SetConnectorEnabled(rest[0], sub == "enable"); return nil })
	case "token":
		if err := need(1, "token ID [ROTULO]"); err != nil {
			return err
		}
		if err := known(rest[0]); err != nil {
			return err
		}
		label := "default"
		if len(rest) > 1 {
			label = rest[1]
		}
		info, _ := connector.Get(rest[0])
		fmt.Fprintln(os.Stderr, "Crie o token em:", info.Info().TokenURL, "\n"+info.Info().TokenHelp)
		tok, err := readPassword("Token (" + label + "): ")
		if err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error {
			if err := d.SetConnectorAccount(rest[0], label, tok); err != nil {
				return err
			}
			d.SetConnectorEnabled(rest[0], true)
			return nil
		})
	case "token-rm":
		if err := need(2, "token-rm ID ROTULO"); err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error { return d.DeleteConnectorAccount(rest[0], rest[1]) })
	case "services":
		if err := need(1, "services ID"); err != nil {
			return err
		}
		svcs, warns, err := connimport.ListServices(ctx, v, rest[0])
		for _, w := range warns {
			fmt.Fprintln(os.Stderr, "aviso:", w)
		}
		if err != nil {
			return err
		}
		for _, s := range svcs {
			fmt.Printf("%-24s %-14s %-40s %s\n", s.Workspace, s.Account, s.Name, s.ID)
		}
		return nil
	case "import-all":
		if err := need(1, "import-all ID"); err != nil {
			return err
		}
		opt, err := varImportOptions(rest[1:])
		if err != nil {
			return err
		}
		rep, err := connimport.All(ctx, v, rest[0], opt)
		if err != nil {
			return err
		}
		for _, e := range rep.Errors {
			fmt.Fprintln(os.Stderr, "aviso:", e)
		}
		for _, l := range rep.Results {
			if l.Error != "" {
				fmt.Printf("✗ %-40s %s\n", l.Service, l.Error)
				continue
			}
			extra := ""
			if l.Skipped > 0 {
				extra = fmt.Sprintf(" (%d ignoradas)", l.Skipped)
			}
			if l.Conflicts > 0 {
				extra += fmt.Sprintf(" — %d já existiam com valor diferente e foram mantidas (use --on-conflict update para trocar)", l.Conflicts)
			}
			fmt.Printf("✓ %-50s %d variáveis%s\n", l.Project, l.Count, extra)
		}
		return nil
	case "link":
		if err := need(3, "link PROJETO/AMBIENTE ID SERVICO"); err != nil {
			return err
		}
		p, e, err := needEnv(rest[0])
		if err != nil {
			return err
		}
		svcs, _, err := connimport.ListServices(ctx, v, rest[1])
		if err != nil {
			return err
		}
		var match []connimport.Tagged
		for _, s := range svcs {
			if s.ID == rest[2] || s.Name == rest[2] || s.Workspace+"/"+s.Name == rest[2] {
				match = append(match, s)
			}
		}
		if len(match) != 1 {
			return fmt.Errorf("serviço %q: %d correspondências (veja: ferrolho connector services %s)", rest[2], len(match), rest[1])
		}
		m := match[0]
		return v.Update(func(d *vault.Data) error {
			en, err := d.EnsureEnv(p, e)
			if err != nil {
				return err
			}
			en.Link = &vault.Link{Connector: rest[1], ServiceID: m.ID, Account: m.Account, Name: m.Name, Workspace: m.Workspace}
			d.Log("connector.link", p+"/"+e+" → "+rest[1]+"/"+m.Name)
			fmt.Printf("%s/%s ligado a %s / %s\n", p, e, m.Workspace, m.Name)
			return nil
		})
	case "diff", "pull", "push":
		if err := need(1, sub+" PROJETO/AMBIENTE"); err != nil {
			return err
		}
		p, e, err := needEnv(rest[0])
		if err != nil {
			return err
		}
		var t *connimport.Target
		if err := v.View(func(d *vault.Data) (err error) { t, err = connimport.Resolve(d, p, e); return }); err != nil {
			return err
		}
		var remote map[string]string
		if sub != "push" || t.Conn.Info().Caps.Read {
			if remote, err = t.Conn.GetVars(ctx, t.Token, t.Service); err != nil {
				return err
			}
		}
		switch sub {
		case "diff":
			printDiffLabel(render.Compare(t.Local, remote), "existe só no destino; não será apagada")
		case "pull":
			return v.Update(func(d *vault.Data) error {
				for k, val := range remote {
					if err := d.SetVar(p, e, k, val); err != nil {
						return err
					}
				}
				d.Log("connector.pull", fmt.Sprintf("%s/%s (%d variáveis)", p, e, len(remote)))
				fmt.Printf("%d variáveis trazidas\n", len(remote))
				return nil
			})
		case "push":
			fmt.Printf("Destino: %s · %s (%s)\n", t.Conn.Info().Name, t.Link.Name, t.Link.Workspace)
			if remote != nil {
				printDiffLabel(render.Compare(t.Local, remote), "existe só no destino; não será apagada")
			} else {
				fmt.Printf("Serão enviadas %d variáveis (a plataforma não permite comparar).\n", len(t.Local))
			}
			fmt.Fprintln(os.Stderr, "O envio só adiciona/altera variáveis; nada é apagado no destino.")
			if !(len(rest) > 1 && rest[1] == "--yes") && !confirm("Enviar?") {
				return errors.New("cancelado")
			}
			if err := t.Conn.SetVars(ctx, t.Token, t.Service, t.Local); err != nil {
				return err
			}
			_ = v.Update(func(d *vault.Data) error {
				d.Log("connector.push", fmt.Sprintf("%s/%s → %s (%d variáveis)", p, e, t.Link.Connector, len(t.Local)))
				return nil
			})
			fmt.Println("Enviado.")
		}
		return nil
	}
	return fmt.Errorf("subcomando desconhecido %q", sub)
}

// ---------- send / receive ----------

func cmdShare(v *vault.Vault, args []string) error {
	if len(args) != 1 || args[0] != "address" {
		return errors.New("uso: ferrolho share address")
	}
	var addr string
	if err := v.Update(func(d *vault.Data) (err error) { addr, err = d.ShareAddress(); return }); err != nil {
		return err
	}
	fp, _ := share.Fingerprint(addr)
	fmt.Println(addr)
	fmt.Fprintf(os.Stderr, "Impressão digital: %s  (confirme por voz com quem vai enviar)\n", fp)
	return nil
}

func cmdSend(args []string) error {
	fs := flag.NewFlagSet("send", flag.ExitOnError)
	to := fs.String("to", "", "endereço de recebimento (ferrolho1...)")
	name := fs.String("name", "", "nome do segredo")
	note := fs.String("note", "", "observação opcional")
	out := fs.String("out", "segredo.ferrolho", "arquivo de saída (- para a tela)")
	_ = fs.Parse(args)
	if *to == "" {
		return errors.New("uso: ferrolho send --to ENDERECO [--name NOME] [--note TXT] [--out ARQ]")
	}
	fp, err := share.Fingerprint(*to)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Destinatário (impressão digital %s). Confirme com a pessoa por outro canal.\n", fp)
	var val string
	if stat, e := os.Stdin.Stat(); e == nil && stat.Mode()&os.ModeCharDevice == 0 {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		val = strings.TrimRight(string(b), "\r\n")
	} else if val, err = readPassword("Segredo (não aparece na tela): "); err != nil {
		return err
	}
	text, err := share.Seal(*to, share.Payload{Name: *name, Value: val, Note: *note})
	if err != nil {
		return err
	}
	if *out == "-" {
		fmt.Print(text)
		return nil
	}
	if _, err := os.Stat(*out); err == nil {
		return fmt.Errorf("%s já existe; escolha outro nome com --out", *out)
	}
	if err := os.WriteFile(*out, []byte(text), 0o600); err != nil {
		return err
	}
	fmt.Println("Arquivo criptografado criado:", *out, "— pode enviar por WhatsApp; só o dono do endereço consegue abrir.")
	return nil
}

func cmdReceive(v *vault.Vault, args []string) error {
	fs := flag.NewFlagSet("receive", flag.ExitOnError)
	env := fs.String("env", "", "guardar como variável neste ambiente (em vez de segredo)")
	name := fs.String("name", "", "nome a usar (padrão: o que o remetente informou)")
	if len(args) < 2 {
		return errors.New("uso: ferrolho receive ARQUIVO PROJETO [--env AMBIENTE] [--name NOME]")
	}
	file, project := args[0], args[1]
	_ = fs.Parse(args[2:])
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	raw, err := share.ReadLimited(f)
	f.Close()
	if err != nil {
		return err
	}
	var p *share.Payload
	var saved string
	if err := v.Update(func(d *vault.Data) (err error) {
		p, saved, err = d.ReceiveSealed(raw, project, *env, *name)
		return
	}); err != nil {
		return err
	}
	where := project + " (segredo)"
	if *env != "" {
		where = project + "/" + *env + " (variável)"
	}
	fmt.Printf("Recebido e guardado em %s como %q.\n", where, saved)
	if p.Note != "" {
		fmt.Println("Observação do remetente:", p.Note)
	}
	return nil
}

// ---------- Render ----------

func renderClient(v *vault.Vault, label string) (*render.Client, error) {
	var key string
	err := v.View(func(d *vault.Data) (err error) { key, err = d.RenderKeyFor(label); return })
	if err != nil {
		return nil, errors.New("API key do Render não configurada — rode: ferrolho render key")
	}
	return render.New(key), nil
}

func linkedService(v *vault.Vault, tgt string) (project, env, id, ws, label string, local map[string]string, err error) {
	project, env, err = needEnv(tgt)
	if err != nil {
		return
	}
	err = v.View(func(d *vault.Data) error {
		e, err := d.Env(project, env)
		if err != nil {
			return err
		}
		if e.RenderServiceID == "" {
			return errors.New("ambiente não ligado ao Render — rode: ferrolho render link")
		}
		id, ws, label = e.RenderServiceID, e.RenderWorkspace, e.RenderKeyLabel
		local = map[string]string{}
		for k, s := range e.Vars {
			local[k] = s.Value
		}
		return nil
	})
	return
}

func cmdRender(v *vault.Vault, args []string) error {
	if len(args) == 0 {
		return errors.New("uso: ferrolho render key|services|link|diff|pull|push")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	sub, rest := args[0], args[1:]
	switch sub {
	case "key":
		label := "default"
		if len(rest) > 0 {
			label = rest[0]
		}
		k, err := readPassword("API key do Render (" + label + "): ")
		if err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error { return d.SetRenderKey(label, k) })
	case "keys":
		return v.View(func(d *vault.Data) error {
			for _, k := range d.Settings.RenderKeys {
				fmt.Println(k.Label)
			}
			return nil
		})
	case "import-all":
		opt, err := varImportOptions(rest)
		if err != nil {
			return err
		}
		rep, err := renderimport.All(ctx, v, opt)
		if err != nil {
			return err
		}
		for _, e := range rep.Errors {
			fmt.Fprintln(os.Stderr, "aviso:", e)
		}
		for _, l := range rep.Results {
			if l.Error != "" {
				fmt.Printf("✗ %-40s %s\n", l.Service, l.Error)
				continue
			}
			extra := ""
			if l.Skipped > 0 {
				extra = fmt.Sprintf(" (%d ignoradas)", l.Skipped)
			}
			if l.Conflicts > 0 {
				extra += fmt.Sprintf(" — %d já existiam com valor diferente e foram mantidas (use --on-conflict update para trocar)", l.Conflicts)
			}
			fmt.Printf("✓ %-50s %d variáveis%s\n", l.Project, l.Count, extra)
		}
		return nil
	case "key-rm":
		if len(rest) != 1 {
			return errors.New("uso: ferrolho render key-rm ROTULO")
		}
		return v.Update(func(d *vault.Data) error { return d.DeleteRenderKey(rest[0]) })
	}
	var keys []render.Keyed
	_ = v.View(func(d *vault.Data) error {
		for _, k := range d.Settings.RenderKeys {
			keys = append(keys, render.Keyed{Label: k.Label, Key: k.Key})
		}
		return nil
	})
	if len(keys) == 0 {
		return errors.New("API key do Render não configurada — rode: ferrolho render key")
	}
	switch sub {
	case "services":
		svcs, errs := render.AllServices(ctx, keys)
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, "aviso:", e)
		}
		for _, s := range svcs {
			fmt.Printf("%-24s %-26s %-30s %s\n", s.OwnerName, s.ID, s.Name, s.Type)
		}
		return nil
	case "link":
		if len(rest) != 2 {
			return errors.New("uso: ferrolho render link PROJETO/AMBIENTE SERVICO")
		}
		p, e, err := needEnv(rest[0])
		if err != nil {
			return err
		}
		svcs, errs := render.AllServices(ctx, keys)
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, "aviso:", e)
		}
		// SERVICO can be: srv-id, "Workspace/nome", or a plain name (must be unique across workspaces)
		var match []render.KeyedService
		for _, s := range svcs {
			if s.ID == rest[1] || s.Name == rest[1] || s.OwnerName+"/"+s.Name == rest[1] {
				match = append(match, s)
			}
		}
		if len(match) == 0 {
			return fmt.Errorf("serviço %q não encontrado (veja: ferrolho render services)", rest[1])
		}
		if len(match) > 1 {
			return fmt.Errorf("%q existe em mais de um workspace; use \"Workspace/nome\" ou o id srv-...", rest[1])
		}
		svc := match[0]
		return v.Update(func(d *vault.Data) error {
			en, err := d.EnsureEnv(p, e)
			if err != nil {
				return err
			}
			en.RenderServiceID, en.RenderWorkspace, en.RenderKeyLabel = svc.ID, svc.OwnerName, svc.KeyLabel
			d.Log("render.link", p+"/"+e+" → "+svc.OwnerName+"/"+svc.ID)
			fmt.Printf("%s/%s ligado a %s / %s\n", p, e, svc.OwnerName, svc.Name)
			return nil
		})
	case "diff", "pull", "push":
		if len(rest) < 1 {
			return fmt.Errorf("uso: ferrolho render %s PROJETO/AMBIENTE", sub)
		}
		p, e, id, ws, label, local, err := linkedService(v, rest[0])
		if err != nil {
			return err
		}
		c, err := renderClient(v, label)
		if err != nil {
			return err
		}
		remote, err := c.EnvVars(ctx, id)
		if err != nil {
			return err
		}
		d := render.Compare(local, remote)
		switch sub {
		case "diff":
			printDiff(d)
		case "pull":
			return v.Update(func(dd *vault.Data) error {
				for k, val := range remote {
					if err := dd.SetVar(p, e, k, val); err != nil {
						return err
					}
				}
				dd.Log("render.pull", fmt.Sprintf("%s/%s (%d variáveis)", p, e, len(remote)))
				fmt.Printf("%d variáveis trazidas do Render\n", len(remote))
				return nil
			})
		case "push":
			fmt.Printf("Destino: workspace %q, serviço %s\n", ws, id)
			printDiff(d)
			if d.Empty() {
				return nil
			}
			yes := len(rest) > 1 && rest[1] == "--yes"
			if !yes {
				fmt.Fprintln(os.Stderr, "ATENÇÃO: isso SUBSTITUI todas as variáveis do serviço (as 'removidas' acima serão apagadas no Render).")
				if !confirm("Enviar ao Render?") {
					return errors.New("cancelado")
				}
			}
			if err := c.SetEnvVars(ctx, id, local); err != nil {
				return err
			}
			_ = v.Update(func(dd *vault.Data) error {
				dd.Log("render.push", fmt.Sprintf("%s/%s (%d variáveis)", p, e, len(local)))
				return nil
			})
			fmt.Println("Enviado.")
		}
		return nil
	}
	return fmt.Errorf("subcomando desconhecido %q", sub)
}

func printDiff(d render.Diff) { printDiffLabel(d, "será removida do Render") }

func printDiffLabel(d render.Diff, removed string) {
	if d.Empty() {
		fmt.Println("Sem diferenças.")
		return
	}
	show := func(sign, title string, keys []string) {
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Printf("%s %s  (%s)\n", sign, k, title)
		}
	}
	show("+", "nova no Render", d.Added)
	show("~", "alterada", d.Changed)
	show("-", removed, d.Removed)
}

// ---------- security, trash, health, import-from, totp ----------

func cmdKeyFileNew(file string) error {
	if _, err := os.Stat(file); err == nil {
		return errors.New("o arquivo já existe")
	}
	b, err := vault.NewKeyFile()
	if err != nil {
		return err
	}
	if err := os.WriteFile(file, b, 0o600); err != nil {
		return err
	}
	fmt.Println("Arquivo-chave criado:", file, "\nGuarde uma cópia em local separado do cofre: sem ele (e sem chave de recuperação) o cofre não abre.")
	return nil
}

func cmdKeyFile(v *vault.Vault, args []string) error {
	if len(args) == 0 || (args[0] != "enable" && args[0] != "disable") || (args[0] == "enable" && len(args) != 2) {
		return errors.New("uso: ferrolho keyfile new ARQ | enable ARQ | disable")
	}
	pw, err := readPassword("Senha mestra (para recriar a chave): ")
	if err != nil {
		return err
	}
	chk, err := vault.OpenWithKeyFile(v.Path(), pw, mustKeyFile())
	if err != nil {
		return err
	}
	chk.Lock()
	if args[0] == "disable" {
		return v.SetKeyFile(pw, nil)
	}
	kf, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	if len(kf) == 0 {
		return errors.New("arquivo-chave vazio")
	}
	if err := v.SetKeyFile(pw, kf); err != nil {
		return err
	}
	fmt.Println("Arquivo-chave ativado. Use --keyfile", args[1], "daqui em diante.")
	return nil
}

func mustKeyFile() []byte { b, _ := readKeyFile(); return b }

func cmdRecovery(v *vault.Vault, args []string) error {
	if len(args) == 0 {
		return errors.New("uso: ferrolho recovery create | remove | split N K")
	}
	switch args[0] {
	case "create":
		key, err := v.CreateRecovery()
		if err != nil {
			return err
		}
		fmt.Println("CHAVE DE RECUPERAÇÃO (aparece só agora — imprima e guarde em lugar seguro, longe do computador):")
		fmt.Println()
		fmt.Println("  ", key)
		fmt.Println()
		fmt.Println("Quem tiver esta chave abre o cofre sem a senha. Use 'recovery split' para dividir entre pessoas de confiança.")
		return nil
	case "remove":
		return v.RemoveRecovery()
	case "split":
		if len(args) != 3 && len(args) != 4 {
			return errors.New("uso: ferrolho recovery split N K   (N partes; K bastam para recuperar; a chave é pedida sem eco)")
		}
		var n, k int
		fmt.Sscan(args[1], &n)
		fmt.Sscan(args[2], &k)
		var key string
		if len(args) == 4 {
			fmt.Fprintln(os.Stderr, "aviso: passar a chave como argumento a grava no histórico do shell; omita-a para digitá-la sem eco.")
			key = args[3]
		} else {
			var err error
			if key, err = readSecret("Chave de recuperação (FRK1-...): "); err != nil {
				return err
			}
		}
		shares, err := vault.SplitRecovery(key, n, k)
		if err != nil {
			return err
		}
		fmt.Printf("%d partes (qualquer %d recuperam a chave; menos que isso não revelam nada). Entregue cada uma a uma pessoa diferente:\n", n, k)
		for i, sh := range shares {
			fmt.Printf("  %d: %s\n", i+1, sh)
		}
		return nil
	}
	return errors.New("uso: ferrolho recovery create | remove | split N K")
}

func cmdRecover(path string) error {
	key, err := readSecret("Chave de recuperação (FRK1-...): ")
	if err != nil {
		return err
	}
	v, err := vault.OpenWithRecovery(path, key)
	if err != nil {
		return err
	}
	defer v.Lock()
	pw, err := readPassword("Nova senha mestra: ")
	if err != nil {
		return err
	}
	pw2, err := readPassword("Repita a senha: ")
	if err != nil {
		return err
	}
	if pw != pw2 {
		return errors.New("as senhas não conferem")
	}
	if err := v.ChangePassword(pw, vault.DefaultKDF); err != nil {
		return err
	}
	if v.HasKeyFile() {
		if err := v.SetKeyFile(pw, nil); err != nil {
			return err
		}
		fmt.Println("O arquivo-chave antigo foi desativado; reative-o se quiser (ferrolho keyfile enable).")
	}
	if touchid.Enabled(path) {
		_ = touchid.Store(path, pw)
	}
	fmt.Println("Acesso recuperado e nova senha definida.")
	return nil
}

func cmdRecoveryCombine(parts []string) error {
	if len(parts) > 0 {
		fmt.Fprintln(os.Stderr, "aviso: partes como argumento ficam no histórico do shell; omita-as para digitá-las sem eco.")
	} else {
		for i := 1; ; i++ {
			p, err := readSecret(fmt.Sprintf("Parte %d (vazio para terminar): ", i))
			if err != nil && p == "" {
				break
			}
			if p == "" {
				break
			}
			parts = append(parts, p)
		}
	}
	key, err := vault.CombineRecovery(parts)
	if err != nil {
		return err
	}
	fmt.Println(key)
	return nil
}

func cmdTrash(v *vault.Vault, args []string) error {
	sub := "list"
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "list":
		return v.View(func(d *vault.Data) error {
			for _, t := range d.Trash {
				fmt.Printf("%s  %-8s %s/%s %s  (apagado em %s)\n", t.ID, t.Kind, t.Project, t.Env, t.Name, t.DeletedAt.Local().Format("2006-01-02 15:04"))
			}
			return nil
		})
	case "restore", "purge":
		if len(args) != 2 {
			return errors.New("uso: ferrolho trash " + sub + " ID")
		}
		return v.Update(func(d *vault.Data) error {
			if sub == "restore" {
				return d.RestoreTrash(args[1])
			}
			return d.PurgeTrash(args[1])
		})
	case "empty":
		if !confirm("Esvaziar a lixeira definitivamente?") {
			return errors.New("cancelado")
		}
		return v.Update(func(d *vault.Data) error { d.EmptyTrash(); return nil })
	}
	return errors.New("uso: ferrolho trash list|restore ID|purge ID|empty")
}

func cmdHealth(v *vault.Vault) error {
	return v.View(func(d *vault.Data) error {
		h := d.Health(time.Now())
		show := func(title string, refs []vault.ItemRef) {
			if len(refs) == 0 {
				return
			}
			fmt.Printf("%s (%d)\n", title, len(refs))
			for _, r := range refs {
				extra := ""
				if r.Detail != "" {
					extra = "  [" + r.Detail + "]"
				}
				fmt.Printf("  - %s/%s %s%s\n", r.Project, r.Env, r.Name, extra)
			}
		}
		fmt.Printf("%d itens analisados.\n", h.Total)
		show("Senhas fracas", h.Weak)
		for _, g := range h.Reused {
			show("Mesma senha em vários itens", g)
		}
		show("Antigas / sem troca (dias)", h.Old)
		show("Expirando ou expirados", h.Expiring)
		if len(h.Weak)+len(h.Reused)+len(h.Old)+len(h.Expiring) == 0 {
			fmt.Println("Tudo certo.")
		}
		return nil
	})
}

func cmdImportFrom(v *vault.Vault, args []string) error {
	fs := flag.NewFlagSet("import-from", flag.ExitOnError)
	format := fs.String("format", "auto", "auto | bitwarden-json | csv")
	project := fs.String("project", "Importados", "projeto para itens sem pasta")
	onDup := fs.String("on-duplicate", "keep", "se a senha for diferente da guardada: keep (mantém as duas) | skip | update (troca; a antiga vai para o histórico). Sem a opção, num terminal, o Ferrolho pergunta")
	dry := fs.Bool("dry-run", false, "só mostra o que aconteceria, sem gravar")
	if len(args) == 0 {
		return errors.New("uso: ferrolho import-from [--format auto] ARQUIVO [--project NOME] [--on-duplicate keep|skip|update] [--dry-run]")
	}
	file := args[0]
	_ = fs.Parse(args[1:])
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	items, err := importers.Parse(*format, raw)
	if err != nil {
		return err
	}
	explicit := false
	fs.Visit(func(f *flag.Flag) { explicit = explicit || f.Name == "on-duplicate" })
	opt := vault.ImportOptions{DefaultProject: *project, OnDuplicate: *onDup, DryRun: *dry}
	if !explicit && !*dry && term.IsTerminal(int(os.Stdin.Fd())) {
		opt.Decide = askDuplicate()
	}
	var rep vault.ImportReport
	run := func(d *vault.Data) (err error) { rep, err = d.ImportWith(items, opt); return }
	if *dry {
		if err := v.View(run); err != nil {
			return err
		}
	} else if err := v.Update(run); err != nil {
		return err
	}
	prefix := ""
	if *dry {
		prefix = "[simulação, nada foi gravado] "
	}
	fmt.Printf("%s%d itens encontrados: %d novos, %d já existiam iguais, %d com conflito (senha ou dados diferentes).\n", prefix, len(items), rep.New, rep.Identical, rep.Conflicts)
	if rep.Conflicts > 0 {
		fmt.Printf("%sConflitos: %d mantidos como cópia, %d ignorados, %d atualizados (modo %s).\n", prefix, rep.Added, rep.Skipped, rep.Updated, *onDup)
	}
	if !*dry {
		fmt.Println("Apague o arquivo exportado: ele contém suas senhas em texto puro.")
	}
	return nil
}

// askDuplicate pergunta o que fazer quando a senha importada difere da guardada.
// Lembra a resposta "para todos" até o fim da importação. Nunca mostra senhas.
func askDuplicate() func(vault.ImportConflict) string {
	sticky := ""
	return func(c vault.ImportConflict) string {
		if sticky != "" {
			return sticky
		}
		who := c.Existing
		if c.Site != "" || c.User != "" {
			who = fmt.Sprintf("%s (%s, %s)", c.Existing, c.Site, c.User)
		}
		fmt.Fprintf(os.Stderr, "\nA senha de %q em %q é diferente da que está no arquivo.\n", who, c.Project)
		for {
			fmt.Fprint(os.Stderr, "  [a] atualizar  [m] manter as duas  [p] pular  [ta] atualizar todas  [tm] manter todas  (padrão: m): ")
			line, err := stdinReader.ReadString('\n')
			switch strings.ToLower(strings.TrimSpace(line)) {
			case "a":
				return vault.DupUpdate
			case "", "m":
				return vault.DupKeep
			case "p":
				return vault.DupSkip
			case "ta":
				sticky = vault.DupUpdate
				return sticky
			case "tm":
				sticky = vault.DupKeep
				return sticky
			}
			if err != nil {
				return vault.DupKeep
			}
		}
	}
}

// varImportOptions lê --on-conflict keep|update. Sem a opção, num terminal, pergunta
// a cada variável que já existe com valor diferente; sem terminal, mantém o valor atual.
func varImportOptions(args []string) (vault.VarImportOptions, error) {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	mode := fs.String("on-conflict", "", "se a variável já existir com outro valor: keep (padrão) | update (o antigo vai para o histórico). Sem a opção, num terminal, o Ferrolho pergunta")
	if err := fs.Parse(args); err != nil {
		return vault.VarImportOptions{}, err
	}
	if fs.NArg() > 0 {
		return vault.VarImportOptions{}, fmt.Errorf("argumento inesperado %q", fs.Arg(0))
	}
	if *mode != "" && *mode != vault.VarKeep && *mode != vault.VarUpdate {
		return vault.VarImportOptions{}, fmt.Errorf("--on-conflict deve ser keep ou update")
	}
	o := vault.VarImportOptions{OnConflict: *mode}
	if *mode == "" && term.IsTerminal(int(os.Stdin.Fd())) {
		o.Decide = askVarConflict()
	}
	return o, nil
}

func askVarConflict() func(vault.VarConflict) string {
	sticky := ""
	return func(c vault.VarConflict) string {
		if sticky != "" {
			return sticky
		}
		fmt.Fprintf(os.Stderr, "\nA variável %s em %s/%s tem valor diferente no serviço.\n", c.Key, c.Project, c.Env)
		for {
			fmt.Fprint(os.Stderr, "  [a] atualizar  [m] manter a atual  [ta] atualizar todas  [tm] manter todas  (padrão: m): ")
			line, err := stdinReader.ReadString('\n')
			switch strings.ToLower(strings.TrimSpace(line)) {
			case "a":
				return vault.VarUpdate
			case "", "m":
				return vault.VarKeep
			case "ta":
				sticky = vault.VarUpdate
				return sticky
			case "tm":
				sticky = vault.VarKeep
				return sticky
			}
			if err != nil {
				return vault.VarKeep
			}
		}
	}
}

func cmdTOTP(v *vault.Vault, args []string) error {
	if len(args) < 2 {
		return errors.New("uso: ferrolho totp PROJETO NOME   |   ferrolho totp PROJETO/AMBIENTE CHAVE")
	}
	p, e := target(args[0])
	var seed string
	if err := v.View(func(d *vault.Data) error {
		it, err := d.Item(p, e, args[1])
		if err != nil {
			return err
		}
		seed = it.TOTP
		return nil
	}); err != nil {
		return err
	}
	if seed == "" {
		return errors.New("este item não tem TOTP configurado")
	}
	code, left, err := vault.TOTPCode(seed, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("%s  (expira em %ds)\n", code, left)
	return nil
}
