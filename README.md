<p align="center"><img src="assets/icon-512.png" width="120" alt="Ferrolho"></p>

# Ferrolho

<p align="center">
<a href="https://github.com/lvdamaceno/ferrolho/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/lvdamaceno/ferrolho?label=release&color=6366f1"></a>
<a href="https://github.com/lvdamaceno/ferrolho/blob/main/LICENSE"><img alt="License" src="https://img.shields.io/github/license/lvdamaceno/ferrolho?color=22c55e"></a>
<a href="https://github.com/lvdamaceno/ferrolho/actions/workflows/windows-build.yml"><img alt="Build" src="https://img.shields.io/github/actions/workflow/status/lvdamaceno/ferrolho/windows-build.yml?label=build"></a>
<a href="https://github.com/lvdamaceno/ferrolho/releases"><img alt="Downloads" src="https://img.shields.io/github/downloads/lvdamaceno/ferrolho/total?label=downloads&color=0ea5e9"></a>
<a href="https://github.com/lvdamaceno/ferrolho/actions/workflows/govulncheck.yml"><img alt="govulncheck" src="https://img.shields.io/github/actions/workflow/status/lvdamaceno/ferrolho/govulncheck.yml?label=govulncheck"></a>
<a href="https://github.com/lvdamaceno/ferrolho/commits/main"><img alt="Last commit" src="https://img.shields.io/github/last-commit/lvdamaceno/ferrolho?color=64748b"></a>
<a href="https://socket.dev/npm/package/ferrolho"><img alt="Socket" src="https://badge.socket.dev/npm/package/ferrolho"></a>
<a href="https://github.com/sponsors/lvdamaceno"><img alt="Sponsors" src="https://img.shields.io/badge/sponsor-%E2%99%A5-db2777"></a>
</p>
<p align="center">
<a href="https://github.com/lvdamaceno/ferrolho/blob/main/go.mod"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/lvdamaceno/ferrolho?logo=go&logoColor=white&color=00ADD8"></a>
<a href="#"><img alt="Argon2id" src="https://img.shields.io/badge/KDF-Argon2id-4f46e5"></a>
<a href="#"><img alt="XChaCha20-Poly1305" src="https://img.shields.io/badge/cipher-XChaCha20--Poly1305-4f46e5"></a>
<a href="https://github.com/lvdamaceno/ferrolho/blob/main/go.mod"><img alt="Dependencies" src="https://img.shields.io/badge/deps-golang.org%2Fx%20only-0f766e"></a>
<a href="#"><img alt="Offline" src="https://img.shields.io/badge/100%25%20local%20%C2%B7%20offline-0f766e"></a>
<a href="#"><img alt="Telemetry" src="https://img.shields.io/badge/sem%20telemetria-0f766e"></a>
<a href="#"><img alt="Platforms" src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-334155"></a>
<a href="https://github.com/lvdamaceno/ferrolho/blob/main/SECURITY.md"><img alt="Security policy" src="https://img.shields.io/badge/pol%C3%ADtica%20de%20seguran%C3%A7a-SECURITY.md-b91c1c"></a>
</p>
<p align="center">
<a href="https://github.com/lvdamaceno/ferrolho/releases/latest"><img alt="Download" src="https://img.shields.io/badge/baixar-app%20%2B%20CLI-6366f1?style=for-the-badge&logo=github&logoColor=white"></a>
<a href="https://www.npmjs.com/package/ferrolho"><img alt="npm" src="https://img.shields.io/npm/v/ferrolho?style=for-the-badge&logo=npm&logoColor=white&label=npm&color=cb3837"></a>
<a href="#instalação"><img alt="Homebrew" src="https://img.shields.io/badge/brew-tap-fbb040?style=for-the-badge&logo=homebrew&logoColor=white"></a>
<a href="#instalação"><img alt="Scoop" src="https://img.shields.io/badge/scoop-bucket-4f46e5?style=for-the-badge"></a>
<a href="#instalação"><img alt="Go install" src="https://img.shields.io/badge/go%20install-ferrolho-00ADD8?style=for-the-badge&logo=go&logoColor=white"></a>
<a href="#instalação"><img alt="Nix" src="https://img.shields.io/badge/nix%20run-ferrolho-5277C3?style=for-the-badge&logo=nixos&logoColor=white"></a>
</p>
<p align="center"><a href="https://lvdamaceno.github.io/ferrolho/">🌐 Site</a> · <a href="https://lvdamaceno.github.io/ferrolho/guide.html">📖 Guias</a> · <a href="https://lvdamaceno.github.io/ferrolho/guide.html#cli">⌨️ Instalar pelo terminal</a> · <a href="https://lvdamaceno.github.io/ferrolho/share.html">🔁 Troca segura</a> · <a href="https://github.com/lvdamaceno/ferrolho/blob/main/CHANGELOG.md">📝 Changelog</a></p>

