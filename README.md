<p align="center"><img src="assets/icon-512.png" width="120" alt="Ferrolho"></p>

# Ferrolho

**Cofre local, criptografado e open source para variáveis de ambiente, chaves e segredos.**
Tudo fica **na sua máquina** (nada vai para a nuvem), com **interface no navegador** e **linha de comando**, num único programa sem dependências. Feito para gerenciar as variáveis de vários serviços do [Render](https://render.com) sem planilhas, `.env` espalhados ou mensagens com senhas — mas funciona como cofre para qualquer projeto.

> 🇬🇧 English version: [README.en.md](README.en.md)

---

## Índice
- [Para quem é](#para-quem-é)
- [Recursos](#recursos)
- [Instalação](#instalação)
- [Primeiros passos](#primeiros-passos)
- [Guia da interface web](#guia-da-interface-web)
- [Guia da linha de comando](#guia-da-linha-de-comando)
- [Integração com o Render](#integração-com-o-render)
- [Touch ID (macOS)](#touch-id-macos)
- [Onde ficam os dados, backup e restauração](#onde-ficam-os-dados-backup-e-restauração)
- [Segurança](#segurança)
- [Solução de problemas](#solução-de-problemas)
- [Desenvolvimento](#desenvolvimento)
- [Licença](#licença)

## Para quem é
- **Quem não é da área de TI:** abra a interface, crie uma senha mestra e use como um gerenciador de senhas organizado por projetos. Não precisa de terminal além de um comando para abrir.
- **Quem é da área de TI:** CLI completa e scriptável (`get`, `set`, `run`, `export --json`…), injeção de variáveis em processos sem gravar em disco, sincronização com o Render (diff/pull/push) e log de auditoria.

## Recursos
- 🔐 **Criptografia forte:** Argon2id + XChaCha20-Poly1305. Até os *nomes* de projetos e variáveis ficam cifrados no arquivo.
- 🏠 **100% local:** sem conta, sem servidor, sem telemetria. A interface só escuta em `127.0.0.1`.
- 🗂 **Organização em árvore:** Workspace → Projeto → Ambiente (ou serviço) → variáveis; mais "Segredos e notas" por projeto (tokens, chaves SSH/PEM, notas de várias linhas).
- 🕘 **Histórico de versões** de cada valor, com restaurar.
- 🔎 **Busca global** com `⌘K` / `Ctrl+K`.
- ☁️ **Integração com o Render:** importa todos os serviços de uma vez (agrupados como no painel do Render), compara (diff), traz (pull) e envia (push) variáveis, com várias keys (uma por workspace).
- 👆 **Touch ID** no macOS (opcional).
- 🧾 **Auditoria:** registro de leituras e alterações (nunca grava os valores).
- 🌗 Tema claro/escuro e interface em **português e inglês**.
- 📦 **Um único binário**, sem dependências de execução.

## Instalação

### Requisitos
- [Go](https://go.dev/dl/) **1.26 ou superior** (só para compilar).
- **macOS:** as Command Line Tools (`xcode-select --install`) — necessárias para o Touch ID (cgo). Sem elas, compile com `CGO_ENABLED=0` (o Touch ID fica indisponível).
- Linux e Windows funcionam sem o Touch ID.

### Compilando do código-fonte
```bash
git clone https://github.com/lvdamaceno/ferrolho.git   # substitua se usar um fork
cd ferrolho
go build -o ferrolho ./cmd/ferrolho
```

### Usar de qualquer pasta
```bash
# macOS / Linux (exemplo): copie o binário para uma pasta que já esteja no PATH
cp ferrolho /usr/local/bin/        # pode precisar de sudo
# ou use: go install ./cmd/ferrolho   (instala em ~/go/bin; adicione essa pasta ao PATH)
```
Depois: `ferrolho help`. Nos exemplos abaixo, use `./ferrolho` se ainda estiver rodando da pasta do projeto.

## Primeiros passos
```bash
ferrolho ui
```
Abre o navegador em um endereço local (`http://127.0.0.1:<porta>`). Na primeira vez, você cria a **senha mestra**:

- Ela protege tudo e **não pode ser recuperada** se for esquecida. Use uma frase longa e guarde-a num lugar seguro.
- Prefira 12+ caracteres. A tela mostra um medidor de força.

Prefere o terminal? `ferrolho init` cria o cofre e pede a senha.

O cofre fica em `~/.ferrolho/vault.db` (veja [onde ficam os dados](#onde-ficam-os-dados-backup-e-restauração)).

## Guia da interface web

### Barra lateral
- **Árvore:** pastas de **workspace** (quando vêm do Render) contendo **projetos**, que contêm **ambientes/serviços**. Cada projeto também tem **Segredos e notas**. Os números à direita são as quantidades; o ponto verde marca ambientes ligados a um serviço do Render.
- **Busca:** filtra a árvore. Para buscar *dentro de tudo* (inclusive nomes de variáveis), use **⌘K** (Mac) ou **Ctrl+K**.
- **Novo projeto (+)** e **Importar do Render (⬇)** ficam no título "Projetos". Passe o mouse num projeto para ver o **+** de novo ambiente.
- **Rodapé:** Render, Auditoria, Gerador de senhas, Tema, Idioma e Travar cofre.

### Variáveis de um ambiente
- A tabela lista **nome**, **valor (oculto)**, **quando foi alterada** e ações rápidas (👁 mostrar/ocultar, copiar).
- **Copiar** limpa a área de transferência sozinha após 30 segundos.
- Use o campo **Filtrar** para achar variáveis pelo nome.
- **Nova variável** abre um editor (o botão *Gerar* cria um valor aleatório forte). Valores de várias linhas são aceitos.
- O menu **⋯** tem: Ligar a serviço do Render, **Importar .env**, **Exportar .env** e Excluir ambiente.

### Painel de detalhes
Clique numa variável para abrir o painel à direita: valor (mostrar/copiar), datas, número de versões e **Histórico**, onde cada versão antiga pode ser vista, copiada ou **restaurada**. O histórico só aparece depois de você mostrar o valor.

### Segredos e notas
Dentro de cada projeto, guarda qualquer coisa que não seja variável de ambiente: tokens, chaves SSH, certificados PEM, senhas de painéis, notas. Funciona como as variáveis (mostrar, copiar, histórico).

### Outros
- **Gerador de senhas:** tamanho de 8 a 64, com ou sem símbolos.
- **Auditoria:** quem/quando leu, alterou, importou ou enviou (sem os valores).
- **Travar cofre:** apaga a chave da memória. Também trava sozinho após **10 minutos** sem uso.
- **Tema e idioma:** o botão de tema alterna automático/claro/escuro; o de idioma troca entre português e inglês.

## Guia da linha de comando

```
ferrolho [--vault CAMINHO] <comando> [argumentos]
```
`ALVO` significa `projeto/ambiente` (ex.: `meuapp/production`). Se só o projeto for dado, usa-se o ambiente `default`. A senha é pedida no terminal (ou Touch ID, se ativado).

| Comando | O que faz |
|---|---|
| `init` | Cria o cofre (pede a senha mestra) |
| `ui [--port N] [--no-open] [--idle 10m]` | Abre a interface web (só localhost) |
| `set ALVO CHAVE [VALOR]` | Grava uma variável. Sem `VALOR`: pergunta sem mostrar. `-` lê do stdin |
| `get ALVO CHAVE` | Imprime o valor |
| `ls [ALVO\|PROJETO] [--show] [--json]` | Lista projetos, ambientes ou variáveis (valores ocultos, a menos que use `--show`) |
| `rm ALVO CHAVE` | Remove uma variável |
| `rmenv ALVO` | Remove um ambiente (ou o projeto inteiro, se só `PROJETO`); pede confirmação |
| `run ALVO -- comando args…` | Roda o comando com as variáveis no ambiente do processo (nada vai para disco) |
| `import ALVO arquivo.env` | Importa um `.env` |
| `export ALVO [--json]` | Escreve o `.env` (ou JSON) na saída |
| `secret set\|get\|ls\|rm PROJETO [NOME] [VALOR]` | Segredos livres por projeto |
| `gen [TAMANHO] [--no-symbols]` | Gera uma senha forte |
| `passwd` | Troca a senha mestra |
| `backup ARQUIVO` | Copia o cofre (já criptografado) |
| `audit` | Mostra o histórico de ações |
| `touchid on\|off\|status` | Touch ID (macOS) |
| `render …` | Integração com o Render (veja abaixo) |
| `version` / `help` | Versão / ajuda |

### Exemplos
```bash
# guardar e ler
ferrolho set meuapp/production DATABASE_URL            # pergunta o valor, sem mostrar
ferrolho get meuapp/production DATABASE_URL
ferrolho ls meuapp/production --show

# importar um .env existente e rodar um programa com essas variáveis
ferrolho import meuapp/production .env
ferrolho run meuapp/production -- npm start

# usar em scripts
ferrolho export meuapp/production --json | jq 'keys'
echo "$TOKEN" | ferrolho set meuapp/production API_TOKEN -

# guardar uma chave SSH como segredo do projeto
ferrolho secret set meuapp deploy-key - < ~/.ssh/id_ed25519

# gerar senha de 32 caracteres só com letras e números
ferrolho gen 32 --no-symbols
```

> 💡 Evite passar valores sensíveis como argumento (`ferrolho set ALVO KEY valor`): eles ficam no histórico do shell. Omita o valor (digitação oculta) ou use `-` com stdin.

## Integração com o Render

O Ferrolho lê e escreve as **variáveis de ambiente** dos seus serviços do Render pela API oficial. Os *secret files* ainda não são suportados.

### 1. Crie uma API key no Render
No Render: **Account Settings → API Keys → Create API key**.
- Escolha o **workspace** (cada key vale para **um** workspace; se você usa vários, crie **uma key por workspace**).
- Marque as permissões:
  - **Services → Read**
  - **Environment variables and secret files → Read & write** (leitura para `diff`/`pull`; escrita para `push`)
  - **Projects and environments → Read** (para agrupar como no painel do Render)
  - ou simplesmente **All**.

> Keys antigas (criadas antes das keys por workspace) enxergam todos os seus workspaces.

### 2. Cadastre a key no Ferrolho
- **Web:** barra lateral → **Render** → *Adicionar uma key* (rótulo, por exemplo o nome do workspace + a key).
- **CLI:** `ferrolho render key "Meu Workspace"` (cola a key sem mostrar). Usar o **mesmo rótulo** substitui a key anterior.

A key fica guardada **dentro do cofre criptografado**, nunca em texto puro.

### 3. Importe tudo
- **Web:** ícone ⬇ ao lado de "Projetos" (ou **Render → Importar todos**).
- **CLI:** `ferrolho render import-all`

A organização espelha o Render: **workspace** (pasta) → **projeto** → **serviço** (ambiente). Serviços sem projeto vão para "Sem projeto". Se um projeto do Render tiver vários ambientes (produção/staging), o nome do serviço ganha o prefixo do ambiente (`production - api`). Importar de novo **atualiza** os valores e **move** o que já existia para o lugar certo, sem duplicar. **Nada é alterado no Render.**

### 4. Sincronize um ambiente
```bash
ferrolho render services                     # lista os serviços visíveis (por workspace)
ferrolho render link meuapp/production "Meu Workspace/api"   # liga um ambiente a um serviço
ferrolho render diff meuapp/production       # compara (mostra só nomes de variáveis)
ferrolho render pull meuapp/production       # traz do Render para o cofre
ferrolho render push meuapp/production       # envia do cofre para o Render
```
Na interface, o mesmo está nos botões **Ver diferenças**, **Atualizar do Render** e **Enviar ao Render**.

> ⚠️ **`push` SUBSTITUI todas as variáveis do serviço** no Render pelas do cofre. Variáveis que existirem só no Render serão **removidas**. Por isso o Ferrolho sempre mostra o destino e o diff e pede confirmação (`--yes` pula a pergunta na CLI). Rode `diff` antes.

Outros comandos: `ferrolho render keys` (lista rótulos) e `ferrolho render key-rm ROTULO`.

## Touch ID (macOS)
```bash
ferrolho touchid on       # confirma a senha mestra uma vez e a guarda no Keychain
ferrolho touchid status
ferrolho touchid off      # apaga do Keychain
```
Depois de ativado, a CLI e a interface web destravam com **Touch ID** (ou a senha de login do Mac), e a senha mestra continua valendo sempre.

**Compromisso de segurança:** é mais prático, porém menos seguro que digitar a senha — quem usar seu Mac desbloqueado e passar na biometria abre o cofre. Se o *arquivo* do cofre vazar sozinho, ele continua protegido pela senha mestra.

O Ferrolho não é assinado pela Apple, então, **depois de recompilar**, o macOS pode pedir a senha de login e um "Permitir" ao acessar o Keychain. Clique em **Always Allow**.

## Onde ficam os dados, backup e restauração
- **Arquivo do cofre:** `~/.ferrolho/vault.db` (permissão `0600`). Mude com `--vault CAMINHO` ou com a variável `FERROLHO_VAULT`. Você pode ter **vários cofres** apontando para arquivos diferentes.
- **Backup:** `ferrolho backup ~/backup-ferrolho.db`, ou simplesmente copie o arquivo — ele já está criptografado. Guarde cópias em mais de um lugar.
- **Restaurar:** copie o arquivo de volta para o caminho do cofre. Você precisará da senha mestra daquele cofre.
- **Trocar a senha mestra:** `ferrolho passwd`.
- **Esqueceu a senha?** Não há recuperação. Sem a senha, os dados são irrecuperáveis (é assim que o cofre protege você).
- **Não envie o `vault.db` nem backups para repositórios** — o `.gitignore` do projeto já os ignora.

## Segurança
Resumo (detalhes e limites em [SECURITY.md](SECURITY.md)):
- Senha mestra → **Argon2id** (3 passes, 256 MiB, 4 threads, salt de 32 bytes) → chave que protege uma chave de dados aleatória de 256 bits → **XChaCha20-Poly1305** cifra todo o conteúdo. Adulteração é detectada.
- Servidor local só em `127.0.0.1`, com proteção contra CSRF, *DNS rebinding* e XSS (CSP estrita, sem recursos externos); sessão com cookie `HttpOnly` + `SameSite=Strict`; trava por inatividade; atraso crescente após senhas erradas.
- **Senha mestra forte obrigatória:** mínimo de 12 caracteres; recusa senhas repetidas, sequências e senhas comuns. Prefira uma frase longa.
- **Trava sozinho** quando a tela do Mac é bloqueada, o Mac entra em repouso ou fica 10 min parado.
- **Confirmação antes de ver valores:** mesmo com o cofre aberto, mostrar, copiar ou exportar valores pede a senha mestra (ou Touch ID) de novo após 5 minutos (`ferrolho ui --reauth 2m`; `0` desativa).
- Sem telemetria. A única conexão externa é com a API do Render, e só se você configurar uma key.
- **Limites:** não protege contra um computador já comprometido (malware com acesso à sua sessão enquanto o cofre está aberto) nem contra uma senha mestra fraca.

Encontrou uma vulnerabilidade? Veja como reportar em [SECURITY.md](SECURITY.md).

## Solução de problemas
| Sintoma | O que fazer |
|---|---|
| macOS pede a senha do Keychain depois do Touch ID | Normal após recompilar o binário (não assinado). Digite a senha de login e clique em **Always Allow**. |
| `não foi possível ler a senha (rode em um terminal interativo)` | A CLI precisa de um terminal para pedir a senha (ou Touch ID ativado). |
| Render responde `403 … projects.read` | A key não tem **Projects and environments → Read**. Edite a key no Render (engrenagem) ou crie outra, atualize no Ferrolho e rode o import de novo. |
| Render responde `401` | Key colada errada, com espaço, ou revogada. |
| "Nenhum serviço encontrado" | A key não tem **Services → Read** ou é de outro workspace. |
| A interface mostra "Cofre travado" | Travou por inatividade (10 min). Destrave de novo. |
| Porta ocupada | Use `ferrolho ui --port 0` (aleatória) ou outra porta. |
| Dois `ferrolho ui` abertos | Evite: cada um mantém uma cópia do cofre em memória e o último a gravar vence. |

## Desenvolvimento
```bash
go test ./...                 # testes
go vet ./...
go build -o ferrolho ./cmd/ferrolho
./ferrolho ui --static-dir internal/web/static   # edita HTML/CSS/JS e basta atualizar a página
```
Estrutura:
```
cmd/ferrolho/          CLI (ponto de entrada)
internal/vault/        criptografia, formato do arquivo, modelo de dados
internal/web/          servidor local + interface (static/: HTML, CSS, JS sem dependências)
internal/render/       cliente da API do Render
internal/renderimport/ organização/importação dos serviços do Render
internal/touchid/      Touch ID + Keychain (macOS; stub nas outras plataformas)
assets/                ícone do projeto
```
A interface é JavaScript puro, sem build nem CDN (a política de segurança do servidor proíbe scripts e estilos inline e recursos externos). Contribuições são bem-vindas: abra uma issue descrevendo a ideia antes de um PR grande.

## Licença
[Apache-2.0](LICENSE).
