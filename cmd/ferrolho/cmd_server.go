package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/lvdamaceno/ferrolho/internal/macapp"
	"github.com/lvdamaceno/ferrolho/internal/web"
	"github.com/lvdamaceno/ferrolho/internal/wintray"
)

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
			seen := ""
			if !x.LastSeen.IsZero() {
				seen = ", visto " + x.LastSeen.Local().Format("2006-01-02 15:04")
			}
			if x.Expired {
				seen += " (expirado por falta de uso)"
			}
			fmt.Printf("%s  %-30s pareado em %s%s\n", x.ID, x.Name, x.Created.Local().Format("2006-01-02 15:04"), seen)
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
	s.Quit = stop // o menu ≡ → «Sair do Ferrolho» encerra o servidor, como o Ctrl+C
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
	// The menu bar / tray icon must stay: there the app does not quit by itself
	// after hours without use (the vault still auto-locks).
	s.KeepRunning = macapp.Available() || wintray.Available()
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
		macapp.Run(appMenu(s, func() { openBrowser(url) }))
		return nil
	}
	if wintray.Available() {
		// Windows: the app has no window, so show an icon in the notification
		// area with the same menu as the Mac's.
		s.Quit = func() { stop(); wintray.Quit() }
		go func() { _ = s.Serve(ctx, ln); wintray.Quit() }()
		wintray.Run(trayMenu(s, func() { openBrowser(url) }, stop))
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
