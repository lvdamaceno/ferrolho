package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/lvdamaceno/ferrolho/internal/vault"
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
  receive ARQUIVO PROJETO [--env AMBIENTE] [--name NOME] [--overwrite] [--yes] [--show-note]   abre, mostra nome e destino e guarda no cofre

Outros:
  gen [TAMANHO] [--no-symbols]  gera senha forte
  touchid on|off|status         destravar com Touch ID (macOS; guarda a senha no Keychain)
  passwd                        troca a senha mestra
  backup ARQUIVO | now | list | verify ARQUIVO | rehearse ARQUIVO [BUSCA] [--recovery]   cópia do cofre (já criptografada); backups automáticos ficam em ~/.ferrolho/backups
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
