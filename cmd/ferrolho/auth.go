package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/lvdamaceno/ferrolho/internal/touchid"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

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
