# Code signing policy / Política de assinatura de código

> **Status:** code signing is **planned but not yet requested**: no certificate has been applied for or issued, and the Windows and macOS builds are **not signed** (see the README for the first launch). This page documents the policy that will apply once signing starts, and will be updated then.
> **Situação:** a assinatura de código está **planejada, mas ainda não foi solicitada**: nenhum certificado foi pedido ou emitido, e os builds do Windows e do macOS **não são assinados** (veja o README para a primeira abertura). Esta página documenta a política que valerá quando a assinatura começar e será atualizada nessa ocasião.

Planned option: free code signing for open-source projects by [SignPath Foundation](https://signpath.org), not yet requested. / Opção prevista: assinatura gratuita para projetos open source pela [SignPath Foundation](https://signpath.org), ainda não solicitada.

## Team roles / Papéis da equipe
- **Committers and reviewers / Autores e revisores:** [lvdamaceno](https://github.com/lvdamaceno)
- **Approvers / Aprovadores** (each release is approved manually before signing / cada release é aprovada manualmente antes de ser assinada): [lvdamaceno](https://github.com/lvdamaceno)

The maintainer uses multi-factor authentication on GitHub and SignPath. Changes from other contributors are reviewed by the maintainer before merging, and `main` blocks force-pushes and deletion.
O mantenedor usa autenticação multifator no GitHub e no SignPath. Contribuições de terceiros são revisadas pelo mantenedor antes do merge, e o `main` bloqueia force-push e exclusão.

## What is signed / O que é assinado
Only the Windows binaries (`Ferrolho.exe` and `ferrolho.exe`) built from this repository by the project's automated build, from the source and build scripts kept here. Nothing from outside this repository is signed.
Somente os binários do Windows (`Ferrolho.exe` e `ferrolho.exe`) construídos a partir deste repositório pelo build automatizado do projeto, com o código e os scripts de build mantidos aqui. Nada de fora do repositório é assinado.

## Privacy policy / Política de privacidade
This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it. In detail:
- No telemetry, no account, no automatic connections.
- The version check queries GitHub's public releases API **only when the user clicks** the version tag.
- Hosting connectors (Render, Vercel, etc.) connect only if the user enables and uses them, with a token stored in the user's encrypted vault.
- The leak check (Have I Been Pwned) runs only when the user asks, and sends only a partial hash (k-anonymity).
- The web page `share.html` has no server and a CSP that blocks all network connections.

Este programa não transfere informações a outros sistemas em rede, a menos que o usuário ou quem o instala/opera peça especificamente. Em detalhe: sem telemetria, sem conta e sem conexões automáticas; a checagem de versão consulta a API pública de releases do GitHub **somente quando o usuário clica** na tag de versão; os conectores só conectam se o usuário os ativar e usar; a verificação de vazamentos só roda sob pedido e envia apenas parte de um hash; a página `share.html` não tem servidor e bloqueia qualquer conexão de rede.

## Reporting / Denúncias
Security issues: see [SECURITY.md](SECURITY.md). Contact: contato.damacenotech@gmail.com
