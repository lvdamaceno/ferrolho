# Single source of truth for the guides (in-app UI, READMEs and the Pages site).
P=lambda x:{'t':'p','x':x}
C=lambda x:{'t':'code','x':x}
TIP=lambda x:{'t':'tip','x':x}
T=lambda rows:{'t':'table','rows':rows}
pt=[
{'id':'start','title':'Antes de começar','items':[
P('O Ferrolho tem duas formas de uso que mexem no **mesmo cofre**: a interface (`ferrolho ui` ou o app) e a linha de comando (CLI). Tudo que você guarda numa aparece na outra.'),
P('**Abrir o terminal:** no Mac, o app *Terminal*; no Windows, o *PowerShell*; no Linux, o terminal da sua distribuição. Os comandos abaixo são digitados lá e confirmados com Enter. Se o `ferrolho` não for encontrado, rode-o pela pasta onde ele está (`./ferrolho` no Mac/Linux, `.\\ferrolho.exe` no Windows) ou veja *Usar de qualquer pasta* na instalação.'),
P('**A forma geral de um comando é:** `ferrolho COMANDO ARGUMENTOS`. Vários comandos usam um **ALVO**, que é `projeto/ambiente` (ex.: `meuapp/production`). Se você der só o projeto, o ambiente usado é `default`.'),
P('**Senha mestra:** é pedida no terminal a cada comando (ou o Touch ID, se ativado). O que você digita não aparece na tela, e isso é normal. Por segurança, não existe variável de ambiente com a senha.'),
P('**Outro cofre:** use `--vault CAMINHO` antes do comando, ou a variável `FERROLHO_VAULT`. O cofre padrão fica em `~/.ferrolho/vault.db`.'),
C('ferrolho --vault ~/trabalho.db ls'),
]},
{'id':'first','title':'Primeiros passos em 2 minutos','items':[
P('1. Crie o cofre (só na primeira vez). Ele pede e confirma a senha mestra:'),
C('ferrolho init'),
P('2. Guarde sua primeira variável. Sem o valor no comando, o Ferrolho pergunta sem mostrar na tela:'),
C('ferrolho set meuapp/production DATABASE_URL'),
P('3. Leia de volta e liste:'),
C('ferrolho get meuapp/production DATABASE_URL\nferrolho ls                      # projetos\nferrolho ls meuapp               # ambientes do projeto\nferrolho ls meuapp/production    # variáveis (valores ocultos)'),
P('4. Prefere a interface? `ferrolho ui` abre no navegador (ou use o app de duplo clique).'),
]},
{'id':'vars','title':'Variáveis do dia a dia','items':[
T([['set ALVO CHAVE [VALOR]','Grava ou atualiza. Sem VALOR pergunta oculto; com `-` lê da entrada padrão'],['get ALVO CHAVE','Imprime o valor'],['ls [ALVO|PROJETO]','Lista projetos, ambientes ou variáveis. `--show` mostra os valores; `--json` dá saída para scripts'],['rm ALVO CHAVE','Remove uma variável (vai para a lixeira)'],['rmenv ALVO','Remove um ambiente, ou o projeto inteiro se só PROJETO; pede confirmação']]),
C('ferrolho set loja/staging API_KEY            # pergunta o valor, sem mostrar\nferrolho ls loja/staging --show              # confere os valores\nferrolho rm loja/staging API_KEY'),
TIP('Evite escrever o valor direto no comando (`ferrolho set ALVO CHAVE segredo`): ele fica salvo no histórico do terminal. Omita o valor ou use `-` com a entrada padrão.'),
]},
{'id':'run','title':'Usar as variáveis nos seus programas','items':[
P('O **`run`** inicia um programa já com as variáveis do ambiente, **sem criar nenhum arquivo `.env` no disco**. É a forma mais segura de usar:'),
C('ferrolho run meuapp/production -- npm start\nferrolho run meuapp/production -- python manage.py migrate'),
P('Tudo depois do `--` é o comando a executar. Se você já tem um `.env`, importe-o uma vez e depois apague o arquivo:'),
C('ferrolho import meuapp/production .env\nferrolho export meuapp/production > .env        # gera .env (cuidado: texto puro)\nferrolho export meuapp/production --json        # JSON, bom para scripts'),
P('Em scripts, a entrada padrão evita expor o valor:'),
C('echo "$TOKEN" | ferrolho set meuapp/production API_TOKEN -\nferrolho export meuapp/production --json | jq \'keys\''),
TIP('Os comandos precisam da senha mestra, então scripts totalmente automáticos (sem ninguém digitando) não são suportados de propósito: é isso que mantém o cofre seguro.'),
]},
{'id':'secrets','title':'Segredos livres: tokens, chaves e notas','items':[
P('Para o que não é "variável de ambiente" (chaves SSH, certificados, tokens, notas de várias linhas), use `secret`, que é por **projeto**:'),
C('ferrolho secret set meuapp deploy-key - < ~/.ssh/id_ed25519   # lê de um arquivo\nferrolho secret get meuapp deploy-key\nferrolho secret ls meuapp\nferrolho secret rm meuapp deploy-key'),
P('Para itens com campos (login, cartão…), anexos e código de 2 etapas, use a interface. No CLI, o código de 2 etapas sai com `ferrolho totp PROJETO NOME`.'),
]},
{'id':'gen','title':'Gerar senhas e trocar a senha mestra','items':[
C('ferrolho gen                 # senha forte de 24 caracteres\nferrolho gen 32 --no-symbols   # 32 caracteres só com letras e números\nferrolho passwd                # troca a senha mestra'),
P('A nova senha mestra precisa ser forte (o Ferrolho recusa senhas fracas).'),
]},
{'id':'hosting','title':'Render e conectores de hospedagem','items':[
P('Guarde o token da plataforma uma vez; ele fica **dentro do cofre**, criptografado:'),
C('ferrolho render key "Meu Workspace"      # cola a API key do Render\nferrolho render import-all                 # traz todos os serviços (não altera o Render)'),
C('ferrolho connector list                  # Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io, GitHub Actions\nferrolho connector token vercel "Minha conta"\nferrolho connector services vercel\nferrolho connector link meuapp/production vercel meu-site'),
P('Depois de ligar um ambiente a um serviço, o ciclo é sempre o mesmo: **compare**, **traga** ou **envie**:'),
C('ferrolho render diff meuapp/production     # só nomes de chaves, nunca valores\nferrolho render pull meuapp/production     # Render → cofre\nferrolho render push meuapp/production     # cofre → Render (SUBSTITUI as variáveis do serviço)\nferrolho connector push meuapp/production  # só adiciona e altera, nunca apaga'),
TIP('Sempre rode `diff` antes de `push`. No Render o `push` substitui tudo o que existe lá; nos outros conectores só adiciona e altera.'),
]},
{'id':'share','title':'Enviar e receber segredos com segurança','items':[
P('Para pedir ou mandar um segredo sem expô-lo no WhatsApp ou e-mail, ele vai **criptografado dentro de um arquivo**, que só o destinatário consegue abrir:'),
P('**Quem vai receber** mostra o próprio endereço e o envia (o endereço é público e pode ir por WhatsApp):'),
C('ferrolho share address        # imprime algo como ferrolho1abc…'),
P('**Quem vai enviar** cria o arquivo para aquele endereço (nem precisa de cofre) e manda o arquivo:'),
C('ferrolho send --to ferrolho1abc… --name SENHA_BANCO --note "para a Ana" --out segredo.ferrolho'),
P('**Quem recebeu** abre o arquivo e já guarda no cofre:'),
C('ferrolho receive segredo.ferrolho meuapp --name SENHA_BANCO'),
]},
{'id':'security','title':'Segurança extra','items':[
T([['keyfile new ARQ | enable ARQ | disable','Arquivo-chave: segundo fator além da senha. Depois use `--keyfile ARQ` (ou `FERROLHO_KEYFILE`) nos comandos'],['recovery create | remove','Chave de recuperação para imprimir e guardar fora do computador'],['recovery split N K CHAVE','Divide a chave em N partes; quaisquer K recuperam o cofre'],['recover | recovery-combine PARTE…','Recupera o acesso (com a chave ou com K partes) e define nova senha'],['touchid on|off|status','Destravar com Touch ID (macOS)'],['trash list|restore ID|purge ID|empty','Lixeira: itens apagados ficam 30 dias'],['health','Senhas fracas, repetidas, antigas e prestes a vencer (sem mostrar valores)'],['audit','Histórico de ações (nunca grava valores)']]),
TIP('Guarde a chave de recuperação longe do computador. Sem a senha, sem o arquivo-chave e sem a chave de recuperação, ninguém consegue abrir o cofre, nem nós.'),
]},
{'id':'backup','title':'Backups e importação de outros gerenciadores','items':[
C('ferrolho backup ~/Dropbox/cofre.bak          # cópia (já criptografada) para onde quiser\nferrolho backup now                         # backup em ~/.ferrolho/backups\nferrolho backup list\nferrolho backup verify ~/Dropbox/cofre.bak  # prova que abre com a senha'),
C('ferrolho import-from bitwarden.json --project Importados\nferrolho import-from --format csv senhas.csv'),
TIP('Depois de importar, apague o arquivo exportado: ele contém as senhas em texto puro.'),
]},
{'id':'trouble','title':'Problemas comuns','items':[
T([['command not found: ferrolho','O programa não está no PATH. Rode pela pasta dele (`./ferrolho`) ou copie para uma pasta do PATH'],['senha incorreta','Digite com calma (não aparece na tela). Muitas tentativas seguidas ativam uma espera'],['pede arquivo-chave','O cofre exige o segundo fator: `ferrolho --keyfile ARQ comando`'],['cofre não encontrado','Rode `ferrolho init`, ou aponte o cofre certo com `--vault`'],['apaguei sem querer','`ferrolho trash list` e `ferrolho trash restore ID` (30 dias)']]),
P('Para ver todos os comandos a qualquer momento: `ferrolho help`.'),
]},
]
en=[
{'id':'start','title':'Before you start','items':[
P('Ferrolho has two ways to use the **same vault**: the interface (`ferrolho ui` or the app) and the command line (CLI). Whatever you save in one shows up in the other.'),
P('**Opening a terminal:** on a Mac, the *Terminal* app; on Windows, *PowerShell*; on Linux, your distribution\'s terminal. You type the commands below there and press Enter. If `ferrolho` is not found, run it from the folder where it lives (`./ferrolho` on Mac/Linux, `.\\ferrolho.exe` on Windows) or see *Use it from anywhere* under installation.'),
P('**A command always looks like:** `ferrolho COMMAND ARGUMENTS`. Many commands take a **TARGET**, which is `project/environment` (e.g. `myapp/production`). If you give only the project, the environment is `default`.'),
P('**Master password:** asked in the terminal on every command (or Touch ID, if enabled). What you type does not appear on screen, which is normal. For safety there is no environment variable holding the password.'),
P('**A different vault:** put `--vault PATH` before the command, or set `FERROLHO_VAULT`. The default vault is `~/.ferrolho/vault.db`.'),
C('ferrolho --vault ~/work.db ls'),
]},
{'id':'first','title':'First steps in 2 minutes','items':[
P('1. Create the vault (first time only). It asks for and confirms the master password:'),
C('ferrolho init'),
P('2. Store your first variable. With no value in the command, Ferrolho asks for it without echoing:'),
C('ferrolho set myapp/production DATABASE_URL'),
P('3. Read it back and list things:'),
C('ferrolho get myapp/production DATABASE_URL\nferrolho ls                      # projects\nferrolho ls myapp                # environments of the project\nferrolho ls myapp/production     # variables (values hidden)'),
P('4. Prefer the interface? `ferrolho ui` opens it in the browser (or use the double-click app).'),
]},
{'id':'vars','title':'Everyday variables','items':[
T([['set TARGET KEY [VALUE]','Create or update. Without VALUE it asks hidden; `-` reads from standard input'],['get TARGET KEY','Print the value'],['ls [TARGET|PROJECT]','List projects, environments or variables. `--show` reveals values; `--json` is for scripts'],['rm TARGET KEY','Remove a variable (goes to the trash)'],['rmenv TARGET','Remove an environment, or the whole project if only PROJECT; asks to confirm']]),
C('ferrolho set shop/staging API_KEY            # asks for the value, hidden\nferrolho ls shop/staging --show              # check the values\nferrolho rm shop/staging API_KEY'),
TIP('Avoid typing the value in the command (`ferrolho set TARGET KEY secret`): it is kept in your terminal history. Omit the value or use `-` with standard input.'),
]},
{'id':'run','title':'Using the variables in your programs','items':[
P('**`run`** starts a program already carrying the environment\'s variables, **without writing any `.env` file to disk**. It is the safest way to use them:'),
C('ferrolho run myapp/production -- npm start\nferrolho run myapp/production -- python manage.py migrate'),
P('Everything after `--` is the command to run. If you already have a `.env`, import it once and then delete the file:'),
C('ferrolho import myapp/production .env\nferrolho export myapp/production > .env        # writes .env (careful: plain text)\nferrolho export myapp/production --json        # JSON, good for scripts'),
P('In scripts, standard input avoids exposing the value:'),
C('echo "$TOKEN" | ferrolho set myapp/production API_TOKEN -\nferrolho export myapp/production --json | jq \'keys\''),
TIP('Commands need the master password, so fully unattended scripts (nobody typing) are intentionally unsupported: that is what keeps the vault safe.'),
]},
{'id':'secrets','title':'Free-form secrets: tokens, keys and notes','items':[
P('For things that are not "environment variables" (SSH keys, certificates, tokens, multi-line notes) use `secret`, which is per **project**:'),
C('ferrolho secret set myapp deploy-key - < ~/.ssh/id_ed25519   # read from a file\nferrolho secret get myapp deploy-key\nferrolho secret ls myapp\nferrolho secret rm myapp deploy-key'),
P('For items with fields (login, card…), attachments and 2-step codes use the interface. On the CLI, the 2-step code comes from `ferrolho totp PROJECT NAME`.'),
]},
{'id':'gen','title':'Generating passwords and changing the master password','items':[
C('ferrolho gen                 # strong 24-character password\nferrolho gen 32 --no-symbols   # 32 characters, letters and digits only\nferrolho passwd                # change the master password'),
P('The new master password must be strong (Ferrolho refuses weak ones).'),
]},
{'id':'hosting','title':'Render and hosting connectors','items':[
P('Store the platform token once; it lives **inside the vault**, encrypted:'),
C('ferrolho render key "My Workspace"       # paste the Render API key\nferrolho render import-all                 # bring in every service (does not change Render)'),
C('ferrolho connector list                  # Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io, GitHub Actions\nferrolho connector token vercel "My account"\nferrolho connector services vercel\nferrolho connector link myapp/production vercel my-site'),
P('Once an environment is linked to a service the cycle is always the same: **compare**, **pull** or **push**:'),
C('ferrolho render diff myapp/production     # key names only, never values\nferrolho render pull myapp/production     # Render → vault\nferrolho render push myapp/production     # vault → Render (REPLACES the service\'s variables)\nferrolho connector push myapp/production  # only adds and changes, never deletes'),
TIP('Always run `diff` before `push`. On Render `push` replaces everything there; other connectors only add and change.'),
]},
{'id':'share','title':'Sending and receiving secrets safely','items':[
P('To ask for or send a secret without exposing it on WhatsApp or email, it travels **encrypted inside a file** that only the recipient can open:'),
P('**The recipient** shows their own address and sends it (the address is public and can go over WhatsApp):'),
C('ferrolho share address        # prints something like ferrolho1abc…'),
P('**The sender** creates the file for that address (no vault needed) and sends the file:'),
C('ferrolho send --to ferrolho1abc… --name BANK_PASSWORD --note "for Ana" --out secret.ferrolho'),
P('**The recipient** opens the file and stores it in the vault:'),
C('ferrolho receive secret.ferrolho myapp --name BANK_PASSWORD'),
]},
{'id':'security','title':'Extra security','items':[
T([['keyfile new FILE | enable FILE | disable','Key file: a second factor besides the password. Afterwards use `--keyfile FILE` (or `FERROLHO_KEYFILE`) on commands'],['recovery create | remove','Recovery key to print and keep away from the computer'],['recovery split N K KEY','Split the key into N shares; any K recover the vault'],['recover | recovery-combine SHARE…','Regain access (with the key or K shares) and set a new password'],['touchid on|off|status','Unlock with Touch ID (macOS)'],['trash list|restore ID|purge ID|empty','Trash: deleted items stay 30 days'],['health','Weak, reused, old and expiring passwords (values never shown)'],['audit','Action history (never records values)']]),
TIP('Keep the recovery key away from the computer. Without the password, the key file and the recovery key, nobody can open the vault, not even us.'),
]},
{'id':'backup','title':'Backups and importing from other managers','items':[
C('ferrolho backup ~/Dropbox/vault.bak          # copy (already encrypted) wherever you like\nferrolho backup now                         # backup into ~/.ferrolho/backups\nferrolho backup list\nferrolho backup verify ~/Dropbox/vault.bak  # proves it opens with the password'),
C('ferrolho import-from bitwarden.json --project Imported\nferrolho import-from --format csv passwords.csv'),
TIP('After importing, delete the exported file: it holds the passwords in plain text.'),
]},
{'id':'trouble','title':'Common problems','items':[
T([['command not found: ferrolho','The program is not on your PATH. Run it from its folder (`./ferrolho`) or copy it to a PATH folder'],['wrong password','Type slowly (nothing shows on screen). Many attempts in a row trigger a wait'],['asks for a key file','The vault requires the second factor: `ferrolho --keyfile FILE command`'],['vault not found','Run `ferrolho init`, or point to the right vault with `--vault`'],['I deleted by mistake','`ferrolho trash list` then `ferrolho trash restore ID` (30 days)']]),
P('To see every command at any time: `ferrolho help`.'),
]},
]

