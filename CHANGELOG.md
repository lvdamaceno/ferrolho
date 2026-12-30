# Changelog

Segue [Versionamento Semântico](https://semver.org/lang/pt-BR/): **MAJOR.MINOR.PATCH**.
A versão fica no arquivo `VERSION`; `scripts/package.sh` usa esse número (ou o argumento) e o grava no app, no
pacote da extensão e nos nomes dos arquivos. Novas funções = MINOR; correções = PATCH; mudança que quebra
compatibilidade com cofres ou comandos existentes = MAJOR (antes da 1.0, avisada aqui).
Um cofre criado em uma versão abre nas seguintes: o formato só cresce, nunca remove campos.

**Formato das entradas:** `## X.Y.Z (AAAA-MM-DD)` seguido de itens `- ...`. O aplicativo lê este arquivo para a janela de
novidades (primeira abertura de cada versão) e para o Histórico de versões; `scripts/package.sh` recusa lançar uma versão
sem entrada datada aqui e em `CHANGELOG.en.md` (a tradução em inglês: mesmas versões, datas e número de itens, conferido por teste). O que ainda não foi lançado fica numa seção «Próxima versão» no topo (o app ignora essa seção); ao lançar, renomeie-a para `## X.Y.Z (data)`. Crie uma nova «Próxima versão» ao começar o próximo trabalho.

## Próxima versão
- **Menu na bandeja do Windows**: o ícone ganha a torre do Ferrolho (cheia com o cofre travado, só o contorno quando aberto), resumo do cofre (nunca valores), «Travar agora» e «Gerar senha e copiar» (limpa em 45 s e fica fora do histórico da área de transferência). O app no Windows deixa de encerrar sozinho após horas sem uso.
- **Inglês**: as descrições dos conectores e o projeto sugerido na importação deixam de aparecer em português.
- **Capturas de tela novas** no guia do app e no site.

## 0.14.0 (2026-12-30)
- **Ícone na barra de menus do Mac**: no app, a torre do Ferrolho (cheia com o cofre travado, só o contorno quando aberto) dá acesso a resumo (contagens e alertas, nunca valores), «Travar agora», «Gerar senha e copiar» (limpa em 45 s) e «Sair». O app no Mac deixa de encerrar sozinho após horas sem uso; o travamento automático continua. Quando o cofre é travado, a tela aberta no navegador fecha sozinha em até 2 segundos.
- **Novo visual laranja**: o logotipo (app, extensão, celular e site) passa do roxo para um degradê laranja, com o mesmo desenho, e os botões e destaques do app, do guia e da Troca segura acompanham.
- **Site com layout novo**: pensado primeiro para o celular; em telas largas, um painel laranja fixo mostra a apresentação e o menu enquanto o conteúdo rola.
- **Página de Troca segura (site) igual à do app**: sem abas; o bloco **Meu endereço de recebimento** no topo, **Enviar** à esquerda e **Receber** à direita (empilhados em telas estreitas). Como não há mais abas, a chave e o valor recebidos somem com **Ocultar** ou **Limpar**.

## 0.13.0 (2026-12-15)
- **Página de Troca segura (site)**: **Enviar** e **Receber** são os dois botões principais; **Criar meu endereço** saiu das abas e ficou logo abaixo do aviso de segurança, para quem ainda não tem endereço.
- **Troca segura virou uma página**: em vez de uma janela flutuante com tudo junto, agora é uma tela própria, com o seu endereço no topo, **Enviar** à esquerda e **Receber** à direita (empilhados em telas estreitas). O fluxo de conferência antes de gravar continua o mesmo.
- **Receber com conferência e sem sobrescrever sem querer**: ao receber um segredo (app e `ferrolho receive`), o Ferrolho primeiro mostra o **nome e o destino** e avisa que a **autoria não é verificada**; só grava depois da sua confirmação. Se já existir um item com o mesmo nome, nada é substituído sem autorização: você pode **renomear**, **substituir** (o valor antigo vai para o histórico) ou **cancelar**. A colisão é conferida de novo no momento da gravação, então uma alteração feita nesse meio tempo também é barrada. No terminal, em scripts, a colisão é um erro a menos que use `--name` ou `--overwrite`; `--yes` pula a pergunta. Passam a existir a rota `/api/share/preview` e a opção `replaceat` em `/api/share/receive` (resposta 409 em colisão).
- **Troca segura, backup da chave privada**: na página, a chave secreta recém-gerada fica oculta até **Mostrar chave**, e o caminho padrão de guarda passa a ser o **backup protegido por senha** (Argon2id com 64 MiB de memória, que encarece ataques offline com GPU, + XChaCha20-Poly1305, senha de pelo menos 10 caracteres), com botão **Gerar senha forte** (24 caracteres aleatórios, 120 bits) e aviso de senha fraca. A página passa a carregar um terceiro script, `share-kdf.js` (Argon2id da biblioteca @noble/hashes, com SRI e incluído no pacote offline), com restauração na aba Abrir. A exportação em texto puro continua, atrás de um aviso do alcance da exposição. Chaves existentes continuam abrindo mensagens normalmente.
- **Troca segura, menos exposição ao receber**: na página, o valor e a observação recebidos ficam ocultos até você clicar em **Mostrar** (e somem ao ocultar, limpar ou **trocar de aba**); copiar não exibe o valor. No app, a observação do remetente só aparece pelo botão «Mostrar a observação do remetente». No terminal, `ferrolho receive` não imprime mais a observação por padrão: use `--show-note`.
- **Troca segura, limite do arquivo cifrado**: a página agora também limita o texto cifrado que aceita abrir (~1,4 MiB, o mesmo limite da CLI e da API), recusa colar ou escolher um arquivo maior com um erro legível e sem lê-lo, e um teste confere que o limite do JavaScript é igual ao do Go. Corrigido também um erro que impedia a página de criptografar um segredo perto de 1 MiB («Maximum call stack size exceeded»).
- **npm**: o script do pacote deixa de ter o endereço de download escrito no código (usa o `repository` do `package.json`), o que remove o único alerta («URL strings») do Socket. Sem mudança de comportamento: o download continua conferindo o SHA-256.
- **Troca segura, teste de vazamentos**: a CI agora abre a página de troca (e o pacote offline) num Chrome de verdade, exercita gerar identidade, criptografar, abrir, copiar e erros com segredos fictícios e vigia rede, política (CSP), console e armazenamento; também confere os hashes dos scripts e que um script adulterado é recusado. O teste achou e corrigimos dois bloqueios da própria política na página: o botão de compartilhar (script inline) e o manifesto do app. Também: «Limpar» agora apaga nome, nota e data do segredo aberto, a cópia sem permissão não deixa mais erro sem tratamento, e o pacote offline passa a incluir o ícone da página.
- **Troca segura, pacote offline com procedência verificável**: cada release passa a trazer `ferrolho-troca-segura.zip` (a página de troca e seus scripts) gerado pelo workflow `share-bundle.yml` com um atestado de procedência do GitHub (Sigstore), sem chave privada guardada por ninguém. Dá para conferir com `gh attestation verify` e abrir direto do disco, sem rede; mudar qualquer byte invalida a verificação. O passo a passo está no `LEIA-ME.txt` do pacote e no guia.
- **Homebrew**: `brew install --cask lvdamaceno/ferrolho/ferrolho-app` agora instala também o comando `ferrolho` do terminal (o cask depende da fórmula), num comando só. Para atualizar: `brew upgrade ferrolho` (terminal) e `brew upgrade --cask ferrolho-app` (app).

## 0.12.0 (2026-12-15)
- **Backups, terminal**: `ferrolho backup rehearse ARQUIVO [BUSCA] [--recovery]` ensaia a recuperação de um backup pelo terminal: abre o arquivo só na memória, mostra as contagens e os nomes que casam com a busca (nunca valores) e não escreve nem restaura nada.
- **Aviso de atualização**: se o Ferrolho for atualizado em disco (brew, npm, atualização do app) enquanto uma janela antiga continua aberta, aparece uma faixa pedindo para fechar e abrir de novo.
- **Homebrew Cask**: `brew install --cask lvdamaceno/ferrolho/ferrolho-app` instala o app do Mac (o mesmo zip da release). O app ainda não é assinado, então o macOS avisa na primeira abertura; o cofre em `~/.ferrolho` nunca é apagado ao desinstalar.

## 0.11.0 (2026-12-15)
- **Extensão**: novo botão **Atualizar senha depois de trocar no site**. A extensão lê os campos de senha da página, distingue senha atual, nova e confirmação (pede que você escolha o campo quando não der para ter certeza), mostra o site e deixa você **escolher a conta** a atualizar; as outras contas do site não mudam. Se a senha atual digitada não for a guardada naquela conta, avisa antes de salvar. Exige reabrir a extensão: vem com o novo `ferrolho-extension.zip`.
- **Códigos de recuperação de 2FA**: cada conta pode guardar a lista de códigos de uso único do site, no cofre cifrado. Importe colando a lista, veja quantos restam e revele **um por vez** (pede a senha de novo). Mostrar ou copiar **não consome** o código: só **Marcar como usado**, depois que o site aceitá-lo, o tira da próxima seleção (dá para desfazer). Os valores nunca aparecem na árvore, na revelação do item nem na auditoria.
- **Tela de login**: mostra a versão do Ferrolho em uso (por exemplo, «Ferrolho v0.10.0») embaixo do cartão, antes de desbloquear.
- **Extensão**: cada navegador pareado agora é identificado na lista: o nome vem do navegador (Chrome, Edge, Brave, Firefox...), nomes repetidos ganham «(2)», dá para **renomear** («Chrome do trabalho») e a lista mostra o tipo, quando foi pareado e o **último uso** (ou «ainda sem uso»), que agora é gravado no cofre e sobrevive a reiniciar o app. **Remover** revoga só aquele navegador: ele passa a ser recusado e os demais continuam funcionando.
- **Backups**: **Verificar** virou **Ensaiar recuperação**: abre uma cópia do backup só na memória, com a senha, o arquivo-chave ou a chave de recuperação que ele exige, e mostra quantos projetos, ambientes, variáveis e itens ele tem. Dá para procurar um item conhecido (só nomes, nunca valores). Nada é gravado: o backup e o cofre ativo ficam intactos e os dados abertos são descartados da memória.
- **Troca segura**: nova opção «Gerar uma senha nova para enviar»: a senha é criada e cifrada no app, com o tamanho e os símbolos que você escolher, e nunca aparece na tela nem passa pela área de transferência. Só com a opção «Guardar também uma cópia no meu cofre» uma cópia fica aqui; sem ela, cancelar ou concluir não cria nenhum item local.
- **Sair pelo navegador**: o menu ≡ → «Sair do Ferrolho» agora também aparece quando você abre pelo terminal (`ferrolho ui`), e encerra o servidor como o Ctrl+C. Não existe pelo celular.

## 0.10.0 (2026-12-15)
- **Pacotes Linux**: os `.tar.gz` deixam de carregar atributos estendidos do macOS, então extrair no Linux não mostra mais avisos «Ignoring unknown extended header keyword».
- **Rede local**: `GET` em `/api/lan/enable` e `/api/lan/code` agora responde `405 Método não permitido` (só `POST` é aceito).
- **Rede local, segurança**: uma senha errada digitada no celular não trava mais o cofre aberto no computador; o celular não consegue mais acionar o Touch ID do computador nem apagar definitivamente itens da lixeira; o certificado passa a valer só para a sub-rede (/24) atual (vale a partir da próxima renovação); o código de pareamento tem tentativas por origem (e um teto geral), então um intruso não o invalida para você.
- **Rede local, aparelhos**: a lista mostra quando cada aparelho foi visto pela última vez; aparelho sem uso por 90 dias deixa de valer e precisa parear de novo (`ferrolho lan devices` também mostra); pareamento e remoção simultâneos não se perdem mais.
- **Rede local, certificado**: o app mostra até quando o certificado vale e avisa 60 dias antes do vencimento que, ao renová-lo, cada celular precisará confiar nele de novo.
- **Android**: o app instalado na tela de início agora tem ícone adaptável (`maskable`), sem moldura branca nem selo cortado.
- **Painel «O que pode sair deste computador?»**: novo item no menu ≡ (funciona offline) que mostra o que fica no computador e na rede (extensão, celular, acesso remoto), para quais serviços externos o app pode falar e o que cada um recebe (conectores ligados, Render, verificação de senhas vazadas, atualização), e as operações externas já feitas. O registro fica dentro do cofre cifrado e guarda só serviço, ação, horário, quem iniciou e resultado (nunca senhas, tokens, valores ou endereços); não vai em cópias de entrega e não existe pelo celular.
- **Interno**: código do app e do servidor dividido por responsabilidade, sem mudar comportamento, e muito mais testes (servidor web, conectores, Render, Windows Hello).

## 0.9.0 (2026-12-15)
- **Guia**: nova aba **Análise técnica** (pt/en) com a análise de arquitetura e segurança do sistema, e os artigos em PDF na pasta `papers/` do repositório.
- **Guia**: texto maior e mais confortável de ler (16 px no guia online e fonte maior no guia do app); na análise técnica, o texto fica justificado e as tabelas e figuras ocupam a mesma largura do texto.
- **Instalação pelo terminal**: `curl … | sh` (macOS/Linux) e `irm … | iex` (Windows) com conferência de SHA-256, Homebrew (`brew tap`), Scoop, Nix, npm (`npx ferrolho ui`) e `go install`; `go install` agora mostra a versão correta. Manifestos gerados por `scripts/update_packaging.py`.

## 0.8.1 (2026-12-11)
- **Celular**: se o religar automático depois de trocar de rede falhar, o app tenta abrir a porta de novo por ~2 s e, se ainda falhar, mostra o acesso como desligado (antes aparecia «ligado» com as portas fechadas) e registra o motivo.
- **Celular**: ao voltar para o app (PWA retomado, aba reaberta), a tela confere se o cofre continua aberto; se foi travado nesse meio tempo (inatividade, repouso do Mac, outro aparelho), mostra a tela de senha em vez de conteúdo antigo.

## 0.8.0 (2026-12-11)
- **Barra do topo mais limpa**: Auditoria e Guia foram para o menu ≡, e o botão Conectores passou para a linha das abas Projetos e Senhas, no lado oposto. Os ícones do menu ≡ não se repetem mais.

## 0.7.1 (2026-12-11)
- **Segurança**: remover um aparelho pareado do acesso pelo celular agora vale na hora em qualquer sistema. Antes, a lista era guardada em cache pela data do arquivo e, em casos raros (escritas muito próximas, ou remoção por `ferrolho lan revoke` em outro processo), um aparelho removido podia continuar entrando.

## 0.7.0 (2026-12-11)
- **Celular**: o ícone da tela de início vai dentro da própria página (o iOS o busca por fora do Safari e, sem confiar no certificado, mostrava só uma letra); a página de pareamento avisa quando o navegador ainda não confia no certificado.
- **Celular**: aba Senhas adaptada (sub-abas que rolam, cartões com texto inteiro e só o botão de copiar) e a tela de desbloqueio não oferece mais Touch ID, Windows Hello nem chave de segurança pelo celular.
- **Celular**: um aparelho já pareado que escaneia o QR (ou abre a página de pareamento) agora vai direto para o app, em vez de ver um erro em JSON; as mensagens de erro da API passam a declarar UTF-8 (acentos corretos no Safari).
- **Celular**: o atalho de Auditoria saiu da barra do topo e foi para o menu ≡.
- **Troca segura no celular**: liberada no acesso restrito (ela só cifra o que o celular manda ou grava um segredo recebido; não lê nada do cofre).
- **Celular de verdade**: o app agora se adapta à tela do telefone (barra de topo em duas linhas com atalhos que rolam, listas em duas linhas, detalhe em tela cheia, janelas e menus que sobem de baixo, alvos de toque de 44 px, campos de 16 px que não dão zoom no iPhone). Pelo celular, o app esconde o que o acesso restrito bloqueia (importar, backups, conectores etc.).
- **Ícone do celular**: ao adicionar à tela de início pelo acesso de rede local, o ícone é o mesmo do Ferrolho com um selo discreto de telefone. Corrigido: o iPhone não trazia o ícone porque o busca sem o cookie de pareamento.
- **Usar no celular**: página do celular redesenhada (estilos próprios, claro/escuro, pt/en automático), com passo a passo só do sistema do aparelho; no iPhone um botão instala o certificado por perfil. Corrigido: `--lan-port` não valia quando o acesso era ligado pelo app.
- **Usar no celular**: se o computador trocar de Wi-Fi ou o IP mudar, o acesso se refaz sozinho (portas e certificado) e a tela mostra o endereço novo; o certificado agora vale para qualquer rede privada, com os IPs atuais no nome.
- **Usar no celular**: a tela mostra também um QR do endereço de acesso (para abrir a página no celular sem digitar) e o texto deixa claro que nada é instalado no celular.
- **Atualização com um clique**: quando há versão nova, clicar na etiqueta de versão baixa o pacote do seu sistema para a pasta Downloads, confere o SHA-256 com o `SHA256SUMS.txt` da release (descarta se não bater) e mostra o arquivo. Você instala; o app não se substitui sozinho.

## 0.6.0 (2026-12-11)
- **Usar no celular** (opcional, desligado por padrão): *Menu → Usar no celular* liga o acesso pelo Wi-Fi de casa, só com HTTPS e certificado próprio, e pareia o celular por **QR**; sem programas de terceiros. Também por `ferrolho ui --lan`. Perfil restrito (sem exportar, backup, extensão ou configurações de segurança). Opcional: acesso pelo Tailscale. **Ainda não testado em celular real.**
- **Instalável como app (PWA)** no celular: manifesto e ícones.
- **Importar**: reconhece a mesma conta (site + usuário) mesmo com outro nome, pergunta o que fazer quando a senha é diferente (atualizar, manter as duas ou pular; a antiga vai para o histórico) e tem `--dry-run`. Render e conectores não sobrescrevem mais variáveis em silêncio.
- **Segurança**: limite de custo do Argon2id ao abrir cofres e backups; chave e partes de recuperação digitadas sem eco; limite de tamanho do arquivo da troca segura na CLI e na API.
- **Extensão** com pacote para Firefox (instalação temporária, em teste); versão do manifesto alinhada à do app.
- **Novidades e histórico de versões**: a primeira abertura de cada versão mostra o resumo, e o menu tem o histórico completo.

## 0.5.0 (2026-12-10)
- **Entrar sem digitar a senha**: **Windows Hello** (digital, rosto ou PIN) no Windows e **chave de segurança/passkey FIDO2** (WebAuthn + PRF) no Chrome, Edge e Brave. Ativação em Configurações → Segurança; a senha mestra continua funcionando e trocas de senha desativam os atalhos.
- Windows Hello é novo e ainda não foi testado em PCs Windows reais.

## 0.4.0 (2026-12-10)
- **Extensão para navegador** (Chrome, Edge, Brave; instalação manual): preenche usuário e senha, copia/preenche o código 2FA e salva logins novos ou atualiza senhas. Pareamento por código de uso único; a senha só sai se o endereço do site for o mesmo salvo.
- **Senhas**: sub-abas Contas, Wi-Fi, Cartões e Notas e documentos; QR Code de Wi-Fi gerado localmente; botão de copiar o código 2FA nos cartões; aviso de saúde das senhas (fracas, repetidas, antigas).
- **Importar** de Chrome/Edge/Brave, Bitwarden, 1Password, LastPass e KeePass direto para a aba Senhas, escolhendo a categoria.
- **Entrega parcial**: entregar só um projeto ou só as senhas de uma categoria, sem levar o resto do cofre.
- Versão de desenvolvimento passa a aparecer como `dev` (antes mostrava 0.1.0).

## 0.3.12 (2026-12-10)
- Aba Senhas com categorias e ícones de marcas offline; lixeira corrigida.

## 0.3.11 (2026-12-10)
- Workspaces: renomear, desfazer, excluir e mover projeto; etiqueta do conector.

## 0.3.10 (2026-12-10)
- Workspace ao criar projeto, recolher/expandir, menu sanduíche na landing (celular).

## 0.3.9 (2026-12-10)
- Ícone na bandeja do Windows; ícones Lucide na landing; Gerador de senhas.

## 0.3.8 (2026-12-10)
- App do Mac com ciclo de execução real (corrige «não está respondendo»); ícone no Dock com Sair.

## 0.3.7 (2026-12-10)
- Backups por cofre; entrega do cofre; menu do canto; nome do cofre na barra.