**Cofre local, criptografado e open source para variáveis de ambiente, chaves e segredos.**
O cofre fica **no seu computador**. Você pode criá-lo, desbloqueá-lo e usá-lo offline pela interface no navegador ou pela linha de comando. Feito para gerenciar as variáveis de vários serviços de hospedagem ([Render](https://render.com), Vercel, Netlify, Heroku, Railway e mais) sem planilhas, `.env` espalhados ou mensagens com senhas — e também como gerenciador de senhas completo (logins, cartões, chaves SSH, códigos de 2 etapas).

> 🇬🇧 English version: [README.en.md](README.en.md)
>
> ♥ **Curtiu o Ferrolho? Ajude a mantê-lo crescendo:** [apoie no GitHub Sponsors](https://github.com/sponsors/lvdamaceno)
>
> 🌐 **Site:** https://lvdamaceno.github.io/ferrolho/ · 📖 **Guias online:** https://lvdamaceno.github.io/ferrolho/guide.html

<p align="center"><img src="docs/screenshots/pt-home.jpg" alt="Tela inicial do Ferrolho com projetos em cards" width="860"></p>

<p align="center">
<img src="docs/screenshots/pt-project.jpg" alt="Variáveis de um ambiente" width="420">
<img src="docs/screenshots/pt-secrets.jpg" alt="Segredos com tipos, etiquetas e 2 etapas" width="420">
</p>

---

## Índice
- [Para quem é](#para-quem-é)
- [Recursos](#recursos)
- [Instalação](#instalação)
- [Primeiros passos](#primeiros-passos)
- [Guia da interface (com imagens)](#guia-da-interface-com-imagens)
- [Senhas, Wi-Fi e cartões](#senhas-wi-fi-e-cartões)
- [Extensão do navegador](#extensão-do-navegador)
- [Usar no celular](#usar-no-celular)
- [Guia da linha de comando](#guia-da-linha-de-comando)
- [Guia passo a passo do CLI](#guia-passo-a-passo-do-cli)
- [Integração com o Render](#integração-com-o-render)
- [Conectores de hospedagem](#conectores-de-hospedagem)
- [Enviar e receber segredos com segurança](#enviar-e-receber-segredos-com-segurança)
- [Touch ID (macOS)](#touch-id-macos)
- [Onde ficam os dados, backup e restauração](#onde-ficam-os-dados-backup-e-restauração)
- [Organização e segurança avançada](#organização-e-segurança-avançada)
- [Segurança](#segurança)
- [Solução de problemas](#solução-de-problemas)
- [Desenvolvimento](#desenvolvimento)
- [Licença](#licença)

## Por que o Ferrolho existe
O Ferrolho foi criado para quem está cansado de entregar seus dados para sistemas de terceiros e de pagar mensalidade só para guardar as próprias senhas e variáveis de ambiente. Aqui tudo fica num arquivo criptografado no **seu** computador, é **gratuito**, não pede **conta** nem internet, e o arquivo é seu para levar para onde quiser. Se você se identifica, ele foi feito para você.

## Para quem é
- **Quem não é da área de TI:** abra a interface, crie uma senha mestra e use como um gerenciador de senhas organizado por projetos. Não precisa de terminal além de um comando para abrir.
- **Quem é da área de TI:** CLI completa e scriptável (`get`, `set`, `run`, `export --json`…), injeção de variáveis em processos sem gravar em disco, sincronização com o Render (diff/pull/push) e log de auditoria.

## Recursos
- 🔐 **Criptografia forte:** Argon2id + XChaCha20-Poly1305. Até os *nomes* de projetos e variáveis ficam cifrados no arquivo.
- 🏠 **Armazenamento local:** dispensa conta. A interface escuta em `127.0.0.1`. Os recursos online opcionais incluem conectores de hospedagem, consulta de vazamentos e checagem de versão.
- 🗂 **Projetos em cards:** tela inicial com um card por projeto, agrupados por workspace; dentro de cada projeto, abas por ambiente/serviço e "Segredos e notas".
- 🕘 **Histórico de versões** de cada valor, com restaurar.
- 🔎 **Busca global** com `⌘K` / `Ctrl+K`.
- ☁️ **Conectores de hospedagem (você escolhe quais ativar):** Render, Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io e GitHub Actions. Importar tudo com um clique, comparar (diff), trazer (pull) e enviar (push) variáveis.
- 🗝 **Senhas de apps e sites:** aba **Senhas** na tela inicial, separada dos projetos, com cartões por categoria (E-mail, Redes sociais, Ferramentas internas, Bancos e as que você criar), ícones das marcas (offline), usuário e site visíveis, copiar senha e **código 2FA** e abrir o site com um clique, e um aviso de saúde das senhas (fracas, repetidas, antigas).
- 📶 **Wi-Fi, cartões e notas junto das senhas:** sub-abas **Wi-Fi** (com **QR Code** gerado no seu computador para visitantes conectarem), **Cartões** e **Notas e documentos** (notas seguras, documentos, chaves SSH, licenças).
- 🧩 **Extensão para o navegador** (Chrome, Edge e Brave): preenche usuário e senha, preenche/copia o código 2FA e salva logins novos. Fala só com o app no seu computador e oferece logins com base no site salvo. Veja [Extensão do navegador](#extensão-do-navegador).
- 🔑 **Tipos de item:** login, cartão, identidade, chave SSH, licença e nota segura, com campos próprios, **etiquetas**, **favoritos**, **anexos** e **código de 2 etapas (TOTP)**.
- 🩺 **Saúde do cofre:** senhas fracas, repetidas, antigas e expirando; verificação de vazamentos (Have I Been Pwned) só quando você pedir; lembretes de troca.
- 📥 **Importar de outros gerenciadores:** Bitwarden, 1Password, Chrome/Edge/Brave, LastPass e KeePass, direto para a aba Senhas, escolhendo a categoria.
- 🗄 **Mais de um cofre, com segurança:** separe trabalho e vida pessoal em cofres independentes, cada um com **senha mestra e backups próprios** (o nome do cofre aberto fica sempre visível). Para **entregar um cofre a outra pessoa** (ex.: ao sair da empresa), o assistente gera uma **cópia com senha nova**, sem histórico, auditoria nem tokens, e sem tocar nos seus outros cofres. Veja [Cofres separados e entrega de cofre](#cofres-separados-e-entrega-de-cofre).
- 🗑 **Lixeira** (30 dias) e **backups automáticos** com verificação.
- 🛡 **Segurança avançada:** senha mestra forte obrigatória, **arquivo-chave** (segundo fator), **chave de recuperação** divisível entre pessoas (Shamir), pedido de senha antes de mostrar valores, detecção de bloqueio de tela no macOS compilado com cgo, limpeza configurável da área de transferência.
- 📨 **Enviar e receber segredos criptografados** (para trocar com a equipe sem usar WhatsApp aberto).
- 👆 **Entrar sem digitar a senha (opcional):** Touch ID no macOS, **Windows Hello** (digital, rosto ou PIN) no Windows e **chave de segurança/passkey FIDO2** (YubiKey 5 e similares) no Chrome, Edge e Brave. A senha mestra continua sempre funcionando.
- 📖 **Guia dentro do app** (interface com imagens e linha de comando).
- 🧾 **Auditoria:** registro de leituras e alterações (nunca grava os valores).
- 🌗 Tema claro/escuro e interface em **português e inglês**.
- 🖥 **App de desktop** para macOS, Windows e Linux (duplo clique), além do CLI.
- 📦 **Um único binário**, sem dependências de execução.

## Instalação

### Programa pronto (sem compilar)
**Baixe direto:** [macOS](https://github.com/lvdamaceno/ferrolho/releases/latest/download/Ferrolho-macos.zip) · [Windows](https://github.com/lvdamaceno/ferrolho/releases/latest/download/ferrolho-windows-amd64.zip) · [Linux](https://github.com/lvdamaceno/ferrolho/releases/latest/download/ferrolho-linux-amd64.tar.gz) (todas as versões em [Releases](https://github.com/lvdamaceno/ferrolho/releases)). Ou gere os pacotes com `./scripts/package.sh <versão>` (saem em `dist/`):
- **macOS:** `Ferrolho-macos.zip` → arraste `Ferrolho.app` para *Aplicativos* e abra com duplo clique (universal: Apple Silicon e Intel). O app ainda não é assinado: se o macOS bloquear, vá em *Ajustes do Sistema → Privacidade e Segurança → Abrir mesmo assim* (veja a issue #1). **Para evitar esse aviso, instale pelo terminal** (abaixo).
- **Windows:** `ferrolho-windows-amd64.zip` (ou `arm64`) → `Ferrolho.exe` abre com duplo clique, sem terminal. Se o SmartScreen avisar: *Mais informações → Executar assim mesmo*.
- **Linux:** `ferrolho-linux-amd64.tar.gz` (ou `arm64`) → `./install.sh` instala em `~/.local/bin` e cria o atalho no menu.

**Pelo terminal** (instala a linha de comando; depois `ferrolho ui` abre a interface no navegador):

| Canal | Comando |
|---|---|
| macOS / Linux | `curl -fsSL https://lvdamaceno.github.io/ferrolho/install.sh \| sh` |
| Windows | `irm https://lvdamaceno.github.io/ferrolho/install.ps1 \| iex` |
| Homebrew | `brew tap lvdamaceno/ferrolho https://github.com/lvdamaceno/ferrolho && brew trust lvdamaceno/ferrolho && brew install ferrolho` |
| npm | `npx ferrolho ui` ou `npm i -g ferrolho` |
| Go | `go install github.com/lvdamaceno/ferrolho/cmd/ferrolho@latest` |
| Scoop | `scoop bucket add ferrolho https://github.com/lvdamaceno/ferrolho && scoop install ferrolho` |
| Nix | `nix run github:lvdamaceno/ferrolho -- ui` |

Os manifestos ficam em `Formula/`, `bucket/`, `flake.nix` e `packaging/` (winget, AUR, npm, .deb/.rpm); veja `packaging/README.md`.

O app abre a interface no navegador e reaproveita a instância já aberta. Fechar a aba do navegador **não** encerra o app: no macOS ele fica com um ícone no Dock e, no Windows, na bandeja do sistema (clique nele para voltar à interface). Para encerrar: *Menu ≡ → Sair do Ferrolho*, ou Dock → Sair (Mac) / bandeja → Sair (Windows) / `Cmd+Q` no Mac (também fecha sozinho após 2 h sem uso). **O CLI continua existindo:** todos os pacotes trazem o `ferrolho` (no Windows, em `cli/`), e `ferrolho app` faz o mesmo que o duplo clique. Touch ID só no macOS.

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

## Guia da interface (com imagens)

O mesmo guia está dentro do app, no botão **Guia** da barra superior (aba *Interface*).

### 1. Primeiro acesso: criar e abrir o cofre

Ao abrir o Ferrolho pela primeira vez, você cria o cofre. A **senha mestra** protege tudo e **não pode ser recuperada** se for esquecida (a menos que você crie uma chave de recuperação, veja a seção 10). Prefira uma **frase longa**: o medidor mostra a força e o Ferrolho **recusa senhas fracas**.

<p align="center"><img src="docs/screenshots/pt-setup.jpg" alt="Tela de criação do cofre" width="820"></p>

Marque **Exigir arquivo-chave** se quiser um segundo fator: além da senha, o cofre só abre com um arquivo que o Ferrolho gera e baixa para você. Guarde esse arquivo em outro lugar.

Nas próximas vezes aparece a tela de entrada. Digite a senha (e escolha o arquivo-chave, se houver) ou use o **Touch ID** no Mac. Se você tiver mais de um cofre, escolha qual abrir no seletor. **Esqueci a senha** leva à recuperação por chave.

<p align="center"><img src="docs/screenshots/pt-unlock.jpg" alt="Tela de entrada com arquivo-chave e Touch ID" width="820"></p>

> 💡 O cofre **trava sozinho** após 10 minutos sem uso, e também quando a tela do Mac bloqueia ou o computador dorme.

### 2. Tela inicial: seus projetos em cards

Cada **projeto** é um card, com a quantidade de ambientes, variáveis e segredos, e um selo verde quando há ambientes **conectados a uma hospedagem**. Os projetos que vêm do Render ou de conectores ficam agrupados por **workspace**.

<p align="center"><img src="docs/screenshots/pt-home.jpg" alt="Tela inicial com projetos em cards" width="820"></p>

No topo: **Novo projeto** cria um projeto vazio, e **Importar** traz os serviços de todos os conectores ativos (veja a seção 6). A barra superior, sempre visível, leva a **Conectores, Enviar, Auditoria, Gerador, Guia, Configurações** e **Travar**. A busca filtra os cards; para buscar dentro de tudo, use **⌘K**.

### 3. Dentro de um projeto

Clique num card. Os **ambientes** (ou serviços) e **Segredos e notas** são **abas**; **Novo ambiente** fica à direita das abas. A trilha no topo (*Projetos › Workspace › Projeto*) volta ao início.

<p align="center"><img src="docs/screenshots/pt-project.jpg" alt="Listagem de variáveis de um ambiente com painel de detalhes" width="820"></p>

Cada linha mostra o **nome**, o **valor oculto** e quando foi alterado. O 👁 mostra ou oculta o valor, e o ícone de copiar copia (a interface aberta tenta limpar a área de transferência após o prazo definido em Configurações). **Filtrar** procura pelo nome. **Nova variável** abre o editor, com o botão *Gerar* para criar um valor forte; valores de várias linhas são aceitos.

O menu **⋯** do ambiente tem: ligar a uma hospedagem, importar `.env`, exportar `.env` e excluir. Quando o ambiente está ligado a uma hospedagem, aparecem **Ver diferenças**, **Atualizar da hospedagem** e **Enviar à hospedagem**.

### 4. Painel de detalhes e histórico

Clicar numa linha abre o painel à direita: o valor (mostrar/copiar), o **tipo**, as datas e o número de versões. Depois de mostrar o valor aparece o **Histórico**, onde cada versão antiga pode ser vista, copiada ou **restaurada**. O ✏️ edita e a lixeira apaga (o item vai para a Lixeira por 30 dias).

> 💡 Mostrar um valor sensível pode pedir a sua senha de novo, mesmo com o cofre aberto. É uma proteção contra quem se sentar ao computador desbloqueado.

### 5. Segredos e notas: tipos, etiquetas, 2 etapas e anexos

Em **Segredos e notas** fica tudo que não é variável de ambiente. Cada item tem um **tipo**: Login, Cartão, Identidade, Chave SSH, Licença ou Nota segura. Cada tipo já traz campos prontos (usuário, URL, validade…), e você pode criar os seus, inclusive **campos ocultos**.

<p align="center"><img src="docs/screenshots/pt-secrets.jpg" alt="Segredos com tipos, favoritos, etiquetas, campos e código de 2 etapas" width="820"></p>

⭐ **Favoritos** ficam no topo da lista. **Etiquetas** (ex.: *finanças*, *infra*) ajudam a filtrar; o campo Filtrar também procura por etiqueta e tipo. Um **!** laranja avisa que o item pede troca ou está para vencer.

Para editar tudo isso, clique em **Detalhes** no painel:

<p align="center"><img src="docs/screenshots/pt-edit.jpg" alt="Editor de detalhes do item" width="820"></p>

Aqui você escolhe o **tipo**, as **etiquetas**, marca como **favorito**, edita os **campos**, cola a chave do app autenticador em **TOTP** (o código de 6 dígitos aparece no painel, com contagem regressiva), define **Lembrar de trocar a cada N dias** e uma data de **expiração**. Os **anexos** (até 5 arquivos de 1 MiB por item) são adicionados no painel de detalhes.

### 6. Conectores de hospedagem e importação

Em **Conectores** você escolhe quais plataformas o Ferrolho pode acessar: Render, Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io e GitHub Actions. Um conector **desligado nunca conecta**. Para ligar um, abra o card, crie o token na plataforma (o botão leva até lá) e cole no Ferrolho; o token fica **dentro do cofre**, criptografado.

<p align="center"><img src="docs/screenshots/pt-conn.jpg" alt="Tela de conectores" width="820"></p>

Com a conta adicionada, você **lista os serviços** e **importa tudo** (menos Fly.io e GitHub Actions, que só aceitam envio). Para ligar um ambiente a um serviço, use o menu **⋯** do ambiente. Depois é sempre o mesmo ciclo: **Ver diferenças** (só nomes de chaves), **Atualizar** (traz para o cofre) e **Enviar** (leva ao serviço; nos conectores novos só adiciona e altera, no Render substitui tudo).

O botão **Importar** da tela inicial faz a importação de uma vez em todos os conectores ativos:

<p align="center"><img src="docs/screenshots/pt-import.jpg" alt="Importar dos conectores ativos" width="820"></p>

Há também a importação de **outros gerenciadores** (Bitwarden, 1Password, Chrome/Edge/Brave, LastPass, KeePass) em **Menu ≡ → Importar de outro gerenciador**: escolha o formato (ou deixe detectar), cole ou escolha o arquivo e informe o projeto para itens sem pasta. Duplicados são ignorados. Apague o arquivo exportado depois: ele tem senhas em texto puro.

### 7. Enviar e receber segredos com segurança

Para trocar um segredo sem expô-lo no WhatsApp ou e-mail, clique em **Enviar** na barra superior. O segredo viaja **criptografado dentro de um arquivo** que só o destinatário consegue abrir.

<p align="center"><img src="docs/screenshots/pt-share.jpg" alt="Enviar e receber segredos" width="820"></p>

**Para receber:** copie o seu **endereço** (`ferrolho1…`, pode ir por WhatsApp) e mande a quem vai enviar. Quando chegar o arquivo, cole o conteúdo (ou escolha o arquivo), informe o projeto e clique em Receber.

**Para enviar:** cole o endereço do destinatário, dê um nome e o valor, e baixe ou copie o arquivo criptografado. Não precisa nem de cofre para enviar, e é possível acrescentar uma nota.

### 8. Saúde do cofre e lembretes

Em **Menu ≡ → Saúde do cofre** o Ferrolho lista, **sem mostrar valores**, as senhas **fracas**, as **repetidas** em vários itens, as **antigas** (sem troca há muito tempo) e os itens **expirando**. Clicar num item leva até ele.

<p align="center"><img src="docs/screenshots/pt-health.jpg" alt="Relatório de saúde do cofre" width="820"></p>

**Verificar vazamentos** consulta o serviço Have I Been Pwned. Só os 5 primeiros caracteres do hash de cada senha saem do computador, e a verificação só roda quando você clica. Ela testa os itens do tipo **Login**.

### 9. Lixeira e backups

Tudo que você apaga vai para a **Lixeira** e fica 30 dias. Em **Menu ≡ → Lixeira** dá para **restaurar**, apagar definitivamente ou esvaziar.

<p align="center"><img src="docs/screenshots/pt-trash.jpg" alt="Lixeira" width="820"></p>

Os **backups automáticos** são cópias criptografadas do cofre, em `~/.ferrolho/backups`, com rotação (por padrão a cada 24 h, mantendo as 10 últimas; ajustável). **Fazer backup agora** cria um na hora e **Verificar** prova que um backup abre com a senha, sem alterar nada.

<p align="center"><img src="docs/screenshots/pt-backups.jpg" alt="Backups" width="820"></p>

### 10. Configurações, segurança e vários cofres

<p align="center"><img src="docs/screenshots/pt-settings.jpg" alt="Tela de configurações" width="820"></p>

**Aparência:** tema (automático, claro, escuro) e idioma (português/inglês). **Área de transferência:** após quantos segundos limpar o que você copiou (10, 30, 60 ou nunca).

**Cofres:** alterne entre cofres (arquivos `.db` em `~/.ferrolho/`) ou crie um novo informando o nome.

**Segurança:** ative ou desative o **arquivo-chave** (segundo fator) e gerencie a **chave de recuperação**: uma chave longa (`FRK1-…`) mostrada **uma única vez** para você imprimir e guardar longe do computador. Se perder a senha ou o arquivo-chave, ela reabre o cofre (*Esqueci a senha* na tela de entrada). Ela também pode ser **dividida entre pessoas de confiança**: de N partes, quaisquer K recuperam o cofre.

> 💡 Sem a senha, sem o arquivo-chave e sem a chave de recuperação, ninguém abre o cofre, nem nós. Guarde pelo menos uma das alternativas com cuidado.

### 11. Busca global, gerador e auditoria

**⌘K** (Mac) ou **Ctrl+K** abre a busca global: projetos, ambientes e nomes de variáveis. As setas navegam e Enter abre.

<p align="center"><img src="docs/screenshots/pt-palette.jpg" alt="Busca global" width="820"></p>

O **Gerador** cria senhas fortes (tamanho de 8 a 64, com ou sem símbolos) e copia com um clique.

<p align="center"><img src="docs/screenshots/pt-generator.jpg" alt="Gerador de senhas" width="820"></p>

A **Auditoria** mostra quem fez o quê e quando: leituras, alterações, importações e envios. **Nunca grava os valores.**

<p align="center"><img src="docs/screenshots/pt-audit.jpg" alt="Auditoria" width="820"></p>

## Senhas, Wi-Fi e cartões

A aba **Senhas** guarda a sua vida digital, separada dos projetos. Tudo fica cifrado no mesmo cofre.

<p align="center"><img src="docs/screenshots/pt-passwords.jpg" alt="Aba Senhas com categorias e ícones de marcas" width="820"></p>

- **Contas:** logins por categoria, com o ícone da marca (embutido no app, nada é baixado), usuário, site, código 2FA e favoritos. Um aviso no topo resume senhas fracas, repetidas e antigas e leva ao relatório completo.
- **Wi-Fi:** nome da rede (SSID), tipo de segurança e senha. O botão de QR Code mostra um código que o celular lê para conectar; ele é gerado no seu computador e não é salvo nem enviado.
- **Cartões** e **Notas e documentos:** cartão (titular, validade, CVV), notas seguras, documentos, chaves SSH e licenças.

<p align="center"><img src="docs/screenshots/pt-wifi.jpg" alt="Redes Wi-Fi salvas" width="820"></p>

**Importar:** menu ≡ → *Importar de outro gerenciador*. Escolha o formato (ou deixe em automático), cole ou envie o arquivo e use **Senhas** como destino para tudo cair na aba Senhas, com a categoria que você escolher.

**Entregar só uma parte:** menu ≡ → *Entregar cofre* permite entregar o cofre inteiro, **só um projeto** ou **só as senhas de uma categoria**. Quando você escolhe uma parte, o resto do cofre, a lixeira, a auditoria e os conectores não saem.

<p align="center"><img src="docs/screenshots/pt-handover.jpg" alt="Entregar cofre" width="820"></p>

## Extensão do navegador

A extensão preenche usuário e senha nos sites usando o Ferrolho que está aberto no seu computador. Funciona no **Chrome, Edge e Brave** e, em teste, no **Firefox**. Por enquanto a instalação é manual (não passa por loja de extensões). O **Safari** ainda não tem versão pronta.

**Instalar**
1. Baixe `ferrolho-extension.zip` na [página de versões](https://github.com/lvdamaceno/ferrolho/releases/latest) e descompacte.
2. Abra `chrome://extensions` (ou `edge://extensions`, `brave://extensions`) e ligue o **Modo do desenvolvedor**.
3. Clique em **Carregar sem compactação** e escolha a pasta descompactada.

**Firefox (em teste):** baixe `ferrolho-extension-firefox.zip` e descompacte. Abra `about:debugging#/runtime/this-firefox`, clique em **Carregar extensão temporária** e escolha o arquivo `manifest.json`. Como o pacote ainda não é assinado pela Mozilla, o Firefox remove a extensão ao fechar e você precisa carregá-la de novo (e parear de novo). Requer Firefox 115 ou mais novo.

**Parear** (uma vez)
1. No Ferrolho, abra o menu ≡ → **Extensão do navegador** → **Gerar código de pareamento**.
2. Clique no ícone do Ferrolho no navegador e digite o código. Ele vale 2 minutos e funciona uma única vez.

<p align="center"><img src="docs/screenshots/pt-extension.jpg" alt="Pareamento da extensão" width="820"></p>

**Usar:** abra a página de login, clique no ícone e em **Preencher**. Para sites com 2 etapas, o botão **2FA** preenche o código (ou o copia). Para salvar um login novo, digite no site, abra a extensão e clique em **Salvar login desta página**; se já existir o mesmo usuário com outra senha, ela pergunta antes de atualizar. O app precisa estar aberto e o cofre destravado.

**Como ela protege você**
- Só conversa com `127.0.0.1:47821` (o app); não tem acesso à internet por conta própria e não usa servidores.
- O pareamento usa um código de uso único (5 tentativas, 2 minutos). O app guarda só o hash do token, preso à identidade da extensão, e você pode remover extensões pareadas no mesmo menu.
- Um domínio salvo pode corresponder também aos seus subdomínios. Confira o endereço antes de preencher. A extensão preenche a página principal por HTTPS e também aceita HTTP em `localhost` e `127.0.0.1`.
- Cada uso aparece na auditoria (sem mostrar valores).

## Usar no celular

O cofre continua no seu computador; o celular só abre a interface enquanto o Ferrolho estiver aberto e o computador ligado. Nada do cofre fica guardado no celular. Há dois caminhos, ambos desligados por padrão.

### Na mesma rede Wi-Fi (sem programas de terceiros)

**Pelo app:** *Menu ≡ → Usar no celular → Ligar acesso pelo celular*. A tela mostra o endereço (com um QR para abri-lo no celular sem digitar), a impressão digital do certificado e um **QR de pareamento**: escaneie com a câmera do celular e o código já vem preenchido. Também lista os aparelhos pareados e permite removê-los. **Pelo terminal:** `ferrolho ui --lan`, que mostra os mesmos dados e um código de 8 números.

```bash
ferrolho ui --lan
```

O Ferrolho passa a escutar também nos endereços privados do computador (porta 47822), **só com HTTPS**, e mostra no terminal os endereços, a impressão digital do certificado e um **código de pareamento**. No celular:

1. Abra o endereço mostrado (`https://NOME.local:47822/lan.html`). O navegador vai avisar que o certificado não é confiável: é esperado, continue só para baixar o certificado.
2. Baixe `ferrolho.crt`. No **iPhone**: *Ajustes → Perfil baixado → Instalar*, e depois *Ajustes → Geral → Sobre → Ajustes de Confiança de Certificado → ativar* “Ferrolho (rede local)”. No **Android**: *Configurações → Segurança → Instalar certificado → Certificado de CA*. **Confira** que a impressão digital SHA-256 do certificado instalado é igual à do terminal.
3. Escaneie o **QR** do app (ou recarregue a página e digite o **código de 8 números**): vale 2 minutos, uso único, 5 tentativas (Enter no terminal gera outro). Dê um nome ao aparelho.
4. Entre com a senha mestra. No navegador, use *Adicionar à Tela de Início* para instalar como app (PWA).

Aparelhos pareados: no app, ou `ferrolho lan devices` e `ferrolho lan revoke ID` (vale na hora). Ao encerrar o Ferrolho (ou desligar o acesso), a escuta na rede acaba.

**Como isso protege você**
- Antes de parear, um aparelho só alcança a página de pareamento e o certificado; qualquer outra rota responde 403.
- O certificado é gerado no seu computador (chave em `~/.ferrolho/lan/key.pem`, permissão 0600) e vale **só** para o nome e os IPs deste computador (restrição de nomes). Se o nome ou a rede mudarem, ou em 1 ano, ele é refeito e o celular precisa confiar de novo.
- Depois de pareado, vale um **perfil restrito**: buscar, revelar com reautenticação, copiar e editar. **Bloqueados:** exportar, backups, entrega do cofre, extensão, biometria, recuperação, conectores e configurações de segurança. A troca segura funciona no celular.
- A senha mestra, o limite de tentativas, o bloqueio por inatividade e a reautenticação para revelar valores continuam valendo. Os cookies saem como `Secure` e `HttpOnly`.
- Qualquer aparelho do Wi-Fi alcança a tela de pareamento (não o conteúdo). Use só em redes que você controla, não em Wi-Fi público.
- Se o nome `.local` não abrir (comum no Android), o QR também pode usar o endereço IP; escolha na tela.

### Fora de casa (Tailscale, opcional)

Para acessar de fora da sua rede, sem abrir portas no roteador. O Ferrolho **não** abre portas na sua rede: ele continua escutando só em `127.0.0.1`, e o [Tailscale](https://tailscale.com) (gratuito para uso pessoal) faz a ponte por uma rede privada e cifrada, com HTTPS.

**Configurar (uma vez)**
1. Instale o Tailscale no computador e no celular e entre com a **mesma conta**. Ative a verificação em duas etapas no provedor de login (Google, Apple…), porque quem entrar nessa conta alcança o seu computador.
2. No [painel do Tailscale](https://login.tailscale.com/admin/dns), ative **MagicDNS** e **HTTPS Certificates** e anote o nome do computador (`NOME.tailnet.ts.net`, também visível em `tailscale status`).
3. Abra o Ferrolho dizendo qual nome aceitar e, de preferência, qual conta:
   ```bash
   FERROLHO_REMOTE_HOST=NOME.tailnet.ts.net FERROLHO_REMOTE_LOGIN=voce@exemplo.com ferrolho app
   ```
   (o app usa a porta 47821; com `ferrolho ui`, use `--port 47821`).
4. Publique na sua rede privada: `tailscale serve --bg 47821`.
5. No celular, abra `https://NOME.tailnet.ts.net`, entre com a senha mestra e, no navegador, use **Adicionar à Tela de Início** para instalar como app (PWA). Nada do cofre fica guardado no celular.

**Desligar:** `tailscale serve reset` (e abra o Ferrolho sem as variáveis).

**Limites de segurança**
- **Nunca use `tailscale funnel`:** ele publica na internet aberta. O Ferrolho recusa requisições do Funnel.
- Sem `FERROLHO_REMOTE_HOST`, nada muda: o acesso remoto vem desligado e o nome `.ts.net` é recusado.
- Pelo celular você usa o dia a dia (buscar, revelar com reautenticação, copiar, editar). **Ficam bloqueados:** exportar, backups, entregar o cofre, extensão do navegador, biometria, recuperação, conectores e configurações de segurança. A troca segura funciona no celular. Para isso, use o computador.
- A senha mestra, o limite de tentativas, o bloqueio por inatividade e a reautenticação para revelar valores continuam valendo. O cookie de sessão sai como `Secure`.
- Um celular perdido que continue logado no Tailscale alcança a tela de entrada do cofre (não o conteúdo). Remova-o no painel do Tailscale e troque a senha se suspeitar.
- O nome do computador no Tailscale aparece no certificado HTTPS, que é público (registro de transparência de certificados). Nenhum dado seu.

### Como fica no celular

A interface se adapta à tela do telefone (barra de topo em duas linhas, listas compactas, detalhe em tela cheia, janelas e menus que sobem de baixo). Pelo acesso restrito, o app esconde o que fica bloqueado (importar, backups, conectores etc.). Ao usar *Adicionar à tela de início*, o ícone é o do Ferrolho com um selo discreto de telefone. O certificado e os aparelhos pareados ficam ao lado do cofre e continuam valendo ao atualizar o Ferrolho.

### Novidades e atualização

Na primeira abertura de cada versão o app mostra o resumo do que mudou, e *Menu → Histórico de versões* lista todas (as notas vêm do [`CHANGELOG.md`](CHANGELOG.md)). Quando a etiqueta de versão indica uma versão nova, clicar nela baixa o pacote do seu sistema para a pasta Downloads e confere o hash SHA-256 com o da release; a instalação continua sendo sua.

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
| `share address` | Mostra o seu endereço de recebimento |
| `send --to ENDEREÇO [--name N] [--note T] [--out ARQ]` | Cria um arquivo criptografado para o dono do endereço (sem cofre) |
| `receive ARQUIVO PROJETO [--env AMB] [--name N]` | Abre um arquivo recebido e guarda no cofre |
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

## Guia passo a passo do CLI

Este guia explica a linha de comando do zero, com exemplos. Ele também está no app, no botão **Guia** da barra superior (aba *Linha de comando*).

### 1. Antes de começar

O Ferrolho tem duas formas de uso que mexem no **mesmo cofre**: a interface (`ferrolho ui` ou o app) e a linha de comando (CLI). Tudo que você guarda numa aparece na outra.

**Abrir o terminal:** no Mac, o app *Terminal*; no Windows, o *PowerShell*; no Linux, o terminal da sua distribuição. Os comandos abaixo são digitados lá e confirmados com Enter. Se o `ferrolho` não for encontrado, rode-o pela pasta onde ele está (`./ferrolho` no Mac/Linux, `.\ferrolho.exe` no Windows) ou veja *Usar de qualquer pasta* na instalação.

**A forma geral de um comando é:** `ferrolho COMANDO ARGUMENTOS`. Vários comandos usam um **ALVO**, que é `projeto/ambiente` (ex.: `meuapp/production`). Se você der só o projeto, o ambiente usado é `default`.

**Senha mestra:** é pedida no terminal para comandos que desbloqueiam o cofre (ou o Touch ID, se ativado). O que você digita não aparece na tela, e isso é normal. Por segurança, não existe variável de ambiente com a senha.

**Outro cofre:** use `--vault CAMINHO` antes do comando, ou a variável `FERROLHO_VAULT`. O cofre padrão fica em `~/.ferrolho/vault.db`.

```bash
ferrolho --vault ~/trabalho.db ls
```

### 2. Primeiros passos em 2 minutos

1. Crie o cofre (só na primeira vez). Ele pede e confirma a senha mestra:

```bash
ferrolho init
```

2. Guarde sua primeira variável. Sem o valor no comando, o Ferrolho pergunta sem mostrar na tela:

```bash
ferrolho set meuapp/production DATABASE_URL
```

3. Leia de volta e liste:

```bash
ferrolho get meuapp/production DATABASE_URL
ferrolho ls                      # projetos
ferrolho ls meuapp               # ambientes do projeto
ferrolho ls meuapp/production    # variáveis (valores ocultos)
```

4. Prefere a interface? `ferrolho ui` abre no navegador (ou use o app de duplo clique).

### 3. Variáveis do dia a dia

| Comando | O que faz |
|---|---|
| `set ALVO CHAVE [VALOR]` | Grava ou atualiza. Sem VALOR pergunta oculto; com `-` lê da entrada padrão |
| `get ALVO CHAVE` | Imprime o valor |
| `ls [ALVO\|PROJETO]` | Lista projetos, ambientes ou variáveis. `--show` mostra os valores; `--json` dá saída para scripts |
| `rm ALVO CHAVE` | Remove uma variável (vai para a lixeira) |
| `rmenv ALVO` | Remove um ambiente, ou o projeto inteiro se só PROJETO; pede confirmação |

```bash
ferrolho set loja/staging API_KEY            # pergunta o valor, sem mostrar
ferrolho ls loja/staging --show              # confere os valores
ferrolho rm loja/staging API_KEY
```

> 💡 Evite escrever o valor direto no comando (`ferrolho set ALVO CHAVE segredo`): ele fica salvo no histórico do terminal. Omita o valor ou use `-` com a entrada padrão.

### 4. Usar as variáveis nos seus programas

O **`run`** inicia um programa já com as variáveis do ambiente, **sem criar nenhum arquivo `.env` no disco**. É a forma mais segura de usar:

```bash
ferrolho run meuapp/production -- npm start
ferrolho run meuapp/production -- python manage.py migrate
```

Tudo depois do `--` é o comando a executar. Se você já tem um `.env`, importe-o uma vez e depois apague o arquivo:

```bash
ferrolho import meuapp/production .env
ferrolho export meuapp/production > .env        # gera .env (cuidado: texto puro)
ferrolho export meuapp/production --json        # JSON, bom para scripts
```

Em scripts, a entrada padrão evita expor o valor:

```bash
echo "$TOKEN" | ferrolho set meuapp/production API_TOKEN -
ferrolho export meuapp/production --json | jq 'keys'
```

> 💡 Os comandos precisam da senha mestra, então scripts totalmente automáticos (sem ninguém digitando) não são suportados de propósito: é isso que mantém o cofre seguro.

### 5. Segredos livres: tokens, chaves e notas

Para o que não é "variável de ambiente" (chaves SSH, certificados, tokens, notas de várias linhas), use `secret`, que é por **projeto**:

```bash
ferrolho secret set meuapp deploy-key - < ~/.ssh/id_ed25519   # lê de um arquivo
ferrolho secret get meuapp deploy-key
ferrolho secret ls meuapp
ferrolho secret rm meuapp deploy-key
```

Para itens com campos (login, cartão…), anexos e código de 2 etapas, use a interface. No CLI, o código de 2 etapas sai com `ferrolho totp PROJETO NOME`.

### 6. Gerar senhas e trocar a senha mestra

```bash
ferrolho gen                 # senha forte de 24 caracteres
ferrolho gen 32 --no-symbols   # 32 caracteres só com letras e números
ferrolho passwd                # troca a senha mestra
```

A nova senha mestra precisa ser forte (o Ferrolho recusa senhas fracas).

### 7. Render e conectores de hospedagem

Guarde o token da plataforma uma vez; ele fica **dentro do cofre**, criptografado:

```bash
ferrolho render key "Meu Workspace"      # cola a API key do Render
ferrolho render import-all                 # traz todos os serviços (não altera o Render)
ferrolho render import-all --on-conflict update   # variável que já existe com outro valor: keep (padrão) | update; num terminal, pergunta
```

```bash
ferrolho connector list                  # Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io, GitHub Actions
ferrolho connector token vercel "Minha conta"
ferrolho connector services vercel
ferrolho connector link meuapp/production vercel meu-site
```

Depois de ligar um ambiente a um serviço, o ciclo é sempre o mesmo: **compare**, **traga** ou **envie**:

```bash
ferrolho render diff meuapp/production     # só nomes de chaves, nunca valores
ferrolho render pull meuapp/production     # Render → cofre
ferrolho render push meuapp/production     # cofre → Render (SUBSTITUI as variáveis do serviço)
ferrolho connector push meuapp/production  # só adiciona e altera, nunca apaga
```

> 💡 Sempre rode `diff` antes de `push`. No Render o `push` substitui tudo o que existe lá; nos outros conectores só adiciona e altera.

### 8. Enviar e receber segredos com segurança

Para pedir ou mandar um segredo sem expô-lo no WhatsApp ou e-mail, ele vai **criptografado dentro de um arquivo**, que só o destinatário consegue abrir:

**Quem vai receber** mostra o próprio endereço e o envia (o endereço é público e pode ir por WhatsApp):

```bash
ferrolho share address        # imprime algo como ferrolho1abc…
```

**Quem vai enviar** cria o arquivo para aquele endereço (nem precisa de cofre) e manda o arquivo:

```bash
ferrolho send --to ferrolho1abc… --name SENHA_BANCO --note "para a Ana" --out segredo.ferrolho
```

**Quem recebeu** abre o arquivo e já guarda no cofre:

```bash
ferrolho receive segredo.ferrolho meuapp --name SENHA_BANCO
```

### 9. Segurança extra

| Comando | O que faz |
|---|---|
| `keyfile new ARQ \| enable ARQ \| disable` | Arquivo-chave: segundo fator além da senha. Depois use `--keyfile ARQ` (ou `FERROLHO_KEYFILE`) nos comandos |
| `recovery create \| remove` | Chave de recuperação para imprimir e guardar fora do computador |
| `recovery split N K` | Divide a chave (pedida sem eco) em N partes; quaisquer K recuperam o cofre |
| `recover \| recovery-combine` | Recupera o acesso (com a chave ou com K partes) e define nova senha |
| `touchid on\|off\|status` | Destravar com Touch ID (macOS) |
| `trash list\|restore ID\|purge ID\|empty` | Lixeira: itens apagados ficam 30 dias |
| `health` | Senhas fracas, repetidas, antigas e prestes a vencer (sem mostrar valores) |
| `audit` | Histórico de ações (nunca grava valores) |

> 💡 Guarde a chave de recuperação longe do computador. Sem a senha, sem o arquivo-chave e sem a chave de recuperação, ninguém consegue abrir o cofre, nem nós.

### 10. Backups e importação de outros gerenciadores

```bash
ferrolho backup ~/Dropbox/cofre.bak          # cópia (já criptografada) para onde quiser
ferrolho backup now                         # backup em ~/.ferrolho/backups
ferrolho backup list
ferrolho backup verify ~/Dropbox/cofre.bak  # prova que abre com a senha
```

```bash
ferrolho import-from bitwarden.json --project Importados
ferrolho import-from --format csv senhas.csv
ferrolho import-from senhas.csv --dry-run                  # só mostra novos, iguais e conflitos
ferrolho import-from senhas.csv --on-duplicate update      # keep (mantém as duas) | skip | update
# sem --on-duplicate, num terminal, o Ferrolho pergunta a cada senha diferente: atualizar, manter as duas ou pular (a senha antiga vai para o histórico)
```

> 💡 Depois de importar, apague o arquivo exportado: ele contém as senhas em texto puro.

### 11. Problemas comuns

| Comando | O que faz |
|---|---|
| `command not found: ferrolho` | O programa não está no PATH. Rode pela pasta dele (`./ferrolho`) ou copie para uma pasta do PATH |
| `senha incorreta` | Digite com calma (não aparece na tela). Muitas tentativas seguidas ativam uma espera |
| `pede arquivo-chave` | O cofre exige o segundo fator: `ferrolho --keyfile ARQ comando` |
| `cofre não encontrado` | Rode `ferrolho init`, ou aponte o cofre certo com `--vault` |
| `apaguei sem querer` | `ferrolho trash list` e `ferrolho trash restore ID` (30 dias) |

Para ver todos os comandos a qualquer momento: `ferrolho help`.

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

## Conectores de hospedagem
Além do Render, o Ferrolho conecta a outras plataformas. **Você escolhe quais ativar**: um conector desligado nunca faz conexão de rede. Abra **Conectores** na barra lateral (ou use `ferrolho connector list`).

| Conector | Importar (ler) | Enviar (push) | Observações |
|---|---|---|---|
| Render | ✔ | ✔ (substitui tudo, com diff) | workspaces e projetos |
| Vercel | ✔ | ✔ | production e preview; variáveis *sensitive* não podem ser lidas |
| Netlify | ✔ | ✔ | por site; secretas não podem ser lidas |
| Heroku | ✔ | ✔ | config vars |
| Railway | ✔ | ✔ | por projeto, ambiente e serviço |
| DigitalOcean App Platform | ✔ | ✔ | app e componentes; SECRET não pode ser lida; enviar dispara deploy |
| Cloudflare Pages | ✔ | ✔ | production e preview (Workers não) |
| Fly.io | ✘ | ✔ | a Fly nunca devolve secrets |
| GitHub Actions | ✘ | ✔ | secrets são enviados já criptografados (libsodium) |

**Como usar (interface):** Conectores → *Configurar* → abra o link para criar o token, cole-o (com um rótulo, ex.: "Empresa") → **Importar todos**. Cada conta/time pode ter seu próprio token. Para sincronizar um ambiente existente: menu **⋯ → Ligar a serviço**, depois **Ver diferenças / Atualizar / Enviar**.

**Como usar (CLI):**
```bash
ferrolho connector token vercel Empresa      # guarda o token (oculto) e ativa o conector
ferrolho connector services vercel
ferrolho connector import-all vercel
ferrolho connector import-all vercel --on-conflict update   # keep (padrão) | update; num terminal, pergunta
ferrolho connector link meuapp/production vercel "Empresa/site"
ferrolho connector diff meuapp/production
ferrolho connector push meuapp/production
ferrolho connector disable vercel
```
> No envio, os conectores **só adicionam e alteram** variáveis: nada é apagado na plataforma (diferente do Render, que substitui tudo). Os tokens ficam dentro do cofre criptografado. Crie tokens com o **menor escopo possível** e prazo de validade.

## Enviar e receber segredos com segurança
Para trocar uma senha ou chave com alguém **sem deixá-la exposta no WhatsApp**, o Ferrolho usa criptografia de chave pública (como um cadeado aberto):

1. **Quem vai receber** (você) pega o **endereço de recebimento**: na interface, ícone de compartilhar (⬆) na barra lateral → *Meu endereço*; na CLI, `ferrolho share address`. É algo como `ferrolho1yus4bj…`. Pode mandar por qualquer canal: ele só serve para **trancar**, nunca para abrir. A chave secreta fica dentro do seu cofre.
2. **Quem envia** cria o arquivo criptografado:
   - interface: *Enviar um segredo* → cola o endereço, digita o segredo → **Criptografar** → copia o texto ou baixa o arquivo `.ferrolho`;
   - CLI (não precisa de cofre): `ferrolho send --to ferrolho1… --name "chave do banco" --out segredo.ferrolho` (o segredo é digitado oculto, ou vem por pipe).
3. O arquivo (ou o texto) vai pelo WhatsApp. Quem interceptar não consegue ler.
4. **Você** abre: interface → *Receber um segredo* (cola o texto ou escolhe o arquivo, informa o projeto); CLI: `ferrolho receive segredo.ferrolho MeuProjeto` (use `--env producao` para guardar como variável).

**Confira o destinatário:** cada endereço tem uma *impressão digital* curta (ex.: `RG6C-2WB5`). Confirme por voz ou em outro canal que o endereço é mesmo da pessoa, para ninguém trocá-lo no caminho. Só o dono do endereço abre o arquivo; qualquer alteração no arquivo é detectada. Técnica: X25519 + HKDF-SHA256 + XChaCha20-Poly1305, com chave efêmera por mensagem.

Qualquer pessoa com seu endereço público pode criar uma mensagem válida para você. Confirme o remetente por outro canal e confira o nome de destino antes de importar. Um nome já existente pode atualizar um segredo do cofre.

A [página de troca pelo navegador](https://lvdamaceno.github.io/ferrolho/share.html) é carregada do GitHub Pages e cifra e decifra localmente. Se você gerar uma identidade nela, a chave secreta fica oculta até você clicar em **Mostrar chave**, e o caminho padrão de guarda é o **backup protegido por senha** (Argon2id com 64 MiB de memória + XChaCha20-Poly1305), com um botão para **gerar uma senha forte** e um aviso quando a senha digitada é fraca, que se restaura no bloco **Receber**. A exportação em **texto puro** continua disponível, mas atrás de um aviso do alcance da exposição: quem tiver essa chave abre todas as mensagens enviadas àquele endereço, passadas e futuras. Chaves existentes continuam funcionando.

**Verificação independente da página de troca:** a página hospedada entrega a política (CSP) e os hashes SRI dos scripts no mesmo HTML que eles protegem. Para conferir sem depender do site, cada release traz `ferrolho-troca-segura.zip` (a página e seus scripts), gerado pelo workflow `share-bundle.yml` com um atestado de procedência (Sigstore) do GitHub, sem chave privada guardada por ninguém. Confira com `gh attestation verify ferrolho-troca-segura.zip --repo lvdamaceno/ferrolho --signer-workflow lvdamaceno/ferrolho/.github/workflows/share-bundle.yml` e abra o `share.html` do disco, sem rede. O passo a passo está no `LEIA-ME.txt` do pacote.

## Touch ID (macOS)
```bash
ferrolho touchid on       # confirma a senha mestra uma vez e a guarda no Keychain
ferrolho touchid status
ferrolho touchid off      # apaga do Keychain
```
Depois de ativado, a CLI e a interface web destravam com **Touch ID** (ou a senha de login do Mac), e a senha mestra continua valendo sempre.

**Compromisso de segurança:** é mais prático, porém menos seguro que digitar a senha — quem usar seu Mac desbloqueado e passar na biometria abre o cofre. Se o *arquivo* do cofre vazar sozinho, ele continua protegido pela senha mestra.

O Ferrolho não é assinado pela Apple, então, **depois de recompilar**, o macOS pode pedir a senha de login e um "Permitir" ao acessar o Keychain. Clique em **Always Allow**.

Assinar com um certificado local autoassinado **não** evita esse aviso: o Keychain registra cada build pelo hash do binário, e só uma assinatura com Developer ID da Apple (que traz Team ID) resolveria isso.

## Onde ficam os dados, backup e restauração
- **Arquivo do cofre:** `~/.ferrolho/vault.db` (permissão `0600`). Mude com `--vault CAMINHO` ou com a variável `FERROLHO_VAULT`. Você pode ter **vários cofres** apontando para arquivos diferentes.
- **Backup:** `ferrolho backup ~/backup-ferrolho.db`, ou simplesmente copie o arquivo — ele já está criptografado. Guarde cópias em mais de um lugar.
- **Restaurar:** copie o arquivo de volta para o caminho do cofre. Você precisará da senha mestra daquele cofre.
- **Trocar a senha mestra:** `ferrolho passwd`.
- **Esqueceu a senha?** Não há recuperação. Sem a senha, os dados são irrecuperáveis (é assim que o cofre protege você).
- **Não envie o `vault.db` nem backups para repositórios** — o `.gitignore` do projeto já os ignora.

## Cofres separados e entrega de cofre
Quer manter coisas da empresa e coisas pessoais separadas? Use **dois cofres**: cada um é um arquivo `.db` com **senha mestra própria**, e o nome do cofre aparece na barra superior para você sempre saber em qual está.

1. **Criar o cofre pessoal:** *Configurações → Cofres*, digite um nome (ex.: `pessoal`) e *Criar cofre*. Use uma senha mestra **diferente** da do cofre da empresa.
2. **Importar:** a janela de importação mostra o cofre de **destino** (*Destino: cofre «nome»*). Troque de cofre antes, em *Configurações → Cofres*, se for outro.
3. **Backups:** cada cofre tem os seus próprios backups em `~/.ferrolho/backups/` (`vault-…` para o `vault.db`, `pessoal-…` para o `pessoal.db`).

### Entregar um cofre a outra pessoa (ex.: ao sair da empresa)
Use **Menu ≡ → Entregar cofre**. Em vez de entregar o seu arquivo original, o Ferrolho gera uma **cópia nova**, protegida por uma **senha nova** que você escolhe para quem vai receber. O seu cofre, a sua senha e os outros cofres não são alterados.

1. Abra o cofre que será entregue (o nome aparece na barra superior).
2. **Menu ≡ → Entregar cofre.**
3. Escolha o que **não** vai na cópia: histórico de versões, log de auditoria, lixeira e, se quiser, os tokens de hospedagem (Render, Vercel etc.). A cópia **nunca** leva a sua chave de recebimento de segredos, o arquivo-chave nem a chave de recuperação.
4. Defina a **nova senha** (mínimo de 12 caracteres) e clique em *Gerar cópia para entrega*. Um arquivo `<cofre>-entrega.db` é baixado.
5. Entregue **só esse arquivo**, nunca a pasta `~/.ferrolho` (nela ficam os seus outros cofres e os backups).
6. Envie a **senha por outro canal** (por exemplo, o arquivo por e-mail e a senha por mensagem).
7. Depois da entrega, **troque as chaves de API e senhas** que você não quer que a pessoa continue usando: elas seguem valendo dentro da cópia.

Copiar o arquivo e trocar a senha com `ferrolho passwd` também funciona, mas leva junto o histórico, a auditoria, os tokens e a sua chave de recebimento de segredos: prefira o assistente.

## Organização e segurança avançada
- **Tipos de item:** ao criar um segredo escolha *Login, Cartão, Identidade, Chave SSH, Licença ou Nota segura*. Cada tipo vem com campos prontos (usuário, URL, validade…), e você pode criar campos próprios (ocultos ou não). **Detalhes** abre o editor de tipo, etiquetas, campos, TOTP, prazos e anexos.
- **Workspaces:** agrupam projetos (ex.: empresa, pessoal). Ao criar um projeto escolha ou crie um workspace; no menu **⋯** de cada workspace você pode **renomear** (juntando com outro de mesmo nome), **desfazer** (os projetos ficam em *Sem workspace*) ou **excluir** com os projetos (eles vão para a lixeira por 30 dias). Em qualquer projeto, *Mover para outro workspace*. Dá para recolher e expandir cada grupo.
- **Favoritos e etiquetas:** ⭐ marca favoritos (aparecem primeiro); etiquetas ajudam a filtrar (o filtro busca também por etiqueta e tipo).
- **Código de 2 etapas (TOTP):** cole a chave do app autenticador (ou o link `otpauth://`) no item; o código de 6 dígitos aparece com contagem regressiva. CLI: `ferrolho totp PROJETO NOME`.
- **Anexos:** até 5 arquivos de 1 MiB por item (certificados, chaves…), guardados criptografados no cofre.
- **Lixeira:** o que você apaga fica 30 dias em *Menu ≡ → Lixeira* e pode ser restaurado (`ferrolho trash list|restore|purge|empty`).
- **Saúde do cofre:** *Menu ≡ → Saúde do cofre* (ou `ferrolho health`) lista senhas fracas, repetidas, antigas e itens expirando, sem mostrar valores. **Lembrete de troca:** defina "trocar a cada N dias" e/ou uma data de expiração no item. Opcional: *Verificar vazamentos* consulta o Have I Been Pwned enviando apenas 5 caracteres do hash (só roda quando você clica).
- **Importar de outro gerenciador:** Bitwarden (JSON ou CSV), 1Password, Chrome/Edge/Brave, LastPass e KeePass (CSV): `ferrolho import-from ARQUIVO` ou *Menu ≡ → Importar*. Duplicados são ignorados. **Apague o arquivo exportado depois: ele tem senhas em texto puro.**
- **Vários cofres:** *Configurações → Cofres* alterna entre arquivos `.db` da pasta `~/.ferrolho/` e cria novos.
- **Arquivo-chave (segundo fator):** além da senha, o cofre só abre com um arquivo. Ative em *Configurações → Segurança* (ou na criação do cofre); CLI: `ferrolho keyfile new ARQ`, `ferrolho keyfile enable ARQ`, e use `--keyfile ARQ` (ou `FERROLHO_KEYFILE`) nos comandos. Guarde cópias separadas do cofre.
- **Chave de recuperação:** uma chave longa (`FRK1-…`) para imprimir e guardar fora do computador; se perder a senha ou o arquivo-chave, ela reabre o cofre (*Esqueci a senha* na tela de entrada, ou `ferrolho recover`). Pode ser **dividida entre pessoas de confiança** (`ferrolho recovery split 5 3`: 5 partes, quaisquer 3 recuperam; `ferrolho recovery-combine`). Sem senha, sem arquivo-chave e sem chave de recuperação, os dados não podem ser recuperados. A CLI pede a chave e as partes sem eco, então elas não ficam no histórico do terminal. Use a interface local para mantê-las fora desse histórico.
- **Backups automáticos:** cópias criptografadas em `~/.ferrolho/backups/` (a cada 24 h, mantendo as 10 últimas; ajustável). *Verificar* prova que um backup abre com a senha. CLI: `ferrolho backup now|list|verify ARQ`.
- **Área de transferência:** escolha em *Configurações* após quantos segundos limpar (10/30/60/nunca).

## Segurança
Resumo (detalhes e limites em [SECURITY.md](SECURITY.md)):
- Senha mestra → **Argon2id** (3 passes, 256 MiB, 4 threads, salt de 32 bytes) → chave que protege uma chave de dados aleatória de 256 bits → **XChaCha20-Poly1305** cifra todo o conteúdo. Adulteração é detectada.
- Servidor local só em `127.0.0.1`, com proteção contra CSRF, *DNS rebinding* e XSS (CSP estrita, sem recursos externos); sessão com cookie `HttpOnly` + `SameSite=Strict`; trava por inatividade; atraso crescente após senhas erradas.
- **Senha mestra forte obrigatória:** mínimo de 12 caracteres; recusa senhas repetidas, sequências e senhas comuns. Prefira uma frase longa.
- **Trava sozinho** quando a tela do Mac é bloqueada, o Mac entra em repouso ou fica 10 min parado.
- **Confirmação antes de ver valores:** mesmo com o cofre aberto, mostrar, copiar ou exportar valores pede a senha mestra (ou Touch ID) de novo após 5 minutos (`ferrolho ui --reauth 2m`; `0` desativa).
- Os conectores se autenticam no provedor escolhido, e o envio de um ambiente transmite seus valores. A consulta de vazamentos envia ao Have I Been Pwned os cinco primeiros caracteres hexadecimais do hash SHA-1 de cada senha consultada. Clicar na versão consulta o GitHub para verificar se há uma nova versão.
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

## Versões

O número da versão fica no arquivo `VERSION` e segue o [versionamento semântico](https://semver.org/lang/pt-BR/). O histórico está em [CHANGELOG.md](CHANGELOG.md).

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
scripts/package.sh     gera os pacotes de macOS/Windows/Linux em dist/
docs/                  site (GitHub Pages): index.html feito à mão; guide.html gerado por scripts/build_site.py
docs/stats.json        números públicos do GitHub (downloads, versões); atualize com scripts/update_stats.py
docs/depoimentos.json  depoimentos do site (com autorização); vazio = seção escondida
```
A interface é JavaScript puro, sem build nem CDN (a política de segurança do servidor proíbe scripts e estilos inline e recursos externos). Contribuições são bem-vindas: abra uma issue descrevendo a ideia antes de um PR grande.

## Licença
[Apache-2.0](LICENSE).