I=lambda src,alt:{'t':'img','src':src,'alt':alt}
ui_pt=[
{'id':'u-first','title':'Primeiro acesso: criar e abrir o cofre','items':[
P('Ao abrir o Ferrolho pela primeira vez, você cria o cofre. A **senha mestra** protege tudo e **não pode ser recuperada** se for esquecida (a menos que você crie uma chave de recuperação, veja a seção 10). Prefira uma **frase longa**: o medidor mostra a força e o Ferrolho **recusa senhas fracas**.'),
I('setup','Tela de criação do cofre'),
P('Marque **Exigir arquivo-chave** se quiser um segundo fator: além da senha, o cofre só abre com um arquivo que o Ferrolho gera e baixa para você. Guarde esse arquivo em outro lugar.'),
P('Nas próximas vezes aparece a tela de entrada. Digite a senha (e escolha o arquivo-chave, se houver) ou use o **Touch ID** no Mac. Se você tiver mais de um cofre, escolha qual abrir no seletor. **Esqueci a senha** leva à recuperação por chave.'),
I('unlock','Tela de entrada com arquivo-chave e Touch ID'),
TIP('O cofre **trava sozinho** após 10 minutos sem uso, e também quando a tela do Mac bloqueia ou o computador dorme.'),
]},
{'id':'u-home','title':'Tela inicial: seus projetos em cards','items':[
P('Cada **projeto** é um card, com a quantidade de ambientes, variáveis e segredos, e um selo verde quando há ambientes **conectados a uma hospedagem**. Os projetos que vêm do Render ou de conectores ficam agrupados por **workspace**.'),
I('home','Tela inicial com projetos em cards'),
P('No topo: **Novo projeto** cria um projeto vazio, e **Importar** traz os serviços de todos os conectores ativos (veja a seção 6). A barra superior, sempre visível, leva a **Conectores, Enviar, Auditoria, Gerador, Guia, Configurações** e **Travar**. A busca filtra os cards; para buscar dentro de tudo, use **⌘K**.'),
]},
{'id':'u-project','title':'Dentro de um projeto','items':[
P('Clique num card. Os **ambientes** (ou serviços) e **Segredos e notas** são **abas**; **Novo ambiente** fica à direita das abas. A trilha no topo (*Projetos › Workspace › Projeto*) volta ao início.'),
I('project','Listagem de variáveis de um ambiente com painel de detalhes'),
P('Cada linha mostra o **nome**, o **valor oculto** e quando foi alterado. O 👁 mostra ou oculta o valor, e o ícone de copiar copia (a área de transferência é limpa depois do tempo definido em Configurações). **Filtrar** procura pelo nome. **Nova variável** abre o editor, com o botão *Gerar* para criar um valor forte; valores de várias linhas são aceitos.'),
P('O menu **⋯** do ambiente tem: ligar a uma hospedagem, importar `.env`, exportar `.env` e excluir. Quando o ambiente está ligado a uma hospedagem, aparecem **Ver diferenças**, **Atualizar da hospedagem** e **Enviar à hospedagem**.'),
]},
{'id':'u-detail','title':'Painel de detalhes e histórico','items':[
P('Clicar numa linha abre o painel à direita: o valor (mostrar/copiar), o **tipo**, as datas e o número de versões. Depois de mostrar o valor aparece o **Histórico**, onde cada versão antiga pode ser vista, copiada ou **restaurada**. O ✏️ edita e a lixeira apaga (o item vai para a Lixeira por 30 dias).'),
TIP('Mostrar um valor sensível pode pedir a sua senha de novo, mesmo com o cofre aberto. É uma proteção contra quem se sentar ao computador desbloqueado.'),
]},
{'id':'u-secrets','title':'Segredos e notas: tipos, etiquetas, 2 etapas e anexos','items':[
P('Em **Segredos e notas** fica tudo que não é variável de ambiente. Cada item tem um **tipo**: Login, Cartão, Identidade, Chave SSH, Licença ou Nota segura. Cada tipo já traz campos prontos (usuário, URL, validade…), e você pode criar os seus, inclusive **campos ocultos**.'),
I('secrets','Segredos com tipos, favoritos, etiquetas, campos e código de 2 etapas'),
P('⭐ **Favoritos** ficam no topo da lista. **Etiquetas** (ex.: *finanças*, *infra*) ajudam a filtrar; o campo Filtrar também procura por etiqueta e tipo. Um **!** laranja avisa que o item pede troca ou está para vencer.'),
P('Para editar tudo isso, clique em **Detalhes** no painel:'),
I('edit','Editor de detalhes do item'),
P('Aqui você escolhe o **tipo**, as **etiquetas**, marca como **favorito**, edita os **campos**, cola a chave do app autenticador em **TOTP** (o código de 6 dígitos aparece no painel, com contagem regressiva), define **Lembrar de trocar a cada N dias** e uma data de **expiração**. Os **anexos** (até 5 arquivos de 1 MiB por item) são adicionados no painel de detalhes.'),
]},
{'id':'u-conn','title':'Conectores de hospedagem e importação','items':[
P('Em **Conectores** você escolhe quais plataformas o Ferrolho pode acessar: Render, Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io e GitHub Actions. Um conector **desligado nunca conecta**. Para ligar um, abra o card, crie o token na plataforma (o botão leva até lá) e cole no Ferrolho; o token fica **dentro do cofre**, criptografado.'),
I('conn','Tela de conectores'),
P('Com a conta adicionada, você **lista os serviços** e **importa tudo** (menos Fly.io e GitHub Actions, que só aceitam envio). Para ligar um ambiente a um serviço, use o menu **⋯** do ambiente. Depois é sempre o mesmo ciclo: **Ver diferenças** (só nomes de chaves), **Atualizar** (traz para o cofre) e **Enviar** (leva ao serviço; nos conectores novos só adiciona e altera, no Render substitui tudo).'),
P('O botão **Importar** da tela inicial faz a importação de uma vez em todos os conectores ativos:'),
I('import','Importar dos conectores ativos'),
P('Há também a importação de **outros gerenciadores** (Bitwarden, 1Password, Chrome/Edge/Brave, LastPass, KeePass) em **Configurações → Importar de outro gerenciador**: escolha o formato (ou deixe detectar), cole ou escolha o arquivo e informe o projeto para itens sem pasta. Duplicados são ignorados. Apague o arquivo exportado depois: ele tem senhas em texto puro.'),
]},
{'id':'u-share','title':'Enviar e receber segredos com segurança','items':[
P('Para trocar um segredo sem expô-lo no WhatsApp ou e-mail, clique em **Enviar** na barra superior. O segredo viaja **criptografado dentro de um arquivo** que só o destinatário consegue abrir.'),
I('share','Enviar e receber segredos'),
P('**Para receber:** copie o seu **endereço** (`ferrolho1…`, pode ir por WhatsApp) e mande a quem vai enviar. Quando chegar o arquivo, cole o conteúdo (ou escolha o arquivo), informe o projeto e clique em Receber.'),
P('**Para enviar:** cole o endereço do destinatário, dê um nome e o valor, e baixe ou copie o arquivo criptografado. Não precisa nem de cofre para enviar, e é possível acrescentar uma nota.'),
]},
{'id':'u-health','title':'Saúde do cofre e lembretes','items':[
P('Em **Configurações → Saúde do cofre** o Ferrolho lista, **sem mostrar valores**, as senhas **fracas**, as **repetidas** em vários itens, as **antigas** (sem troca há muito tempo) e os itens **expirando**. Clicar num item leva até ele.'),
I('health','Relatório de saúde do cofre'),
P('**Verificar vazamentos** consulta o serviço Have I Been Pwned. Só os 5 primeiros caracteres do hash de cada senha saem do computador, e a verificação só roda quando você clica. Ela testa os itens do tipo **Login**.'),
]},
{'id':'u-trash','title':'Lixeira e backups','items':[
P('Tudo que você apaga vai para a **Lixeira** e fica 30 dias. Em **Configurações → Lixeira** dá para **restaurar**, apagar definitivamente ou esvaziar.'),
I('trash','Lixeira'),
P('Os **backups automáticos** são cópias criptografadas do cofre, em `~/.ferrolho/backups`, com rotação (por padrão a cada 24 h, mantendo as 10 últimas; ajustável). **Fazer backup agora** cria um na hora e **Verificar** prova que um backup abre com a senha, sem alterar nada.'),
I('backups','Backups'),
]},
{'id':'u-settings','title':'Configurações, segurança e vários cofres','items':[
I('settings','Tela de configurações'),
P('**Aparência:** tema (automático, claro, escuro) e idioma (português/inglês). **Área de transferência:** após quantos segundos limpar o que você copiou (10, 30, 60 ou nunca).'),
P('**Cofres:** alterne entre cofres (arquivos `.db` em `~/.ferrolho/`) ou crie um novo informando o nome.'),
P('**Segurança:** ative ou desative o **arquivo-chave** (segundo fator) e gerencie a **chave de recuperação**: uma chave longa (`FRK1-…`) mostrada **uma única vez** para você imprimir e guardar longe do computador. Se perder a senha ou o arquivo-chave, ela reabre o cofre (*Esqueci a senha* na tela de entrada). Ela também pode ser **dividida entre pessoas de confiança**: de N partes, quaisquer K recuperam o cofre.'),
TIP('Sem a senha, sem o arquivo-chave e sem a chave de recuperação, ninguém abre o cofre, nem nós. Guarde pelo menos uma das alternativas com cuidado.'),
]},
{'id':'u-tools','title':'Busca global, gerador e auditoria','items':[
P('**⌘K** (Mac) ou **Ctrl+K** abre a busca global: projetos, ambientes e nomes de variáveis. As setas navegam e Enter abre.'),
I('palette','Busca global'),
P('O **Gerador** cria senhas fortes (tamanho de 8 a 64, com ou sem símbolos) e copia com um clique.'),
I('generator','Gerador de senhas'),
P('A **Auditoria** mostra quem fez o quê e quando: leituras, alterações, importações e envios. **Nunca grava os valores.**'),
I('audit','Auditoria'),
]},
]
ui_en=[
{'id':'u-first','title':'First access: creating and opening the vault','items':[
P('The first time you open Ferrolho you create the vault. The **master password** protects everything and **cannot be recovered** if forgotten (unless you create a recovery key, see section 10). Prefer a **long phrase**: the meter shows its strength and Ferrolho **refuses weak passwords**.'),
I('setup','Vault creation screen'),
P('Tick **Require a key file** for a second factor: besides the password, the vault only opens with a file that Ferrolho generates and downloads for you. Keep that file somewhere else.'),
P('Next time you see the unlock screen. Type the password (and choose the key file, if any) or use **Touch ID** on a Mac. If you have more than one vault, pick which to open in the selector. **I forgot the password** leads to key recovery.'),
I('unlock','Unlock screen with key file and Touch ID'),
TIP('The vault **locks itself** after 10 minutes idle, and also when the Mac screen locks or the computer sleeps.'),
]},
{'id':'u-home','title':'Home: your projects as cards','items':[
P('Each **project** is a card showing the number of environments, variables and secrets, with a green badge when there are environments **connected to a host**. Projects that come from Render or connectors are grouped by **workspace**.'),
I('home','Home screen with project cards'),
P('At the top: **New project** creates an empty project, and **Import** brings in the services of every active connector (see section 6). The always-visible top bar leads to **Connectors, Share, Audit, Generator, Guide, Settings** and **Lock**. Search filters the cards; to search inside everything use **⌘K**.'),
]},
{'id':'u-project','title':'Inside a project','items':[
P('Click a card. The **environments** (or services) and **Secrets & notes** are **tabs**; **New environment** sits to the right of the tabs. The breadcrumb at the top (*Projects › Workspace › Project*) goes back home.'),
I('project','List of an environment\'s variables with the details panel'),
P('Each row shows the **name**, the **hidden value** and when it changed. 👁 shows or hides the value, and the copy icon copies it (the clipboard is cleared after the time set in Settings). **Filter** searches by name. **New variable** opens the editor, with a *Generate* button for a strong value; multi-line values are accepted.'),
P('The environment\'s **⋯** menu has: link to a host, import `.env`, export `.env` and delete. When the environment is linked to a host, **View differences**, **Update from host** and **Push to host** appear.'),
]},
{'id':'u-detail','title':'Details panel and history','items':[
P('Clicking a row opens the panel on the right: the value (show/copy), the **type**, dates and number of versions. After showing the value the **History** appears, where each old version can be viewed, copied or **restored**. ✏️ edits and the bin deletes (the item goes to the Trash for 30 days).'),
TIP('Showing a sensitive value may ask for your password again, even with the vault open. It protects against someone sitting at an unlocked computer.'),
]},
{'id':'u-secrets','title':'Secrets & notes: types, tags, 2-step codes and attachments','items':[
P('**Secrets & notes** holds everything that is not an environment variable. Each item has a **type**: Login, Card, Identity, SSH key, License or Secure note. Each type comes with ready-made fields (username, URL, expiry…), and you can add your own, including **hidden fields**.'),
I('secrets','Secrets with types, favorites, tags, fields and 2-step code'),
P('⭐ **Favorites** stay at the top of the list. **Tags** (e.g. *finance*, *infra*) help filtering; the Filter box also searches tags and type. An orange **!** warns that the item is due for change or about to expire.'),
P('To edit all this, click **Details** in the panel:'),
I('edit','Item details editor'),
P('Here you choose the **type** and **tags**, mark it as a **favorite**, edit the **fields**, paste the authenticator key in **TOTP** (the 6-digit code shows in the panel with a countdown), set **Remind to change every N days** and an **expiry** date. **Attachments** (up to 5 files of 1 MiB per item) are added in the details panel.'),
]},
{'id':'u-conn','title':'Hosting connectors and importing','items':[
P('In **Connectors** you choose which platforms Ferrolho may access: Render, Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io and GitHub Actions. A **disabled connector never connects**. To enable one, open its card, create the token on the platform (the button takes you there) and paste it into Ferrolho; the token stays **inside the vault**, encrypted.'),
I('conn','Connectors screen'),
P('With the account added you can **list services** and **import everything** (except Fly.io and GitHub Actions, which only accept sending). To link an environment to a service, use the environment\'s **⋯** menu. Then the cycle is always the same: **View differences** (key names only), **Update** (bring into the vault) and **Push** (send to the service; on the newer connectors it only adds and changes, on Render it replaces everything).'),
P('The **Import** button on the home screen imports from every active connector at once:'),
I('import','Import from active connectors'),
P('There is also importing from **other managers** (Bitwarden, 1Password, Chrome/Edge/Brave, LastPass, KeePass) under **Settings → Import from another manager**: pick the format (or let it detect), paste or choose the file and name the project for items without a folder. Duplicates are skipped. Delete the exported file afterwards: it holds plain-text passwords.'),
]},
{'id':'u-share','title':'Sending and receiving secrets safely','items':[
P('To exchange a secret without exposing it on WhatsApp or email, click **Share** in the top bar. The secret travels **encrypted inside a file** that only the recipient can open.'),
I('share','Send and receive secrets'),
P('**To receive:** copy your **address** (`ferrolho1…`, can go over WhatsApp) and send it to the sender. When the file arrives, paste its content (or choose the file), name the project and click Receive.'),
P('**To send:** paste the recipient\'s address, give a name and the value, and download or copy the encrypted file. You do not even need a vault to send, and you can add a note.'),
]},
{'id':'u-health','title':'Vault health and reminders','items':[
P('Under **Settings → Vault health** Ferrolho lists, **without showing values**, the **weak** passwords, those **reused** across items, the **old** ones (not changed for a long time) and items **expiring**. Clicking an item takes you to it.'),
I('health','Vault health report'),
P('**Check for breaches** queries Have I Been Pwned. Only the first 5 characters of each password hash leave the computer, and the check runs only when you click. It tests **Login** items.'),
]},
{'id':'u-trash','title':'Trash and backups','items':[
P('Everything you delete goes to the **Trash** for 30 days. Under **Settings → Trash** you can **restore**, delete permanently or empty it.'),
I('trash','Trash'),
P('**Automatic backups** are encrypted copies of the vault in `~/.ferrolho/backups` with rotation (by default every 24 h, keeping the last 10; adjustable). **Back up now** makes one immediately and **Verify** proves a backup opens with the password, changing nothing.'),
I('backups','Backups'),
]},
{'id':'u-settings','title':'Settings, security and multiple vaults','items':[
I('settings','Settings screen'),
P('**Appearance:** theme (auto, light, dark) and language (Portuguese/English). **Clipboard:** after how many seconds to clear what you copied (10, 30, 60 or never).'),
P('**Vaults:** switch between vaults (`.db` files in `~/.ferrolho/`) or create a new one by giving it a name.'),
P('**Security:** enable or disable the **key file** (second factor) and manage the **recovery key**: a long key (`FRK1-…`) shown **only once** for you to print and keep away from the computer. If you lose the password or key file, it reopens the vault (*I forgot the password* on the unlock screen). It can also be **split among trusted people**: out of N shares, any K recover the vault.'),
TIP('Without the password, the key file and the recovery key, nobody can open the vault, not even us. Keep at least one of the alternatives safe.'),
]},
{'id':'u-tools','title':'Global search, generator and audit','items':[
P('**⌘K** (Mac) or **Ctrl+K** opens global search: projects, environments and variable names. Arrows navigate and Enter opens.'),
I('palette','Global search'),
P('The **Generator** creates strong passwords (length 8 to 64, with or without symbols) and copies with one click.'),
I('generator','Password generator'),
P('The **Audit** shows who did what and when: reads, changes, imports and sends. **It never records values.**'),
I('audit','Audit log'),
]},
]
