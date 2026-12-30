'use strict';
// Ferrolho UI. All DOM is built with createElement/textContent to rule out XSS. The only innerHTML are the QR codes
// (our own generator's SVG: numbers and paths only); xss_test.go fails if any other HTML sink is added.

// ---------------------------------------------------------------- i18n
const I18N = {
  pt: {
    unlockTitle: 'Destravar cofre', unlockSub: 'Digite sua senha mestra para continuar.',
    setupTitle: 'Bem-vindo ao Ferrolho', setupSub: 'Crie uma senha mestra. Ela protege tudo e não pode ser recuperada se for esquecida. Prefira uma frase longa.',
    password: 'Senha mestra', repeat: 'Repita a senha', createVault: 'Criar cofre', unlock: 'Destravar', touch: 'Usar Touch ID', or: 'ou',
    mismatch: 'As senhas não conferem', reauthTitle: 'Confirme que é você', reauthSub: 'Por segurança, digite a senha mestra para ver valores.', confirm: 'Confirmar', pwWeak: ['Use pelo menos 12 caracteres (de preferência uma frase longa).', 'Misture maiúsculas, minúsculas, números e símbolos, ou use uma frase com 16+ caracteres.', 'Muito repetida ou previsível.', 'Contém uma senha muito comum.'], cancelled: 'Cancelado', idle: 'Cofre travado por inatividade.', locked: 'Cofre travado',
    search: 'Buscar…', importFromRender: 'Importar do Render', projects: 'Projetos', newProject: 'Novo projeto', newEnv: 'Novo ambiente', secretsNotes: 'Segredos e notas',
    lock: 'Travar cofre', audit: 'Auditoria', generator: 'Gerador de senhas', render: 'Render', theme: 'Alternar tema', language: 'English',
    vars: 'variáveis', secretsCount: 'segredos', newVar: 'Nova variável', newSecret: 'Novo segredo', importEnv: 'Importar .env', exportEnv: 'Exportar .env',
    filter: 'Filtrar…', name: 'Nome', value: 'Valor', updated: 'Atualizada', save: 'Salvar', cancel: 'Cancelar', close: 'Fechar', del: 'Excluir',
    edit: 'Editar', copy: 'Copiar', copied: 'Copiado', clearsIn: ' — limpa em {s}s', saved: 'Salvo', show: 'Mostrar', hide: 'Ocultar',
    history: 'Histórico', restore: 'Restaurar', versions: 'versões', current: 'atual', details: 'Detalhes', revealHint: 'Mostre o valor para ver o histórico de versões.',
    emptyVars: 'Nada aqui ainda', emptyVarsHelp: 'Adicione um item ou importe de um arquivo .env.', noMatch: 'Nada encontrado',
    welcomeTitle: 'Seu cofre está vazio', welcomeText: 'Conecte sua conta do Render para trazer as variáveis de todos os serviços de uma vez, ou crie um projeto manualmente.',
    connectRender: 'Conectar ao Render', pick: 'Escolha um ambiente na barra lateral', pickHelp: 'Ou use ⌘K para buscar qualquer variável.',
    projectName: 'Nome do projeto', envName: 'Nome do ambiente', create: 'Criar',
    confirmTitle: 'Tem certeza?', confirmDelVar: 'Excluir {name}? Esta ação não pode ser desfeita.', confirmDelEnv: 'Excluir o ambiente {name} e todas as suas variáveis?',
    confirmDelProject: 'Excluir o projeto {name} com todos os ambientes e segredos?', confirmDelKey: 'Remover esta API key do cofre?',
    renderLinked: 'Render', renderNone: 'Não ligado ao Render', link: 'Ligar a serviço', pull: 'Atualizar do Render', push: 'Enviar ao Render', diff: 'Ver diferenças',
    noDiff: 'Sem diferenças — tudo igual ao Render.', diffAdded: 'Novas', diffChanged: 'Alteradas', diffRemoved: 'Serão removidas do Render',
    pushWarn: 'Isto SUBSTITUI todas as variáveis do serviço no Render pelas do cofre. As marcadas em vermelho serão removidas.', pushTarget: 'Destino',
    shareTitle: 'Enviar e receber segredos', shareHelp: 'Troque segredos sem expô-los no WhatsApp: quem envia criptografa para o SEU endereço e só o seu Ferrolho consegue abrir.',
    shMy: 'Meu endereço de recebimento', shMyHint: 'Pode mandar este endereço por qualquer canal: ele só serve para trancar, nunca para abrir. Confirme a impressão digital por voz.', shFp: 'Impressão digital',
    shNoteShow: 'Mostrar a observação do remetente', shPvTitle: 'Confira antes de gravar', shPvDest: 'Destino', shPvName: 'Nome', shPvSender: 'Nome sugerido pelo remetente', shPvNewProj: 'projeto novo', shPvUnverified: 'A autoria não é verificada: qualquer pessoa com o seu endereço público pode ter criado esta mensagem. Só grave se você a esperava.', shPvExists: 'Já existe um item com esse nome neste destino. Substituir mantém o valor antigo no histórico. Ou mude o nome acima e confira de novo.', shPvSave: 'Gravar', shPvReplace: 'Substituir', shPvRecheck: 'Conferir com o nome acima', shPvChanged: 'O destino mudou desde a conferência. Confira de novo.', shPvVar: 'variável', shPvSecret: 'segredo', shRecv: 'Receber um segredo', shRecvHint: 'Cole o conteúdo do arquivo .ferrolho ou escolha o arquivo.', shPaste: 'Cole aqui o texto -----BEGIN FERROLHO SECRET-----…', shFile: 'Escolher arquivo', shProject: 'Guardar no projeto', shName: 'Nome (opcional)', shReceive: 'Conferir e receber', shSaved: 'Segredo guardado como', shNote: 'Observação do remetente:',
    shSend: 'Enviar um segredo', shSendHint: 'Cole o endereço de quem vai receber, digite o segredo e envie o resultado (arquivo ou texto) por qualquer canal.', shTo: 'Endereço do destinatário (ferrolho1…)', shSecretName: 'Nome do segredo', shValue: 'Segredo', shNoteOpt: 'Observação (opcional)', shGen: 'Gerar uma senha nova para enviar', shGenHint: 'A senha é criada e cifrada aqui: não aparece na tela nem passa pela área de transferência.', shGenSave: 'Guardar também uma cópia no meu cofre', shGenSaveHint: 'Sem marcar, nenhuma cópia fica aqui: só o destinatário terá a senha.', shGenProject: 'Projeto da cópia', shGenCopyName: 'Nome da cópia (vazio = nome do segredo)', shGenSaved: 'Cópia guardada em', shGenDone: 'Senha gerada e cifrada para o destinatário.', shSeal: 'Criptografar', shResult: 'Resultado criptografado (pode enviar por WhatsApp)', shDownload: 'Baixar arquivo', shRecipient: 'Destinatário', shEmpty: 'Preencha o projeto e o conteúdo.',
    connectors: 'Conectores', connHelp: 'Escolha quais plataformas de hospedagem o Ferrolho pode acessar. Conectores desligados nunca fazem conexão. Cada um usa um token que fica só no seu cofre criptografado.', connOn: 'Ativado', connOff: 'Desativado', connConfig: 'Configurar', connReadOnly: 'só envia (a plataforma não devolve valores)', connAccounts: 'Contas / tokens', connAddAccount: 'Adicionar token', connLabelPh: 'Rótulo (ex.: Pessoal, Empresa)', connTokenPh: 'Token de acesso', connCreateToken: 'Criar token na plataforma', connServices: 'Serviços', connList: 'Listar serviços', connImportAll: 'Importar todos', connNoAccounts: 'Nenhum token ainda.', connNoServices: 'Nenhum serviço encontrado.', connLinkPick: 'Ligar a qual plataforma?', connLinked: 'Ligado a', connPushNote: 'O envio só adiciona e altera variáveis; nada é apagado no destino.', connRemoteOnly: 'Só no destino (não serão apagadas)', connNoCompare: 'Esta plataforma não devolve valores, então não dá para comparar. Serão enviadas todas as variáveis deste ambiente.', connImported: 'Importado', connNone: 'Nenhum conector ativo. Ative um em Conectores.',
    verTip: 'Clique para verificar se há uma versão nova (conecta ao GitHub)', verChecking: 'Verificando…', verOk: 'Atualizado', verOld: '⬆ Atualizar para', verOldTip: 'Há uma versão nova: clique para baixar para a pasta Downloads', verUnknown: 'Não foi possível comparar as versões (build de desenvolvimento).', verFail: 'Não foi possível verificar.', verDownloading: 'Baixando…', verDownloaded: 'Baixado em {p}. Abra o arquivo para instalar (o hash SHA-256 foi conferido).', verDlFail: 'Não foi possível baixar a atualização.',
    contactTitle: 'Fale com a gente', contactHelp: 'Achou um erro, precisa de um conector novo ou tem uma sugestão? Escreva para este e-mail:', copyEmail: 'Copiar e-mail',
    wsMenu: 'Opções do workspace', wsRename: 'Renomear workspace', wsRenameHelp: 'Se já existir um workspace com esse nome, os dois viram um só.', wsUngroup: 'Desfazer workspace (manter projetos)', wsDelete: 'Excluir workspace e projetos', moveProject: 'Mover para outro workspace', wsDone: 'Workspace atualizado.',
    wsUngroupConfirm: 'Desfazer o workspace «{w}»? Os {n} projetos continuam no cofre, em «Sem workspace».', wsDeleteConfirm: 'Excluir o workspace «{w}» e os {n} projetos dentro dele, com todas as variáveis? Eles vão para a lixeira e podem ser restaurados por 30 dias.', wsDeleted: '{n} projetos enviados para a lixeira.',
    extTitle: 'Extensão do navegador', extIntro: 'A extensão preenche usuário e senha nos sites usando o Ferrolho no seu computador. Nada sai da sua máquina: ela só conversa com este app, e só entrega a senha se o endereço do site for o mesmo que você salvou.',
    extStep1: '1. Instale a extensão', extInstall: 'Baixe o arquivo ferrolho-extension.zip na página de versões do Ferrolho, descompacte, abra chrome://extensions (ou edge://extensions, brave://extensions), ligue o «Modo do desenvolvedor» e clique em «Carregar sem compactação», escolhendo a pasta descompactada.',
    extStep2: '2. Pareie com este app', extPairHelp: 'Gere um código e digite-o no ícone da extensão. O código vale por 2 minutos e funciona uma única vez.', extGen: 'Gerar código de pareamento', extCodeHelp: 'Digite este código na extensão. Expira em {s}s.', extExpired: 'O código expirou.', lanTitle: 'Usar no celular', lanIntro: 'Não é preciso instalar nada no celular: você abre o Ferrolho pelo navegador dele (Safari ou Chrome), com o celular no mesmo Wi-Fi deste computador. O cofre continua aqui e nada fica guardado no celular. Este computador precisa ficar ligado com o Ferrolho aberto. Só aparelhos pareados entram, e ainda com a senha mestra.', lanOffHelp: 'Desligado. Ao ligar, o Ferrolho aceita conexões HTTPS de aparelhos pareados na sua rede Wi-Fi, com acesso restrito (sem exportar, backups, extensão ou configurações de segurança). Desliga ao fechar o app.', lanWifiWarn: 'Use só em Wi-Fi que você controla, nunca em rede pública.', lanTurnOn: 'Ligar acesso pelo celular', lanTurnOff: 'Desligar', lanStep1: '1. Confie no certificado (uma vez)', lanCertHelp: 'No navegador do celular, abra o endereço abaixo (o navegador vai avisar que o certificado não é confiável: é esperado), baixe o certificado e instale-o. iPhone: Ajustes → Perfil baixado → Instalar, depois Ajustes → Geral → Sobre → Ajustes de Confiança de Certificado → ativar. Android: Configurações → Segurança → Instalar certificado → Certificado de CA. Confira se a impressão digital é esta:', lanStep2: '2. Escaneie para parear', lanQr1Help: 'Ou escaneie para abrir esse endereço no celular, sem digitar:', lanGenQr: 'Gerar QR de pareamento', lanScanHelp: 'Escaneie com a câmera do celular. O código vale {s}s e só funciona uma vez.', lanQrName: 'Pelo nome (iPhone)', lanQrIp: 'Pelo IP (se o nome não abrir, comum no Android)', lanExpired: 'O código expirou.', lanPairedOk: 'Aparelho pareado!', lanDevices: 'Aparelhos pareados', egTitle: 'O que pode sair deste computador?', egIntro: 'O Ferrolho nunca acessa a internet por conta própria: só quando você clica em algo que precisa de um serviço externo. Aqui estão os destinos possíveis, o que cada um recebe e o que já foi feito. Esta tela funciona offline.', egNever: 'Nunca sai: a senha mestra, o cofre inteiro, o histórico de valores e os backups.', egStay: 'Fica no seu computador e na sua rede', egStayExt: 'Extensão do navegador (só pelo endereço local deste computador): {n} pareada(s)', egStayLan: 'Acesso pelo celular (só na sua rede Wi-Fi): {s}, {n} aparelho(s) pareado(s)', egStayRemote: 'Acesso remoto (Tailscale, só entre os seus dispositivos): {s}', egOn: 'ligado', egOff: 'desligado', egExternal: 'Pode ir a serviços externos', egOffSvcs: 'Desligados ou sem conta (nada é enviado): {l}', egManual: 'só quando você pede', egAccts: 'contas: {l}', egSends: 'Recebe:', egSendsToken: 'o token da conta (como credencial)', egSendsVars: 'valores das variáveis, só ao enviar (push)', egSendsPrefix: 'os 5 primeiros caracteres do hash SHA-1 da senha (nunca a senha)', egSendsNone: 'nada do seu cofre', egActivity: 'Atividade registrada', egNone: 'Nenhuma operação externa registrada ainda.', egMore: 'Mostrando as {n} mais recentes de {t}.', egActList: 'listar serviços', egActDiff: 'comparar', egActPull: 'importar (pull)', egActPush: 'enviar (push)', egActImport: 'importar tudo', egActCheck: 'verificar', egActDownload: 'baixar', egUserInit: 'você', egExtInit: 'extensão', egFailed: 'falhou', egOkd: 'ok', egCatConnectors: 'Vários conectores', egNote: 'O registro guarda só serviço, ação, horário, quem iniciou e o resultado, dentro do cofre cifrado. Nunca senhas, tokens, valores ou endereços completos.', lanDevTtl: 'Aparelho sem uso por {n} dias deixa de valer e precisa parear de novo.', lanSeen: 'visto {d}', lanDevExpired: 'expirado por falta de uso: pareie de novo', lanCertValid: 'Certificado válido até {d}.', lanCertSoon: 'O certificado vence em {n} dias ({d}). Quando for renovado (ao ligar o acesso nos últimos 30 dias de validade), cada celular precisa instalar e confiar no novo certificado; os aparelhos pareados continuam valendo.', lanCertGone: 'O certificado venceu em {d}. Desligue e ligue o acesso pelo celular para gerar outro; depois, cada celular precisa instalar e confiar nele de novo.', lanNone: 'Nenhum aparelho pareado ainda.', lanRevoke: 'Remover', lanRevokeAsk: 'Remover «{n}»? Ele volta para a tela de pareamento.', relTitle: 'Histórico de versões', relNewTitle: 'Novidades da versão {v}', relHistory: 'Ver histórico completo', relNone: 'Nenhuma nota de lançamento disponível.',
    extPaired: 'Extensões pareadas', extNone: 'Nenhuma extensão pareada ainda.', extRevoke: 'Remover', staleMsg: 'O Ferrolho foi atualizado neste computador. Feche e abra de novo para usar a versão nova (seu cofre fica como está).', staleMsgTerm: 'O Ferrolho foi atualizado neste computador. Encerre este processo (Ctrl+C no terminal) e abra de novo para usar a versão nova.', staleLater: 'Depois', bcTitle: 'Códigos de recuperação (2FA)', bcCount: '{n} disponíveis de {t}', bcNone: 'Nenhum código guardado.', bcNext: 'Mostrar próximo código', bcHint: 'Mostrar ou copiar não consome o código. Depois que o site aceitar, clique em «Marcar como usado».', bcMarkUsed: 'Marcar como usado', bcHide: 'Ocultar', bcImport: 'Importar códigos', bcImportHelp: 'Cole a lista de códigos que o site mostrou (um por linha; a numeração é ignorada).', bcReplace: 'Substituir a lista atual', bcImported: '{n} código(s) guardado(s).', bcUsed: 'Usados ({n})', bcUsedAt: 'usado em {d}', bcUndo: 'Desfazer', bcClear: 'Apagar todos', bcClearAsk: 'Apagar todos os códigos de recuperação deste item?', bcMarked: 'Marcado como usado.', extRename: 'Renomear', extRenameHelp: 'Dê um nome que ajude a reconhecer este navegador (por exemplo, «Chrome do trabalho»).', extNever: 'ainda sem uso', extPairedOn: 'pareado em {d}', extKindChromium: 'Chrome, Edge ou Brave', extKindFirefox: 'Firefox', extRevokeAsk: 'Remover «{n}»? Ela deixa de preencher senhas até ser pareada de novo.', extLastUse: 'último uso {d}',
    pwAccounts: 'Contas', wifiTab: 'Wi-Fi', wifiSub: '{n} redes Wi-Fi salvas', wifiNew: 'Nova rede Wi-Fi', wifiNamePh: 'Ex.: Wi-Fi de casa', wifiSsid: 'Nome da rede (SSID)', wifiSsidPh: 'Como aparece na lista de redes', wifiSecurity: 'Segurança', wifiOpen: 'Aberta (sem senha)', wifiNeed: 'Informe o nome, o SSID e a senha.', wifiNoSsid: 'sem SSID', wifiOpenNet: 'Rede aberta: não há senha.',
    wifiEmptyTitle: 'Guarde as senhas das redes Wi-Fi', wifiEmptyText: 'Casa, escritório, visitas… separadas das contas de sites e apps, criptografadas no seu computador.',
    hoScope: 'O que entregar', hoScopeAll: 'O cofre inteiro', hoScopeProject: 'Só o projeto «{n}»', hoScopeCat: 'Só as senhas da categoria «{n}»', hoScopeHelp: 'Escolhendo uma parte, só ela sai: o resto do cofre, a lixeira, a auditoria e os conectores ficam de fora.',
    importNoCat: '(sem categoria)', importCat: 'Categoria das senhas importadas', importCatHelp: 'Escreva «Senhas» no destino para importar tudo na aba Senhas (as pastas do outro gerenciador são ignoradas).',
    cardsTab: 'Cartões', docsTab: 'Notas e documentos', otherNew: 'Novo item', otherNamePh: 'Ex.: Cartão Nubank, Nota do cofre, Passaporte', otherNote: 'Nota (texto protegido)', otherKey: 'Chave privada', otherCardNo: 'Número do cartão', otherIdMain: 'Número do documento', otherLicense: 'Chave de licença', kind: 'Tipo',
    cardsEmptyTitle: 'Guarde seus cartões', cardsEmptyText: 'Número, titular, validade e CVV, criptografados no seu computador.', docsEmptyTitle: 'Notas, documentos e chaves', docsEmptyText: 'Notas seguras, dados de documentos, chaves SSH e licenças de software.',
    pwCopy2fa: 'Copiar código 2FA', pwhTitle: 'Saúde das senhas:', pwhWeak: '{n} fracas', pwhReused: '{n} grupos repetidos', pwhOld: '{n} antigas', pwhOpen: 'Ver detalhes', wifiQr: 'QR Code para conectar', wifiQrTitle: 'Conectar em «{n}»', wifiQrHelp: 'Aponte a câmera do celular. O QR Code foi gerado aqui, no seu computador, e não é salvo nem enviado.',
    quickTitle: 'Entrar sem digitar a senha', quickOn: 'Ativar', quickOff: 'Desativar', quickOffAsk: 'Desativar? Você continua podendo entrar com a senha mestra.', quickDone: 'Ativado.',
    helloUse: 'Usar Windows Hello', helloName: 'Windows Hello (digital, rosto ou PIN)', helloAsk: 'Digite a senha mestra uma vez. O Ferrolho a guarda protegida pelo Windows Hello e só a libera depois que o Windows confirmar que é você.', helloHelp: 'A senha mestra continua funcionando sempre. Se você trocar a senha, ative o Hello de novo.',
    fidoUse: 'Usar chave de segurança', fidoName: 'Chave de segurança ou passkey (FIDO2)', fidoAsk: 'Digite a senha mestra uma vez e depois toque na chave (ou confirme com a biometria) quando o navegador pedir. A chave precisa ter o recurso PRF/hmac-secret (YubiKey 5 e similares).', fidoHelp: 'Funciona no Windows, Mac e Linux com Chrome, Edge ou Brave. A senha fica cifrada com um segredo que só a chave gera. O navegador exige o endereço localhost para isso.',
    fidoLocalhost: 'Para usar a chave de segurança, o Ferrolho precisa ser aberto em http://localhost (o navegador não aceita o endereço por número). Abrir agora? Você terá de destravar de novo.', fidoOpen: 'Abrir em localhost', fidoNoSupport: 'Este navegador não suporta chaves de segurança (WebAuthn).', fidoNoPrf: 'Esta chave ou navegador não oferece o recurso PRF. Tente uma chave mais nova (YubiKey 5) e o Chrome ou o Edge atualizado.', fidoStale: 'A chave não confere com o cofre. Ative de novo em Configurações.',
    pwPassword: 'Senha', passwords: 'Senhas', pwSub: '{n} senhas salvas', pwNew: 'Nova senha', pwCategories: 'Categorias', pwCategory: 'Categoria', pwNoCat: 'Sem categoria', pwSite: 'Site ou app (URL)', pwUser: 'Usuário ou e-mail', pwUserPh: 'nome@exemplo.com', pwNamePh: 'Ex.: Gmail pessoal', pwNameHelp: 'No nome use letras, números, espaço, ponto, _ e -.', pwNeed: 'Informe o nome e a senha.', pwExists: 'Já existe uma senha com esse nome.', pwNoUser: 'sem usuário',
    pwCopy: 'Copiar senha', pwOpenSite: 'Abrir o site', pwEmptyTitle: 'Guarde aqui as senhas de apps e sites', pwEmptyText: 'E-mail, redes sociais, ferramentas internas… tudo criptografado no seu computador, separado dos projetos.',
    pwCatHelp: 'Crie, renomeie ou apague categorias. Ao renomear, as senhas dela vão junto; ao apagar, elas ficam em «Sem categoria».', pwCatName: 'Nome da categoria', pwAddCat: 'Nova categoria', pwColor: 'Cor', pwIcon: 'Ícone',
    wsFrom: 'Importado do {c}',
    wsLabel: 'Workspace', wsNew: '+ Novo workspace…', wsNewName: 'Nome do novo workspace (ex.: Empresa, Pessoal)', wsHelp: 'O workspace agrupa projetos (ex.: empresa, pessoal, um cliente). Escolha um existente, nenhum, ou crie um novo.', wsNameNeeded: 'Digite o nome do novo workspace.', projectExists: 'Já existe um projeto com esse nome.',
    wsCollapse: 'Recolher este workspace', wsExpand: 'Expandir este workspace', wsCollapseAll: 'Recolher todos', wsExpandAll: 'Expandir todos', wsAddProject: 'Novo projeto em «{w}»',
    menuTip: 'Menu: saúde, importar, backups, lixeira, entrega, extensão, configurações, travar e sair',
    vaultChipTip: 'Cofre aberto agora. Troque em Configurações > Cofres.',
    importDest: 'Destino: cofre «{v}».',
    handover: 'Entregar cofre',
    hoIntro: 'Cria uma CÓPIA separada do cofre «{v}» para entregar a outra pessoa, protegida por uma senha nova. O seu cofre, a sua senha e os outros cofres não são alterados.',
    hoStep1: '1. O que vai na cópia', hoHistory: 'Remover o histórico de versões dos valores', hoAudit: 'Remover o log de auditoria', hoTrash: 'Remover a lixeira', hoConnectors: 'Remover os tokens de hospedagem (Render, Vercel etc.)',
    hoStep2: '2. Senha da cópia', hoPwHelp: 'Escolha uma senha NOVA e forte para quem vai receber. Combine a entrega da senha por outro canal, não junto com o arquivo.', hoNewPw: 'Nova senha', hoNewPw2: 'Repita a nova senha', hoMismatch: 'As senhas não conferem.',
    hoStep3: '3. Antes de entregar',
    hoTip1: 'Entregue só o arquivo gerado, nunca a pasta ~/.ferrolho: nela ficam os seus outros cofres e os backups.',
    hoTip2: 'Mande a senha por um canal diferente do arquivo (por exemplo, o arquivo por e-mail e a senha por mensagem).',
    hoTip3: 'Chaves de API e senhas dentro do cofre continuam valendo: troque as que são suas ou que a pessoa não deva ter.',
    hoTip4: 'A cópia não leva arquivo-chave, chave de recuperação nem a sua chave de recebimento de segredos.',
    hoCreate: 'Gerar cópia para entrega', hoDone: 'Cópia gerada: {n}',
    contactShort: 'Contato', contactTip: 'Achou um erro, precisa de um conector novo ou tem uma sugestão? Fale com a gente', contactSubject: 'Ferrolho: contato',
    settings: 'Configurações', getApps: 'Baixar para Mac, Windows e Linux', sponsor: 'Apoiar', sponsorTip: 'Curtiu o Ferrolho? Ajude a mantê-lo crescendo', sponsorLine: 'Curtiu o Ferrolho? Ajude a mantê-lo crescendo.', sponsorBtn: 'Apoiar o projeto', pullHost: 'Atualizar da hospedagem', pushHost: 'Enviar à hospedagem', importShort: 'Importar', importNone: 'Nenhum conector ativo com conta. Ative um e adicione o token.', importEverythingHelp: 'Importa os serviços de todos os conectores ativos abaixo, como projetos e ambientes. Nada é alterado nas hospedagens.', importWriteOnly: 'Só enviam, não dá para importar: {names}.', importing: 'Importando de {name}…', importedTotal: '{n} de {t} serviços importados.', cliGuide: 'Guia', cliGuideShort: 'Guia', guideCli: 'Linha de comando (CLI)', guideUi: 'Interface (com imagens)', cliSearch: 'Buscar no guia…', guideZoom: 'Abrir em tamanho real', uiGuideFoot: 'Um passeio completo pela interface, com imagens.', cliGuideFoot: 'Dica: ferrolho help lista todos os comandos.', home: 'Início', shareShort: 'Troca segura', auditShort: 'Auditoria', generatorShort: 'Gerador de senhas', lockShort: 'Travar', noWorkspace: 'Sem workspace', homeSub: '{n} projetos', cardEnvs: '{n} ambientes', cardEnvs1: '{n} ambiente', cardVars1: '{n} variável', cardSecrets1: '{n} segredo', cardVars: '{n} variáveis', cardSecrets: '{n} segredos', cardLinked: '{n} conectado(s)', quitApp: 'Sair do Ferrolho', quitAsk: 'Fechar o Ferrolho? O cofre será travado.', quitDone: 'Ferrolho encerrado. Você pode fechar esta aba.', appearance: 'Aparência', dark: 'escuro', light: 'claro', never: 'nunca', clipboard: 'Limpar a área de transferência após', vaults: 'Cofres', switchVault: 'Cofre ativo', newVault: 'Criar cofre', vaultName: 'Nome do novo cofre', security: 'Segurança', keyfile: 'Arquivo-chave', keyfileHelp: 'Um segundo fator: além da senha, o cofre só abre com este arquivo. Guarde cópias em lugar separado.', keyfileEnable: 'Ativar', keyfileDisable: 'Desativar', keyfileChoose: 'Escolher arquivo-chave', keyfileCurrent: 'Arquivo-chave atual', keyfileGenerate: 'Gerar e baixar um novo', keyfileNeed: 'Escolha ou gere um arquivo-chave.', keyfileOnHelp: 'Confirme a senha mestra e escolha (ou gere) o arquivo-chave. Sem ele e sem a chave de recuperação, o cofre NÃO abre.', keyfileOffHelp: 'Confirme a senha mestra e o arquivo-chave atual para deixar de exigi-lo.', keyfileUse: 'Arquivo-chave', keyfileRequire: 'Exigir arquivo-chave (segundo fator)', recovery: 'Chave de recuperação', recoveryHelp: 'Uma chave longa, para imprimir e guardar fora do computador. Se você perder a senha ou o arquivo-chave, ela reabre o cofre. Pode ser dividida entre pessoas de confiança.', recoveryCreate: 'Criar', recoveryRenew: 'Gerar nova', recoveryRemove: 'Revogar', recoveryRemoveAsk: 'A chave atual deixará de funcionar.', recoveryWarn: 'Vamos gerar uma chave de recuperação. Ela aparece UMA vez: imprima ou anote e guarde em lugar seguro. Quem tiver esta chave abre o cofre sem a senha.', recoveryGenerate: 'Gerar chave', recoveryOnce: 'Esta chave não será mostrada de novo.', print: 'Baixar para imprimir', recoverySplit: 'Dividir entre pessoas', recoverySplitHelp: 'Divide a chave em partes: qualquer K delas recuperam o cofre; menos que K não revelam nada.', recoveryN: 'Total de partes', recoveryK: 'Partes necessárias', recoverySplitDo: 'Gerar partes', recoveryUse: 'Esqueci a senha ou o arquivo-chave', recoveryUseHelp: 'Informe a chave de recuperação (ou cole as partes) e defina uma nova senha forte.', recoveryKey: 'Chave de recuperação', recoverySharesAlt: 'ou as partes (uma por linha)', recoverySharesPh: 'FRP1-3-…', newPasswordPh: 'Nova senha mestra', tools: 'Ferramentas', health: 'Saúde do cofre', backups: 'Backups', trash: 'Lixeira', importFrom: 'Importar de outro gerenciador', confirm: 'Confirmar',
    backupsHelp: 'Cópias criptografadas do cofre, com rotação automática. Pasta:', backupAuto: 'Fazer backups automáticos', backupKeep: 'Quantos guardar', backupEvery: 'Intervalo mínimo (horas)', backupNow: 'Fazer backup agora', backupList: 'Backups existentes', backupNone: 'Nenhum backup ainda.', backupVerify: 'Ensaiar recuperação', rhMode: 'Abrir com', rhModePw: 'Senha', rhModeRec: 'Chave de recuperação', rhRec: 'Cole a chave de recuperação', rhFind: 'Procurar um item conhecido (opcional): projeto, ambiente ou nome', rhSummary: 'Backup recuperável: {p} projetos, {e} ambientes, {v} variáveis e {s} itens.', rhMatches: 'Encontrados ({n}):', rhNoMatch: 'Nada com esse nome neste backup.', rhMore: '…e mais {n}.', rhClean: 'Nada foi gravado: o backup e o cofre ativo ficaram intactos, e os dados abertos foram descartados da memória.', rhRun: 'Ensaiar', backupVerifyHelp: 'Abre uma cópia do backup só na memória, com as credenciais que ele exige, para provar que dá para recuperá-lo. Não substitui o cofre ativo e não mostra valores.', backupOk: 'Backup íntegro: abre normalmente ({n} projetos).',
    trashHelp: 'Itens apagados ficam aqui por 30 dias e podem ser restaurados.', trashNone: 'A lixeira está vazia.', trashPurge: 'Apagar definitivamente', trashEmpty: 'Esvaziar lixeira', trashEmptyAsk: 'Apagar tudo da lixeira definitivamente?',
    healthSummary: '{n} itens analisados. Nenhum valor é exibido aqui.', healthOk: 'Nenhum problema encontrado.', healthWeak: 'Senhas fracas', healthReused: 'Mesma senha em vários itens', healthOld: 'Sem troca há muito tempo', healthExpiring: 'Expirando ou expirados', healthBreach: 'Verificar vazamentos', healthBreachHelp: 'Consulta o serviço Have I Been Pwned. Só os 5 primeiros caracteres do hash de cada senha saem do seu computador; as senhas nunca são enviadas. Só roda quando você clica.', healthBreachRun: 'Verificar agora', healthBreachDone: '{n} senhas verificadas; {f} apareceram em vazamentos.', healthBreachFound: 'Senhas vazadas (troque!)',
    importFromHelp: 'Importe uma exportação do Bitwarden (JSON/CSV), 1Password, Chrome/Edge/Brave, LastPass ou KeePass (CSV). Apague o arquivo depois: ele contém senhas em texto puro.', importAuto: 'Detectar automaticamente', importFormat: 'Formato', importPaste: 'Cole o conteúdo do arquivo aqui ou escolha o arquivo', importProject: 'Projeto para itens sem pasta', importRun: 'Importar', importResult: '{f} itens: {a} importados, {s} ignorados (duplicados).', importResult2: '{f} itens: {n} novos, {u} atualizados, {k} mantidos como cópia, {s} ignorados.', importPreview: '{f} itens: {n} novos, {i} já existem iguais e {c} já existem com senha diferente.', importConflictAsk: 'O que fazer com os {c} itens que já existem com senha diferente?', importModeKeep: 'Manter as duas (a nova ganha um número)', importModeUpdate: 'Atualizar a senha existente (a antiga vai para o histórico)', importModeSkip: 'Pular esses itens', importConfirm: 'Importar agora', varConflictNote: '{n} variáveis já existiam com valor diferente e foram mantidas.', varUpdateAll: 'Atualizar essas {n}', varUpdatedDone: 'Variáveis atualizadas; os valores antigos ficaram no histórico.',
    kinds: { generic: 'Genérico', login: 'Login', wifi: 'Rede Wi-Fi', card: 'Cartão', identity: 'Identidade', ssh: 'Chave SSH', license: 'Licença', note: 'Nota segura' }, kindLabel: 'Tipo', tags: 'Etiquetas', tagsPh: 'ex.: banco, trabalho', favorite: 'Favorito', fields: 'Campos', fieldName: 'Nome', fieldValue: 'Valor', hiddenField: 'Campo oculto', addField: 'Adicionar campo', totpPh: 'Chave TOTP (base32) ou otpauth://', totpTitle: 'Código de 2 etapas', rotateDays: 'Lembrar de trocar a cada (dias, 0 = nunca)', expires: 'Expira em', attachments: 'Anexos', addFile: 'Anexar arquivo (até 1 MiB)', editDetails: 'Detalhes', dueTitle: 'Trocar / expirando',
    renderTitle: 'Conexão com o Render', renderHelp: 'No Render, cada API key vale para UM workspace. Se você usa vários, crie uma key por workspace e adicione todas aqui. Ficam guardadas só dentro do cofre criptografado.',
    renderPerms: 'Ao criar a key, escolha o workspace e marque: Services → Read; Environment variables and secret files → Read & write; Projects and environments → Read (para agrupar como no Render). Ou use "All".',
    openRender: 'Abrir página de API keys do Render', renderPermsTitle: 'Permissões necessárias na key', renderPermsOr: 'Ao criar a key no Render, escolha o workspace e marque estas permissões (ou use "All").', keysTitle: 'Keys cadastradas', addKeyTitle: 'Adicionar uma key', servicesTitle: 'Serviços', keyLabel: 'Rótulo (ex.: nome do workspace)', addKey: 'Adicionar key', testKeys: 'Testar e listar serviços',
    noServices: 'Nenhum serviço encontrado. Confira se a key tem Services → Read e se é do workspace certo.', importVars: 'Importar', importAll: 'Importar todos',
    importAllHelp: 'Reproduz a organização do Render: um projeto do Ferrolho para cada projeto do Render, com cada um dos {n} serviços como um ambiente dentro dele (serviços sem projeto ficam num projeto com o nome do workspace). Traz as variáveis de todos. Ambientes já importados são movidos para o lugar certo. Nada é alterado no Render.',
    varsImported: 'variáveis importadas', ignored: 'ignoradas', workspace: 'Workspace', service: 'Serviço', linkHelp: 'Cada ambiente liga a UM serviço de UM workspace.',
    pasteEnv: 'Cole o conteúdo do .env', importTitle: 'Importar .env', exportTitle: 'Exportar .env',
    generate: 'Gerar', length: 'Tamanho', symbols: 'Símbolos', actions: 'Ações', noKeys: 'Nenhuma key cadastrada ainda.',
    strength: ['Muito fraca', 'Fraca', 'Boa', 'Forte'], search2: 'Buscar projetos, ambientes e variáveis…', noResults: 'Nenhum resultado',
    multiline: 'Aceita várias linhas (chaves PEM, certificados, notas).', pushed: 'Enviado ao Render', pulled: 'Variáveis atualizadas',
    linked: 'Ambiente ligado', now: 'agora',
  },
  en: {
    unlockTitle: 'Unlock vault', unlockSub: 'Enter your master password to continue.',
    setupTitle: 'Welcome to Ferrolho', setupSub: 'Create a master password. It protects everything and cannot be recovered if forgotten. A long passphrase works best.',
    password: 'Master password', repeat: 'Repeat password', createVault: 'Create vault', unlock: 'Unlock', touch: 'Use Touch ID', or: 'or',
    mismatch: 'Passwords do not match', reauthTitle: 'Confirm it is you', reauthSub: 'For safety, enter the master password to view values.', confirm: 'Confirm', pwWeak: ['Use at least 12 characters (a long passphrase is best).', 'Mix upper/lower case, numbers and symbols, or use a 16+ character passphrase.', 'Too repetitive or predictable.', 'Contains a very common password.'], cancelled: 'Cancelled', idle: 'Vault locked after inactivity.', locked: 'Vault locked',
    search: 'Search…', importFromRender: 'Import from Render', projects: 'Projects', newProject: 'New project', newEnv: 'New environment', secretsNotes: 'Secrets & notes',
    lock: 'Lock vault', audit: 'Audit log', generator: 'Password generator', render: 'Render', theme: 'Toggle theme', language: 'Português',
    vars: 'variables', secretsCount: 'secrets', newVar: 'New variable', newSecret: 'New secret', importEnv: 'Import .env', exportEnv: 'Export .env',
    filter: 'Filter…', name: 'Name', value: 'Value', updated: 'Updated', save: 'Save', cancel: 'Cancel', close: 'Close', del: 'Delete',
    edit: 'Edit', copy: 'Copy', copied: 'Copied', clearsIn: ' — clears in {s}s', saved: 'Saved', show: 'Show', hide: 'Hide',
    history: 'History', restore: 'Restore', versions: 'versions', current: 'current', details: 'Details', revealHint: 'Show the value to see the version history.',
    emptyVars: 'Nothing here yet', emptyVarsHelp: 'Add an item or import from a .env file.', noMatch: 'Nothing found',
    welcomeTitle: 'Your vault is empty', welcomeText: 'Connect your Render account to pull the variables of all your services at once, or create a project manually.',
    connectRender: 'Connect to Render', pick: 'Pick an environment in the sidebar', pickHelp: 'Or press ⌘K to search any variable.',
    projectName: 'Project name', envName: 'Environment name', create: 'Create',
    confirmTitle: 'Are you sure?', confirmDelVar: 'Delete {name}? This cannot be undone.', confirmDelEnv: 'Delete environment {name} and all its variables?',
    confirmDelProject: 'Delete project {name} with all environments and secrets?', confirmDelKey: 'Remove this API key from the vault?',
    renderLinked: 'Render', renderNone: 'Not linked to Render', link: 'Link to service', pull: 'Update from Render', push: 'Push to Render', diff: 'View differences',
    noDiff: 'No differences — identical to Render.', diffAdded: 'New', diffChanged: 'Changed', diffRemoved: 'Will be removed from Render',
    pushWarn: 'This REPLACES all variables of the service on Render with the vault ones. Red ones will be removed.', pushTarget: 'Target',
    shareTitle: 'Send & receive secrets', shareHelp: 'Exchange secrets without exposing them on WhatsApp: the sender encrypts to YOUR address and only your Ferrolho can open it.',
    shMy: 'My receiving address', shMyHint: 'You can send this address over any channel: it can only lock, never unlock. Confirm the fingerprint by voice.', shFp: 'Fingerprint',
    shNoteShow: 'Show the sender\'s note', shPvTitle: 'Check before saving', shPvDest: 'Destination', shPvName: 'Name', shPvSender: 'Name suggested by the sender', shPvNewProj: 'new project', shPvUnverified: 'The author is not verified: anyone with your public address may have created this message. Only save it if you expected it.', shPvExists: 'An item with this name already exists in this destination. Replacing keeps the old value in its history. Or change the name above and check again.', shPvSave: 'Save', shPvReplace: 'Replace', shPvRecheck: 'Check with the name above', shPvChanged: 'The destination changed since the check. Check again.', shPvVar: 'variable', shPvSecret: 'secret', shRecv: 'Receive a secret', shRecvHint: 'Paste the contents of the .ferrolho file or choose the file.', shPaste: 'Paste the -----BEGIN FERROLHO SECRET-----… text here', shFile: 'Choose file', shProject: 'Save in project', shName: 'Name (optional)', shReceive: 'Check and receive', shSaved: 'Secret saved as', shNote: 'Sender note:',
    shSend: 'Send a secret', shSendHint: 'Paste the recipient address, type the secret and send the result (file or text) over any channel.', shTo: 'Recipient address (ferrolho1…)', shSecretName: 'Secret name', shValue: 'Secret', shNoteOpt: 'Note (optional)', shGen: 'Generate a new password to send', shGenHint: 'The password is created and encrypted here: it never shows on screen or goes through the clipboard.', shGenSave: 'Also keep a copy in my vault', shGenSaveHint: 'Left unchecked, no copy stays here: only the recipient will have the password.', shGenProject: 'Project for the copy', shGenCopyName: 'Copy name (empty = secret name)', shGenSaved: 'Copy saved in', shGenDone: 'Password generated and encrypted for the recipient.', shSeal: 'Encrypt', shResult: 'Encrypted result (safe to send over WhatsApp)', shDownload: 'Download file', shRecipient: 'Recipient', shEmpty: 'Fill in the project and the content.',
    connectors: 'Connectors', connHelp: 'Choose which hosting platforms Ferrolho may access. Disabled connectors never connect. Each one uses a token stored only inside your encrypted vault.', connOn: 'Enabled', connOff: 'Disabled', connConfig: 'Configure', connReadOnly: 'send-only (the platform never returns values)', connAccounts: 'Accounts / tokens', connAddAccount: 'Add token', connLabelPh: 'Label (e.g. Personal, Company)', connTokenPh: 'Access token', connCreateToken: 'Create token on the platform', connServices: 'Services', connList: 'List services', connImportAll: 'Import all', connNoAccounts: 'No tokens yet.', connNoServices: 'No services found.', connLinkPick: 'Link to which platform?', connLinked: 'Linked to', connPushNote: 'Push only adds and updates variables; nothing is deleted at the destination.', connRemoteOnly: 'Only at the destination (will not be deleted)', connNoCompare: 'This platform never returns values, so we cannot compare. All variables of this environment will be sent.', connImported: 'Imported', connNone: 'No connector enabled. Enable one under Connectors.',
    verTip: 'Click to check for a newer version (connects to GitHub)', verChecking: 'Checking…', verOk: 'Up to date', verOld: '⬆ Update to', verOldTip: 'A new version is available: click to download it to your Downloads folder', verUnknown: 'Could not compare versions (development build).', verFail: 'Could not check.', verDownloading: 'Downloading…', verDownloaded: 'Saved to {p}. Open it to install (the SHA-256 hash was checked).', verDlFail: 'Could not download the update.',
    contactTitle: 'Get in touch', contactHelp: 'Found a bug, need a new connector or have a suggestion? Write to this email:', copyEmail: 'Copy email',
    wsMenu: 'Workspace options', wsRename: 'Rename workspace', wsRenameHelp: 'If a workspace with this name already exists, the two become one.', wsUngroup: 'Dissolve workspace (keep projects)', wsDelete: 'Delete workspace and projects', moveProject: 'Move to another workspace', wsDone: 'Workspace updated.',
    wsUngroupConfirm: 'Dissolve workspace "{w}"? Its {n} projects stay in the vault, under "No workspace".', wsDeleteConfirm: 'Delete workspace "{w}" and the {n} projects inside it, with all their variables? They go to the trash and can be restored for 30 days.', wsDeleted: '{n} projects moved to the trash.',
    extTitle: 'Browser extension', extIntro: 'The extension fills usernames and passwords on websites using Ferrolho on your computer. Nothing leaves your machine: it only talks to this app, and only hands over a password when the site address matches the one you saved.',
    extStep1: '1. Install the extension', extInstall: 'Download ferrolho-extension.zip from the Ferrolho releases page, unzip it, open chrome://extensions (or edge://extensions, brave://extensions), turn on "Developer mode" and click "Load unpacked", choosing the unzipped folder.',
    extStep2: '2. Pair it with this app', extPairHelp: 'Generate a code and type it into the extension icon. The code lasts 2 minutes and works only once.', extGen: 'Generate pairing code', extCodeHelp: 'Type this code in the extension. Expires in {s}s.', extExpired: 'The code expired.', lanTitle: 'Use on your phone', lanIntro: 'Nothing to install on the phone: you open Ferrolho in its browser (Safari or Chrome), with the phone on the same Wi-Fi as this computer. The vault stays here and nothing is stored on the phone. This computer must stay on with Ferrolho open. Only paired devices get in, and they still need the master password.', lanOffHelp: 'Off. When on, Ferrolho accepts HTTPS connections from paired devices on your Wi-Fi, with restricted access (no export, backups, extension or security settings). It turns off when the app quits.', lanWifiWarn: 'Use it only on Wi-Fi you control, never on a public network.', lanTurnOn: 'Turn on phone access', lanTurnOff: 'Turn off', lanStep1: '1. Trust the certificate (once)', lanCertHelp: 'In the phone browser, open the address below (the browser will warn the certificate is not trusted: expected), download the certificate and install it. iPhone: Settings → Profile Downloaded → Install, then Settings → General → About → Certificate Trust Settings → enable. Android: Settings → Security → Install certificate → CA certificate. Check that the fingerprint is this one:', lanStep2: '2. Scan to pair', lanQr1Help: 'Or scan to open that address on the phone, without typing:', lanGenQr: 'Generate pairing QR', lanScanHelp: 'Scan with the phone camera. The code lasts {s}s and works only once.', lanQrName: 'By name (iPhone)', lanQrIp: 'By IP (if the name does not open, common on Android)', lanExpired: 'The code expired.', lanPairedOk: 'Device paired!', lanDevices: 'Paired devices', egTitle: 'What can leave this computer?', egIntro: 'Ferrolho never reaches the internet on its own: only when you click something that needs an external service. Here are the possible destinations, what each one receives and what has been done. This screen works offline.', egNever: 'Never leaves: the master password, the whole vault, value history and backups.', egStay: 'Stays on your computer and your network', egStayExt: 'Browser extension (only through this computer\'s local address): {n} paired', egStayLan: 'Phone access (only on your Wi-Fi): {s}, {n} paired device(s)', egStayRemote: 'Remote access (Tailscale, only between your own devices): {s}', egOn: 'on', egOff: 'off', egExternal: 'Can go to external services', egOffSvcs: 'Off or without an account (nothing is sent): {l}', egManual: 'only when you ask', egAccts: 'accounts: {l}', egSends: 'Receives:', egSendsToken: 'the account token (as a credential)', egSendsVars: 'variable values, only when pushing', egSendsPrefix: 'the first 5 characters of the password\'s SHA-1 hash (never the password)', egSendsNone: 'nothing from your vault', egActivity: 'Recorded activity', egNone: 'No external operation recorded yet.', egMore: 'Showing the {n} most recent of {t}.', egActList: 'list services', egActDiff: 'compare', egActPull: 'import (pull)', egActPush: 'send (push)', egActImport: 'import all', egActCheck: 'check', egActDownload: 'download', egUserInit: 'you', egExtInit: 'extension', egFailed: 'failed', egOkd: 'ok', egCatConnectors: 'Several connectors', egNote: 'The log keeps only service, action, time, who started it and the result, inside the encrypted vault. Never passwords, tokens, values or full addresses.', lanDevTtl: 'A device unused for {n} days stops working and must be paired again.', lanSeen: 'seen {d}', lanDevExpired: 'expired from lack of use: pair again', lanCertValid: 'Certificate valid until {d}.', lanCertSoon: 'The certificate expires in {n} days ({d}). When it is renewed (by turning access on during its last 30 days), each phone must install and trust the new certificate; paired devices stay valid.', lanCertGone: 'The certificate expired on {d}. Turn phone access off and on to create a new one; then each phone must install and trust it again.', lanNone: 'No paired devices yet.', lanRevoke: 'Remove', lanRevokeAsk: 'Remove «{n}»? It goes back to the pairing screen.', relTitle: 'Version history', relNewTitle: 'What\'s new in version {v}', relHistory: 'See full history', relNone: 'No release notes available.',
    extPaired: 'Paired extensions', extNone: 'No extension paired yet.', extRevoke: 'Remove', staleMsg: 'Ferrolho was updated on this computer. Close and open it again to use the new version (your vault stays as it is).', staleMsgTerm: 'Ferrolho was updated on this computer. Stop this process (Ctrl+C in the terminal) and open it again to use the new version.', staleLater: 'Later', bcTitle: 'Recovery codes (2FA)', bcCount: '{n} available of {t}', bcNone: 'No codes stored.', bcNext: 'Show next code', bcHint: 'Showing or copying does not use up the code. Once the site accepts it, click «Mark as used».', bcMarkUsed: 'Mark as used', bcHide: 'Hide', bcImport: 'Import codes', bcImportHelp: 'Paste the list of codes the site showed (one per line; numbering is ignored).', bcReplace: 'Replace the current list', bcImported: '{n} code(s) stored.', bcUsed: 'Used ({n})', bcUsedAt: 'used {d}', bcUndo: 'Undo', bcClear: 'Delete all', bcClearAsk: 'Delete all recovery codes of this item?', bcMarked: 'Marked as used.', extRename: 'Rename', extRenameHelp: 'Give it a name that helps you recognize this browser (for example, "Work Chrome").', extNever: 'not used yet', extPairedOn: 'paired {d}', extKindChromium: 'Chrome, Edge or Brave', extKindFirefox: 'Firefox', extRevokeAsk: 'Remove "{n}"? It stops filling passwords until paired again.', extLastUse: 'last used {d}',
    pwAccounts: 'Accounts', wifiTab: 'Wi-Fi', wifiSub: '{n} saved Wi-Fi networks', wifiNew: 'New Wi-Fi network', wifiNamePh: 'e.g. Home Wi-Fi', wifiSsid: 'Network name (SSID)', wifiSsidPh: 'As it shows in the network list', wifiSecurity: 'Security', wifiOpen: 'Open (no password)', wifiNeed: 'Enter the name, the SSID and the password.', wifiNoSsid: 'no SSID', wifiOpenNet: 'Open network: there is no password.',
    wifiEmptyTitle: 'Keep your Wi-Fi passwords here', wifiEmptyText: 'Home, office, guests… kept apart from website and app accounts, encrypted on your computer.',
    hoScope: 'What to hand over', hoScopeAll: 'The whole vault', hoScopeProject: 'Only the project "{n}"', hoScopeCat: 'Only passwords in the category "{n}"', hoScopeHelp: 'If you pick one part, only that part leaves: the rest of the vault, trash, audit log and connectors stay out.',
    importNoCat: '(no category)', importCat: 'Category for imported passwords', importCatHelp: 'Type "Senhas" as the destination to import everything into the Passwords tab (folders from the other manager are ignored).',
    cardsTab: 'Cards', docsTab: 'Notes & documents', otherNew: 'New item', otherNamePh: 'e.g. Visa card, Vault note, Passport', otherNote: 'Note (protected text)', otherKey: 'Private key', otherCardNo: 'Card number', otherIdMain: 'Document number', otherLicense: 'License key', kind: 'Type',
    cardsEmptyTitle: 'Keep your cards here', cardsEmptyText: 'Number, holder, expiry and CVV, encrypted on your computer.', docsEmptyTitle: 'Notes, documents and keys', docsEmptyText: 'Secure notes, document details, SSH keys and software licenses.',
    pwCopy2fa: 'Copy 2FA code', pwhTitle: 'Password health:', pwhWeak: '{n} weak', pwhReused: '{n} reused groups', pwhOld: '{n} old', pwhOpen: 'See details', wifiQr: 'QR code to connect', wifiQrTitle: 'Connect to "{n}"', wifiQrHelp: 'Point your phone camera at it. The QR code was made here on your computer and is neither saved nor sent.',
    quickTitle: 'Sign in without typing the password', quickOn: 'Turn on', quickOff: 'Turn off', quickOffAsk: 'Turn off? You can still sign in with the master password.', quickDone: 'Turned on.',
    helloUse: 'Use Windows Hello', helloName: 'Windows Hello (fingerprint, face or PIN)', helloAsk: 'Type the master password once. Ferrolho keeps it protected by Windows Hello and only releases it after Windows confirms it is you.', helloHelp: 'The master password always keeps working. If you change the password, turn Hello on again.',
    fidoUse: 'Use security key', fidoName: 'Security key or passkey (FIDO2)', fidoAsk: 'Type the master password once, then touch the key (or confirm with biometrics) when the browser asks. The key needs the PRF/hmac-secret feature (YubiKey 5 and similar).', fidoHelp: 'Works on Windows, Mac and Linux with Chrome, Edge or Brave. The password is encrypted with a secret only the key can produce. The browser requires the localhost address for this.',
    fidoLocalhost: 'To use a security key, Ferrolho must be opened at http://localhost (the browser does not accept the numeric address). Open it now? You will have to unlock again.', fidoOpen: 'Open on localhost', fidoNoSupport: 'This browser does not support security keys (WebAuthn).', fidoNoPrf: 'This key or browser does not offer the PRF feature. Try a newer key (YubiKey 5) and an up-to-date Chrome or Edge.', fidoStale: 'The key does not match the vault. Turn it on again in Settings.',
    pwPassword: 'Password', passwords: 'Passwords', pwSub: '{n} saved passwords', pwNew: 'New password', pwCategories: 'Categories', pwCategory: 'Category', pwNoCat: 'No category', pwSite: 'Site or app (URL)', pwUser: 'Username or email', pwUserPh: 'name@example.com', pwNamePh: 'e.g. Personal Gmail', pwNameHelp: 'In the name use letters, numbers, space, dot, _ and -.', pwNeed: 'Enter the name and the password.', pwExists: 'A password with this name already exists.', pwNoUser: 'no username',
    pwCopy: 'Copy password', pwOpenSite: 'Open the site', pwEmptyTitle: 'Keep your app and site passwords here', pwEmptyText: 'Email, social networks, internal tools… all encrypted on your computer, kept apart from projects.',
    pwCatHelp: 'Create, rename or delete categories. Renaming moves its passwords along; deleting leaves them under "No category".', pwCatName: 'Category name', pwAddCat: 'New category', pwColor: 'Color', pwIcon: 'Icon',
    wsFrom: 'Imported from {c}',
    wsLabel: 'Workspace', wsNew: '+ New workspace…', wsNewName: 'New workspace name (e.g. Company, Personal)', wsHelp: 'A workspace groups projects (e.g. company, personal, a client). Pick an existing one, none, or create a new one.', wsNameNeeded: 'Type the new workspace name.', projectExists: 'A project with this name already exists.',
    wsCollapse: 'Collapse this workspace', wsExpand: 'Expand this workspace', wsCollapseAll: 'Collapse all', wsExpandAll: 'Expand all', wsAddProject: 'New project in "{w}"',
    menuTip: 'Menu: health, import, backups, trash, handover, extension, settings, lock and quit',
    vaultChipTip: 'Vault open right now. Switch in Settings > Vaults.',
    importDest: 'Destination: vault "{v}".',
    handover: 'Hand over vault',
    hoIntro: 'Creates a separate COPY of vault "{v}" to give to someone else, protected by a new password. Your vault, your password and your other vaults are not changed.',
    hoStep1: '1. What goes in the copy', hoHistory: 'Remove the value version history', hoAudit: 'Remove the audit log', hoTrash: 'Remove the trash', hoConnectors: 'Remove hosting tokens (Render, Vercel, etc.)',
    hoStep2: '2. Copy password', hoPwHelp: 'Choose a NEW strong password for the recipient. Share it through a different channel than the file.', hoNewPw: 'New password', hoNewPw2: 'Repeat the new password', hoMismatch: 'Passwords do not match.',
    hoStep3: '3. Before handing it over',
    hoTip1: 'Hand over only the generated file, never the ~/.ferrolho folder: your other vaults and backups live there.',
    hoTip2: 'Send the password through a different channel than the file (e.g. the file by email, the password by message).',
    hoTip3: 'API keys and passwords inside the vault stay valid: rotate the ones that are yours or that the person should not have.',
    hoTip4: 'The copy does not include a key file, a recovery key or your key for receiving secrets.',
    hoCreate: 'Generate handover copy', hoDone: 'Copy generated: {n}',
    contactShort: 'Contact', contactTip: 'Found a bug, need a new connector or have a suggestion? Get in touch', contactSubject: 'Ferrolho: contact',
    settings: 'Settings', getApps: 'Download for Mac, Windows and Linux', sponsor: 'Sponsor', sponsorTip: 'Enjoying Ferrolho? Help keep it growing', sponsorLine: 'Enjoying Ferrolho? Help keep it growing.', sponsorBtn: 'Sponsor the project', pullHost: 'Update from host', pushHost: 'Push to host', importShort: 'Import', importNone: 'No active connector with an account. Enable one and add its token.', importEverythingHelp: 'Imports the services of every active connector below as projects and environments. Nothing is changed on the hosts.', importWriteOnly: 'Send-only, cannot import: {names}.', importing: 'Importing from {name}…', importedTotal: '{n} of {t} services imported.', cliGuide: 'Guide', cliGuideShort: 'Guide', guideCli: 'Command line (CLI)', guideUi: 'Interface (with pictures)', cliSearch: 'Search the guide…', guideZoom: 'Open full size', uiGuideFoot: 'A complete tour of the interface, with pictures.', cliGuideFoot: 'Tip: ferrolho help lists every command.', home: 'Home', shareShort: 'Secure swap', auditShort: 'Audit', generatorShort: 'Password generator', lockShort: 'Lock', noWorkspace: 'No workspace', homeSub: '{n} projects', cardEnvs: '{n} environments', cardEnvs1: '{n} environment', cardVars1: '{n} variable', cardSecrets1: '{n} secret', cardVars: '{n} variables', cardSecrets: '{n} secrets', cardLinked: '{n} connected', quitApp: 'Quit Ferrolho', quitAsk: 'Close Ferrolho? The vault will be locked.', quitDone: 'Ferrolho has quit. You can close this tab.', appearance: 'Appearance', dark: 'dark', light: 'light', never: 'never', clipboard: 'Clear clipboard after', vaults: 'Vaults', switchVault: 'Active vault', newVault: 'Create vault', vaultName: 'New vault name', security: 'Security', keyfile: 'Key file', keyfileHelp: 'A second factor: besides the password, the vault only opens with this file. Keep copies somewhere separate.', keyfileEnable: 'Enable', keyfileDisable: 'Disable', keyfileChoose: 'Choose key file', keyfileCurrent: 'Current key file', keyfileGenerate: 'Generate and download a new one', keyfileNeed: 'Choose or generate a key file.', keyfileOnHelp: 'Confirm the master password and choose (or generate) the key file. Without it and without the recovery key, the vault will NOT open.', keyfileOffHelp: 'Confirm the master password and the current key file to stop requiring it.', keyfileUse: 'Key file', keyfileRequire: 'Require a key file (second factor)', recovery: 'Recovery key', recoveryHelp: 'A long key to print and keep away from the computer. If you lose the password or key file, it reopens the vault. It can be split among trusted people.', recoveryCreate: 'Create', recoveryRenew: 'Generate new', recoveryRemove: 'Revoke', recoveryRemoveAsk: 'The current key will stop working.', recoveryWarn: 'We will generate a recovery key. It is shown ONCE: print or write it down and store it safely. Anyone with this key can open the vault without the password.', recoveryGenerate: 'Generate key', recoveryOnce: 'This key will not be shown again.', print: 'Download to print', recoverySplit: 'Split among people', recoverySplitHelp: 'Splits the key into shares: any K of them recover the vault; fewer than K reveal nothing.', recoveryN: 'Total shares', recoveryK: 'Shares needed', recoverySplitDo: 'Generate shares', recoveryUse: 'I forgot the password or key file', recoveryUseHelp: 'Enter the recovery key (or paste the shares) and set a new strong password.', recoveryKey: 'Recovery key', recoverySharesAlt: 'or the shares (one per line)', recoverySharesPh: 'FRP1-3-…', newPasswordPh: 'New master password', tools: 'Tools', health: 'Vault health', backups: 'Backups', trash: 'Trash', importFrom: 'Import from another manager', confirm: 'Confirm',
    backupsHelp: 'Encrypted copies of the vault with automatic rotation. Folder:', backupAuto: 'Make automatic backups', backupKeep: 'How many to keep', backupEvery: 'Minimum interval (hours)', backupNow: 'Back up now', backupList: 'Existing backups', backupNone: 'No backups yet.', backupVerify: 'Rehearse recovery', rhMode: 'Open with', rhModePw: 'Password', rhModeRec: 'Recovery key', rhRec: 'Paste the recovery key', rhFind: 'Look for a known item (optional): project, environment or name', rhSummary: 'Backup is recoverable: {p} projects, {e} environments, {v} variables and {s} items.', rhMatches: 'Found ({n}):', rhNoMatch: 'Nothing with that name in this backup.', rhMore: '…and {n} more.', rhClean: 'Nothing was written: the backup and the active vault were left intact, and the opened data was discarded from memory.', rhRun: 'Rehearse', backupVerifyHelp: 'Opens a copy of the backup in memory only, with the credentials it requires, to prove it can be recovered. It does not replace the active vault and shows no values.', backupOk: 'Backup is intact: opens normally ({n} projects).',
    trashHelp: 'Deleted items stay here for 30 days and can be restored.', trashNone: 'The trash is empty.', trashPurge: 'Delete permanently', trashEmpty: 'Empty trash', trashEmptyAsk: 'Permanently delete everything in the trash?',
    healthSummary: '{n} items analysed. No values are shown here.', healthOk: 'No problems found.', healthWeak: 'Weak passwords', healthReused: 'Same password on several items', healthOld: 'Not changed for a long time', healthExpiring: 'Expiring or expired', healthBreach: 'Check for breaches', healthBreachHelp: 'Queries Have I Been Pwned. Only the first 5 characters of each password hash leave your computer; passwords are never sent. Runs only when you click.', healthBreachRun: 'Check now', healthBreachDone: '{n} passwords checked; {f} appeared in breaches.', healthBreachFound: 'Breached passwords (change them!)',
    importFromHelp: 'Import an export from Bitwarden (JSON/CSV), 1Password, Chrome/Edge/Brave, LastPass or KeePass (CSV). Delete the file afterwards: it holds plain-text passwords.', importAuto: 'Detect automatically', importFormat: 'Format', importPaste: 'Paste the file contents here or choose the file', importProject: 'Project for items without a folder', importRun: 'Import', importResult: '{f} items: {a} imported, {s} skipped (duplicates).', importResult2: '{f} items: {n} new, {u} updated, {k} kept as a copy, {s} skipped.', importPreview: '{f} items: {n} new, {i} already exist identical and {c} already exist with a different password.', importConflictAsk: 'What should happen to the {c} items that already exist with a different password?', importModeKeep: 'Keep both (the new one gets a number)', importModeUpdate: 'Update the existing password (the old one goes to the history)', importModeSkip: 'Skip those items', importConfirm: 'Import now', varConflictNote: '{n} variables already existed with a different value and were kept.', varUpdateAll: 'Update those {n}', varUpdatedDone: 'Variables updated; the old values are in the history.',
    kinds: { generic: 'Generic', login: 'Login', wifi: 'Wi-Fi network', card: 'Card', identity: 'Identity', ssh: 'SSH key', license: 'License', note: 'Secure note' }, kindLabel: 'Type', tags: 'Tags', tagsPh: 'e.g. bank, work', favorite: 'Favorite', fields: 'Fields', fieldName: 'Name', fieldValue: 'Value', hiddenField: 'Hidden field', addField: 'Add field', totpPh: 'TOTP key (base32) or otpauth://', totpTitle: '2-step code', rotateDays: 'Remind to change every (days, 0 = never)', expires: 'Expires on', attachments: 'Attachments', addFile: 'Attach file (up to 1 MiB)', editDetails: 'Details', dueTitle: 'Change / expiring',
    renderTitle: 'Render connection', renderHelp: 'On Render, each API key is scoped to ONE workspace. If you use several, create one key per workspace and add them all here. They are stored only inside the encrypted vault.',
    renderPerms: 'When creating the key, pick the workspace and grant: Services → Read; Environment variables and secret files → Read & write; Projects and environments → Read (to group like Render). Or use "All".',
    openRender: 'Open Render API keys page', renderPermsTitle: 'Permissions needed on the key', renderPermsOr: 'When creating the key on Render, pick the workspace and grant these permissions (or use "All").', keysTitle: 'Stored keys', addKeyTitle: 'Add a key', servicesTitle: 'Services', keyLabel: 'Label (e.g. workspace name)', addKey: 'Add key', testKeys: 'Test & list services',
    noServices: 'No services found. Check the key has Services → Read and belongs to the right workspace.', importVars: 'Import', importAll: 'Import all',
    importAllHelp: 'Mirrors the Render layout: one Ferrolho project per Render project, with each of the {n} services as an environment inside it (services without a project go to a project named after the workspace). Pulls all the variables. Already imported environments are moved to the right place. Nothing is changed on Render.',
    varsImported: 'variables imported', ignored: 'ignored', workspace: 'Workspace', service: 'Service', linkHelp: 'Each environment links to ONE service in ONE workspace.',
    pasteEnv: 'Paste the .env contents', importTitle: 'Import .env', exportTitle: 'Export .env',
    generate: 'Generate', length: 'Length', symbols: 'Symbols', actions: 'Actions', noKeys: 'No keys added yet.',
    strength: ['Very weak', 'Weak', 'Good', 'Strong'], search2: 'Search projects, environments and variables…', noResults: 'No results',
    multiline: 'Multi-line allowed (PEM keys, certificates, notes).', pushed: 'Pushed to Render', pulled: 'Variables updated',
    linked: 'Environment linked', now: 'now',
  },
};

const LS = {
  get(k, d) { try { return localStorage.getItem('ferrolho.' + k) || d; } catch (_) { return d; } },
  set(k, v) { try { localStorage.setItem('ferrolho.' + k, v); } catch (_) { /* ignore */ } },
};
let lang = LS.get('lang', 'pt');
const t = (k, vars) => {
  let s = (I18N[lang] && I18N[lang][k]) ?? I18N.pt[k] ?? k;
  if (vars && typeof s === 'string') for (const [a, b] of Object.entries(vars)) s = s.split('{' + a + '}').join(b);
  return s;
};

const connDesc = (c) => (lang === 'en' && c.description_en) || c.description;

function applyTheme() {
  const th = LS.get('theme', 'light');
  if (th === 'auto') document.documentElement.removeAttribute('data-theme');
  else document.documentElement.dataset.theme = th;
}
applyTheme();
document.documentElement.lang = lang === 'pt' ? 'pt-BR' : 'en';

// ---------------------------------------------------------------- DOM helpers
const SVGNS = 'http://www.w3.org/2000/svg';
const ICONS = {
  lock: 'M7 11V7a5 5 0 0110 0v4M5 11h14v10H5z',
  card: 'M3 5h18v14H3zM3 10h18M7 15h4',
  note: 'M6 3h9l4 4v14H6zM14 3v5h5M9 13h7M9 17h7',
  shield: 'M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6zM9 12l2 2 4-4',
  qr: 'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h3v3h-3zM20 14v3M14 20h3M20 20h1',
  power: 'M12 3v9M7 6.3a7.5 7.5 0 1010 0',
  menu: 'M4 6h16M4 12h16M4 18h16',
  key: 'M21 2l-2 2m-7.6 7.6a5 5 0 11-7 7 5 5 0 017-7zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4',
  search: 'M21 21l-4.3-4.3M11 18a7 7 0 100-14 7 7 0 000 14z',
  plus: 'M12 5v14M5 12h14',
  eye: 'M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12zM12 15a3 3 0 100-6 3 3 0 000 6z',
  eyeOff: 'M17.9 17.9A10 10 0 0112 19C6 19 2 12 2 12a18 18 0 015-5.9M9.9 4.2A9 9 0 0112 4c6 0 10 8 10 8a18 18 0 01-2.2 3.2M1 1l22 22',
  copy: 'M9 9h11v11H9zM5 15H4V4h11v1',
  trash: 'M3 6h18M8 6V4h8v2M19 6l-1 14H6L5 6M10 11v6M14 11v6',
  edit: 'M12 20h9M16.5 3.5a2.1 2.1 0 013 3L7 19l-4 1 1-4z',
  chevR: 'M9 6l6 6-6 6',
  cloud: 'M18 10a6 6 0 00-11.7-1.5A4.5 4.5 0 007 18h11a4 4 0 000-8z',
  upload: 'M12 16V4M7 9l5-5 5 5M4 20h16',
  download: 'M12 4v12M7 11l5 5 5-5M4 20h16',
  refresh: 'M3 12a9 9 0 0115-6.7L21 8M21 3v5h-5M21 12a9 9 0 01-15 6.7L3 16M3 21v-5h5',
  list: 'M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01',
  sparkle: 'M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8zM19 16l.7 2.3L22 19l-2.3.7L19 22l-.7-2.3L16 19l2.3-.7z',
  sun: 'M12 17a5 5 0 100-10 5 5 0 000 10zM12 1v2M12 21v2M4.2 4.2l1.4 1.4M18.4 18.4l1.4 1.4M1 12h2M21 12h2M4.2 19.8l1.4-1.4M18.4 5.6l1.4-1.4',
  x: 'M18 6L6 18M6 6l12 12',
  dots: 'M12 5h.01M12 12h.01M12 19h.01',
  folder: 'M3 7a2 2 0 012-2h4l2 2h8a2 2 0 012 2v9a2 2 0 01-2 2H5a2 2 0 01-2-2z',
  layers: 'M12 2l10 5-10 5L2 7zM2 17l10 5 10-5M2 12l10 5 10-5',
  check: 'M20 6L9 17l-5-5',
  wifi: 'M5 12.55a11 11 0 0114 0M1.42 9a16 16 0 0121.16 0M8.53 16.11a6 6 0 016.95 0M12 20h.01', users: 'M16 21v-2a4 4 0 00-4-4H6a4 4 0 00-4 4v2M9 11a4 4 0 100-8 4 4 0 000 8zM22 21v-2a4 4 0 00-3-3.9M16 3.1a4 4 0 010 7.8', landmark: 'M3 22h18M6 18v-7M10 18v-7M14 18v-7M18 18v-7M12 2L3 7h18z', globe: 'M21 12a9 9 0 11-18 0 9 9 0 0118 0zM3 12h18M12 3a14 14 0 010 18M12 3a14 14 0 000 18', tag: 'M20.6 13.4l-7.2 7.2a2 2 0 01-2.8 0L3 13V3h10l7.6 7.6a2 2 0 010 2.8zM7.5 7.5h.01', external: 'M15 3h6v6M10 14L21 3M18 13v6a2 2 0 01-2 2H5a2 2 0 01-2-2V8a2 2 0 012-2h6',
  chevronDown: 'M6 9l6 6 6-6', chevronRight: 'M9 6l6 6-6 6', chevronsDownUp: 'M7 20l5-5 5 5M7 4l5 5 5-5', chevronsUpDown: 'M7 15l5 5 5-5M7 9l5-5 5 5',
  building: 'M4 21V5a2 2 0 012-2h8a2 2 0 012 2v16M16 9h2a2 2 0 012 2v10M3 21h18M8 7h4M8 11h4M8 15h4',
  terminal: 'M4 17l6-6-6-6M12 19h8',
  gear: 'M12 15a3 3 0 100-6 3 3 0 000 6zM19.4 15a1.7 1.7 0 00.3 1.8l.1.1a2 2 0 11-2.8 2.8l-.1-.1a1.7 1.7 0 00-1.8-.3 1.7 1.7 0 00-1 1.5V21a2 2 0 11-4 0v-.1a1.7 1.7 0 00-1-1.5 1.7 1.7 0 00-1.8.3l-.1.1a2 2 0 11-2.8-2.8l.1-.1a1.7 1.7 0 00.3-1.8 1.7 1.7 0 00-1.5-1H3a2 2 0 110-4h.1a1.7 1.7 0 001.5-1 1.7 1.7 0 00-.3-1.8l-.1-.1a2 2 0 112.8-2.8l.1.1a1.7 1.7 0 001.8.3H9a1.7 1.7 0 001-1.5V3a2 2 0 114 0v.1a1.7 1.7 0 001 1.5 1.7 1.7 0 001.8-.3l.1-.1a2 2 0 112.8 2.8l-.1.1a1.7 1.7 0 00-.3 1.8V9a1.7 1.7 0 001.5 1H21a2 2 0 110 4h-.1a1.7 1.7 0 00-1.5 1z',
  heart: 'M12 21s-7.5-4.6-9.5-9.3C1 8 3 4.5 6.5 4.5c2 0 3.8 1.2 5.5 3.2 1.7-2 3.5-3.2 5.5-3.2C21 4.5 23 8 21.5 11.7 19.5 16.4 12 21 12 21z',
  star: 'M12 2l3.1 6.3 6.9 1-5 4.9 1.2 6.8L12 17.8 5.8 21l1.2-6.8-5-4.9 6.9-1z',
  share: 'M4 12v7a1 1 0 001 1h14a1 1 0 001-1v-7M16 6l-4-4-4 4M12 2v13',
  external: 'M18 13v6H5V6h6M15 3h6v6M10 14L21 3',
  mail: 'M3 6h18v12H3zM3 7l9 7 9-7',
  puzzle: 'M15.39 4.39a1 1 0 0 0 1.68-.474 2.5 2.5 0 1 1 3.014 3.015 1 1 0 0 0-.474 1.68l1.683 1.682a2.414 2.414 0 0 1 0 3.414L19.61 15.39a1 1 0 0 1-1.68-.474 2.5 2.5 0 1 0-3.014 3.015 1 1 0 0 1 .474 1.68l-1.683 1.682a2.414 2.414 0 0 1-3.414 0L8.61 19.61a1 1 0 0 0-1.68.474 2.5 2.5 0 1 1-3.014-3.015 1 1 0 0 0 .474-1.68l-1.683-1.682a2.414 2.414 0 0 1 0-3.414L4.39 8.61a1 1 0 0 1 1.68.474 2.5 2.5 0 1 0 3.014-3.015 1 1 0 0 1-.474-1.68l1.683-1.682a2.414 2.414 0 0 1 3.414 0z',
  phone: 'M7 2h10a2 2 0 012 2v16a2 2 0 01-2 2H7a2 2 0 01-2-2V4a2 2 0 012-2zM12 18h.01',
  users: 'M16 21v-2a4 4 0 00-4-4H6a4 4 0 00-4 4v2M9 11a4 4 0 100-8 4 4 0 000 8zM22 21v-2a4 4 0 00-3-3.87M16 3.13a4 4 0 010 7.75',
  globe: 'M12 21a9 9 0 100-18 9 9 0 000 18zM3 12h18M12 3a14 14 0 010 18M12 3a14 14 0 000 18',
  fingerprint: 'M12 11a2 2 0 00-2 2c0 3-1 5-2 7M12 7a6 6 0 00-6 6c0 2 0 3-.5 5M12 3a10 10 0 00-10 10M17 20c.5-2 1-4 1-7a6 6 0 00-9-5.2M22 13c0 3-.5 5-1 7M12 15c0 3-.5 5-1.5 7',
};
function icon(name, size) {
  const s = document.createElementNS(SVGNS, 'svg');
  s.setAttribute('viewBox', '0 0 24 24');
  s.setAttribute('class', 'i');
  s.setAttribute('aria-hidden', 'true');
  if (size) { s.style.width = size + 'px'; s.style.height = size + 'px'; }
  const p = document.createElementNS(SVGNS, 'path');
  p.setAttribute('d', ICONS[name] || '');
  s.append(p);
  return s;
}

function h(tag, attrs, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v === undefined || v === null || v === false) continue;
    if (k === 'class') e.className = v;
    else if (k === 'style') e.style.cssText = v; // CSSOM is allowed by CSP; setAttribute('style') is not
    else if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k === 'value') e.value = v;
    else e.setAttribute(k, v === true ? '' : v);
  }
  for (const k of kids.flat(Infinity)) if (k !== null && k !== undefined && k !== false) e.append(k.nodeType ? k : document.createTextNode(String(k)));
  return e;
}

function btn(label, opts = {}) {
  const { cls = '', ic, onclick, title, disabled } = opts;
  const b = h('button', { class: 'btn ' + cls, type: 'button', title, 'aria-label': title || label || undefined, disabled }, ic ? icon(ic) : null, label ? h('span', {}, label) : null);
  if (onclick) b.addEventListener('click', onclick);
  return b;
}
const iconBtn = (ic, title, onclick, cls = '') => btn('', { cls: 'icon ' + cls, ic, title, onclick });

function ago(iso) {
  const sec = (Date.now() - new Date(iso).getTime()) / 1000;
  if (!isFinite(sec)) return '';
  if (sec < 45) return t('now');
  const rtf = new Intl.RelativeTimeFormat(lang === 'pt' ? 'pt-BR' : 'en', { numeric: 'auto' });
  for (const [unit, s] of [['year', 31536000], ['month', 2592000], ['day', 86400], ['hour', 3600], ['minute', 60]]) {
    if (sec >= s) return rtf.format(-Math.floor(sec / s), unit);
  }
  return t('now');
}
const fullDate = (iso) => new Date(iso).toLocaleString(lang === 'pt' ? 'pt-BR' : 'en');

// ---------------------------------------------------------------- API / toast / clipboard
const $app = document.getElementById('app');
const toasts = h('div', { class: 'toasts' });
document.body.append(toasts);

function toast(msg, isErr) {
  const el = h('div', { class: 'toast' + (isErr ? ' err' : '') }, isErr ? null : icon('check'), msg);
  toasts.append(el);
  setTimeout(() => el.remove(), isErr ? 5000 : 2600);
}

async function api(path, method = 'GET', body) {
  const opt = { method, headers: { 'X-Ferrolho': '1' }, credentials: 'same-origin' };
  if (body !== undefined) { opt.body = JSON.stringify(body); opt.headers['Content-Type'] = 'application/json'; }
  const r = await fetch('/api/' + path, opt);
  const j = await r.json().catch(() => ({}));
  if (r.status === 401 && !path.startsWith('unlock')) { showAuth({ msg: t('idle') }); throw new Error(t('locked')); }
  if (!r.ok) { const e = new Error(j.error || r.statusText); e.code = j.code; e.status = r.status; throw e; }
  return j;
}

let clipTimer = null;
async function copyText(text) {
  try { await navigator.clipboard.writeText(text); } catch (_) { toast('Clipboard indisponível', true); return; }
  const secs = +LS.get('clip', '30');
  toast(t('copied') + (secs ? t('clearsIn', { s: secs }) : ''));
  clearTimeout(clipTimer);
  if (secs) clipTimer = setTimeout(() => navigator.clipboard.writeText('').catch(() => {}), secs * 1000);
}

// ---------------------------------------------------------------- modal / menu / confirm
let modalStack = [];
function modal({ title, body, actions, wide, center }) {
  const ov = h('div', { class: 'overlay' + (center ? ' center' : '') });
  const close = () => { ov.remove(); modalStack = modalStack.filter((m) => m !== close); };
  const foot = actions ? h('div', { class: 'modal-foot' }, actions(close)) : null;
  ov.append(h('div', { class: 'modal' + (wide ? ' wide' : ''), role: 'dialog', 'aria-label': title },
    h('div', { class: 'modal-head' }, h('h3', {}, title), iconBtn('x', t('close'), close)),
    h('div', { class: 'modal-body' }, body), foot));
  ov.addEventListener('mousedown', (e) => { if (e.target === ov) close(); });
  document.body.append(ov);
  modalStack.push(close);
  const f = ov.querySelector('input:not([readonly]):not([type=range]):not([type=checkbox]),textarea:not([readonly])');
  if (f) f.focus();
  return close;
}
const closeAllModals = () => { [...modalStack].forEach((c) => c()); };

function ask(title, message, { ok = t('del'), danger = true } = {}) {
  return new Promise((resolve) => {
    let done = false;
    const fin = (v, close) => { if (done) return; done = true; close(); resolve(v); };
    modal({ title, center: true, body: h('p', { class: 'help' }, message), actions: (close) => [
      btn(t('cancel'), { onclick: () => fin(false, close) }),
      btn(ok, { cls: danger ? 'danger solid' : 'primary', onclick: () => fin(true, close) }),
    ] });
  });
}

let openMenu = null;
function menu(anchor, items) {
  if (openMenu) openMenu();
  const m = h('div', { class: 'menu' }, items.filter(Boolean).map((it) =>
    h('button', { class: it.danger ? 'danger' : '', type: 'button', onclick: () => { close(); it.onclick(); } }, icon(it.icon), it.label)));
  const r = anchor.getBoundingClientRect();
  document.body.append(m);
  m.style.top = Math.max(10, Math.min(r.bottom + 6, window.innerHeight - m.offsetHeight - 10)) + 'px';
  m.style.left = Math.max(10, Math.min(r.right - m.offsetWidth, window.innerWidth - m.offsetWidth - 10)) + 'px';
  const onDoc = (e) => { if (!m.contains(e.target)) close(); };
  function close() { m.remove(); document.removeEventListener('mousedown', onDoc, true); openMenu = null; }
  setTimeout(() => document.addEventListener('mousedown', onDoc, true), 0);
  openMenu = close;
}

document.addEventListener('keydown', (e) => {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); if (S.unlocked) openPalette(); }
  else if (e.key === 'Escape') {
    if (openMenu) openMenu();
    else if (modalStack.length) modalStack[modalStack.length - 1]();
    else if (S.detail) { S.detail = null; renderDetail(); if (S.redrawRows) S.redrawRows(); }
  }
});

// ---------------------------------------------------------------- state
const S = {
  unlocked: false, tree: [], sel: null, // sel: {project, env} | {project, secrets:true}
  filter: '', side: '', open: new Set(), openGroups: new Set(), detail: null, vals: new Map(), redrawRows: null,
};
const els = {};
const vkey = (ctx, key) => ctx.project + '\u0000' + (ctx.env || '') + '\u0000' + key;
function askReauth() {
  return new Promise((resolve, reject) => {
    let done = false;
    const pw = h('input', { class: 'input', type: 'password', autocomplete: 'off', placeholder: t('password'), 'aria-label': t('password') });
    const err = h('div', { class: 'err' });
    const rkf = keyFilePicker();
    const fin = (ok, close) => { if (done) return; done = true; close(); ok ? resolve() : reject(new Error(t('cancelled'))); };
    let closeFn = null;
    const go = async (body) => {
      err.textContent = '';
      try { await api('reauth', 'POST', { ...body, keyfile: rkf.b64 || undefined }); pw.value = ''; fin(true, closeFn); } catch (e) { err.textContent = e.message; }
    };
    pw.addEventListener('keydown', (e) => { if (e.key === 'Enter') go({ password: pw.value }); });
    closeFn = modal({ title: t('reauthTitle'), center: true,
      body: h('div', {}, h('p', { class: 'help' }, t('reauthSub')), h('label', { class: 'field' }, h('span', {}, t('password')), pw), S.keyfile ? rkf.el : null, err),
      actions: (close) => [
        S.touchid ? btn(t('touch'), { ic: 'fingerprint', onclick: () => go({ touchid: true }) }) : null,
        btn(t('cancel'), { onclick: () => fin(false, close) }),
        btn(t('confirm'), { cls: 'primary', onclick: () => go({ password: pw.value }) }),
      ] });
  });
}
async function withReauth(fn) {
  try { return await fn(); } catch (e) { if (e.code !== 'reauth') throw e; await askReauth(); return fn(); }
}
const reveal = (ctx, key) => withReauth(() => api('reveal?' + new URLSearchParams({ project: ctx.project, env: ctx.env || '', key })));
const curProject = () => S.tree.find((p) => p.name === (S.sel && S.sel.project));
const curEnv = () => { const p = curProject(); return p && S.sel && S.sel.env ? p.envs.find((e) => e.name === S.sel.env) : null; };

function select(sel, detailKey = null) {
  S.sel = sel; S.page = null; S.filter = ''; S.detail = detailKey; S.vals.clear();
  if (sel) { S.open.add(sel.project); const pr = S.tree.find((x) => x.name === sel.project); if (pr && pr.group) S.openGroups.add(pr.group); }
  renderSidebar(); renderContent(); renderDetail();
}

// ---------------------------------------------------------------- auth screen
function weakReason(pw) { // mirrors vault.CheckPassword; returns index into t('pwWeak') or -1
  const r = [...pw];
  if (r.length < 12) return 0;
  if (new Set(r).size < 6) return 2;
  const seq = (st) => r.every((c, i) => i === 0 || c.codePointAt(0) - r[i - 1].codePointAt(0) === st);
  if (seq(0) || seq(1) || seq(-1)) return 2;
  const low = pw.toLowerCase(), letters = low.replace(/[^\p{L}]/gu, '');
  for (const w of ['password', 'senha', 'qwerty', 'qwertyuiop', 'asdfgh', 'letmein', 'welcome', 'admin', 'iloveyou', 'master', 'abc123', '123456', '654321', '111111', '000000', 'ferrolho', 'changeme', 'trustno1', 'dragon', 'football', 'monkey', 'bemvindo', 'mudar123'])
    if (low === w || letters === w || (low.includes(w) && r.length < 20)) return 3;
  const classes = [/\p{Ll}/u, /\p{Lu}/u, /\p{Nd}/u, /[^\p{L}\p{Nd}]/u].filter((re) => re.test(pw)).length;
  if (classes < 3 && r.length < 16) return 1;
  return -1;
}
function strength(pw) {
  let s = 0;
  if (pw.length >= 8) s++;
  if (pw.length >= 12) s++;
  if (/[a-z]/.test(pw) && /[A-Z]/.test(pw) && /\d/.test(pw)) s++;
  if (pw.length >= 16 || (/[^A-Za-z0-9]/.test(pw) && pw.length >= 12)) s++;
  return pw ? Math.max(1, Math.min(4, s)) : 0;
}

// Brand mark: the Ferrolho tower with a keyhole — same artwork as favicon.svg (the rounded gradient square comes from .logo-mark).
function boltMark() {
  const s = document.createElementNS(SVGNS, 'svg');
  s.setAttribute('viewBox', '0 0 128 128'); s.setAttribute('aria-hidden', 'true');
  s.style.width = '100%'; s.style.height = '100%';
  const add = (d, fill, opacity) => { const e = document.createElementNS(SVGNS, 'path'); e.setAttribute('d', d); e.setAttribute('fill', fill); if (opacity) e.setAttribute('opacity', opacity); s.append(e); };
  add('M32 30 Q32 28 35 27 L46 23 Q48 22 48 25 V33 L56 30 V22 L64 19 L72 22 V30 L80 33 V25 Q80 22 83 24 L93 27 Q96 28 96 31 V43 Q96 46 94 49 L88 55 L96 96 Q64 82 32 96 L40 55 L34 47 Q32 44 32 41 Z', '#fff');
  add('M92 27 Q96 28 96 31 V43 Q96 46 94 49 L88 55 L96 96 L87 92 L80 51 L92 42Z', '#e95b21', '.48');
  add('M37 49 L64 40 L91 49 L88 54 L64 46 L40 54Z', '#752e0c');
  add('M64 57 A8 8 0 0 1 68.5 71.6 L71.5 83 Q72 85 70 85 H58 Q56 85 56.5 83 L59.5 71.6 A8 8 0 0 1 64 57Z', '#752e0c');
  add('M32 96 Q64 82 96 96 L107 106 Q64 89 21 106Z', '#752e0c');
  add('M19 106 Q64 78 109 106 Q64 90 19 106Z', '#e95b21');
  return s;
}
function logo() { return h('div', { class: 'logo' }, h('div', { class: 'logo-mark' }, boltMark()), 'Ferrolho'); }

async function showAuth(o = {}) {
  S.unlocked = false; S.vals.clear(); S.detail = null; closeAllModals();
  if (S.totpTimer) { clearInterval(S.totpTimer); S.totpTimer = null; }
  const st = o.state || await api('state').catch(() => ({}));
  if (st.vault) S.vault = st.vault;
  const setup = o.setup !== undefined ? o.setup : !st.exists;
  const touch = o.touch !== undefined ? o.touch : st.touchid;
  const hello = !!st.hello, fido = !!st.fido;
  const msg = o.msg;
  S.keyfile = !!st.keyfile; S.touchid = !!st.touchid; S.app = !!st.app; S.quit = !!st.quit;
  const pw = h('input', { class: 'input', type: 'password', autocomplete: 'off', placeholder: t('password'), 'aria-label': t('password') });
  const pw2 = h('input', { class: 'input', type: 'password', autocomplete: 'off', placeholder: t('repeat') });
  const err = h('div', { class: 'err' }, msg || '');
  const meter = h('div', { class: 'meter' }, h('i'), h('i'), h('i'), h('i'));
  const meterLabel = h('div', { class: 'faint', style: 'font-size:12px;margin-top:4px;min-height:18px' });
  const kf = keyFilePicker(t('keyfileChoose'));
  const wantKf = h('input', { type: 'checkbox' });
  pw.addEventListener('input', () => {
    if (!setup) return;
    const s = strength(pw.value);
    const wr = weakReason(pw.value);
    meter.className = 'meter s' + (wr >= 0 ? Math.min(s, 1) : Math.max(s, 3));
    meterLabel.textContent = pw.value ? (wr >= 0 ? t('pwWeak')[wr] : t('strength')[3]) : '';
  });
  const go = async () => {
    err.textContent = '';
    try {
      if (setup && pw.value !== pw2.value) throw new Error(t('mismatch'));
      if (setup && weakReason(pw.value) >= 0) throw new Error(t('pwWeak')[weakReason(pw.value)]);
      let keyfile;
      if (setup && wantKf.checked) {
        if (!kf.b64) { const k = crypto.getRandomValues(new Uint8Array(64)); saveBlob(k, 'ferrolho.keyfile'); kf.b64 = b64(k); }
      }
      if (!setup && S.keyfile) { if (!kf.b64) throw new Error(t('keyfileNeed')); }
      keyfile = kf.b64 || undefined;
      await api(setup ? 'setup' : 'unlock', 'POST', { password: pw.value, keyfile });
      pw.value = pw2.value = '';
      enterMain();
    } catch (e) { err.textContent = e.message; }
  };
  const onEnter = (e) => { if (e.key === 'Enter') go(); };
  pw.addEventListener('keydown', onEnter); pw2.addEventListener('keydown', onEnter);
  const tryTouch = async () => {
    err.textContent = '';
    try {
      if (S.keyfile && !kf.b64) throw new Error(t('keyfileNeed'));
      await api('unlock-touchid', 'POST', { keyfile: kf.b64 || undefined }); enterMain();
    } catch (e) { err.textContent = e.message; }
  };
  const tryHello = async () => {
    err.textContent = '';
    try {
      if (S.keyfile && !kf.b64) throw new Error(t('keyfileNeed'));
      await api('unlock-hello', 'POST', { keyfile: kf.b64 || undefined }); enterMain();
    } catch (e) { err.textContent = e.message; }
  };
  const tryFido = async () => {
    err.textContent = '';
    try {
      if (S.keyfile && !kf.b64) throw new Error(t('keyfileNeed'));
      if (location.hostname !== 'localhost') { location.href = 'http://localhost:' + location.port + '/#fido'; return; }
      await fidoUnlock(kf.b64 || undefined); enterMain();
    } catch (e) { err.textContent = e.message; }
  };
  const quick = [touch ? btn(t('touch'), { cls: 'block', ic: 'fingerprint', onclick: tryTouch }) : null,
    hello ? btn(t('helloUse'), { cls: 'block', ic: 'fingerprint', onclick: tryHello }) : null,
    fido ? btn(t('fidoUse'), { cls: 'block', ic: 'key', onclick: tryFido }) : null].filter(Boolean);
  const vsel = (st.vaults && st.vaults.length > 1) ? h('select', { class: 'input vsel', 'aria-label': t('switchVault') }, st.vaults.map((n) => h('option', { value: n }, n))) : null;
  if (vsel) { vsel.value = st.vault; vsel.addEventListener('change', async () => { await api('vaults/select', 'POST', { name: vsel.value }); showAuth({ msg: ' ' }); }); }
  $app.replaceChildren(h('div', { class: 'auth' }, h('div', { class: 'auth-card' },
    logo(),
    h('h1', {}, setup ? t('setupTitle') : t('unlockTitle')),
    h('p', { class: 'sub' }, setup ? t('setupSub') : t('unlockSub')),
    vsel,
    h('label', { class: 'field' }, h('span', {}, t('password')), pw),
    setup ? [meter, meterLabel, h('label', { class: 'field' }, h('span', {}, t('repeat')), pw2), h('label', { class: 'chk-line' }, wantKf, h('span', {}, t('keyfileRequire')))] : null,
    !setup && st.keyfile ? h('div', { class: 'field' }, h('span', {}, t('keyfileUse')), kf.el) : null,
    err,
    h('div', { style: 'margin-top:14px' }, btn(setup ? t('createVault') : t('unlock'), { cls: 'primary block', onclick: go })),
    quick.length && !setup ? [h('div', { class: 'divider' }, t('or')), h('div', { class: 'quick-btns' }, quick)] : null,
    !setup ? h('div', { style: 'margin-top:12px;text-align:center' }, btn(t('recoveryUse'), { cls: 'ghost sm', onclick: () => openRecoveryUnlock(enterMain) })) : null,
    st.version ? h('div', { class: 'auth-ver' }, /^v?\d/.test(st.version) ? 'Ferrolho v' + st.version.replace(/^v/, '') : 'Ferrolho ' + st.version) : null)));
  pw.focus();
  if (!setup && !st.keyfile && !msg) { if (touch) tryTouch(); else if (hello) tryHello(); else if (fido && location.hash === '#fido' && location.hostname === 'localhost') tryFido(); }
}

// ---- Quick unlock: Windows Hello and security keys / passkeys (WebAuthn + PRF)
const FIDO_SALT_LABEL = 'ferrolho fido unlock v1';
async function fidoKey(prfBytes) {
  const base = await crypto.subtle.importKey('raw', prfBytes, 'HKDF', false, ['deriveKey']);
  return crypto.subtle.deriveKey({ name: 'HKDF', hash: 'SHA-256', salt: new Uint8Array(), info: new TextEncoder().encode(FIDO_SALT_LABEL) }, base, { name: 'AES-GCM', length: 256 }, false, ['encrypt', 'decrypt']);
}
async function fidoPrf(credId, salt) {
  const cred = await navigator.credentials.get({ publicKey: { challenge: crypto.getRandomValues(new Uint8Array(32)), rpId: 'localhost', timeout: 60000, userVerification: 'required',
    allowCredentials: [{ type: 'public-key', id: credId }], extensions: { prf: { eval: { first: salt } } } } });
  const res = cred && cred.getClientExtensionResults().prf;
  if (!res || !res.results || !res.results.first) throw new Error(t('fidoNoPrf'));
  return new Uint8Array(res.results.first);
}
async function fidoUnlock(keyfile) {
  if (!window.PublicKeyCredential) throw new Error(t('fidoNoSupport'));
  const info = await api('fido/info', 'POST', {});
  const prf = await fidoPrf(unb64(info.cred_id), unb64(info.salt));
  const blob = unb64(info.blob);
  let pw;
  try { pw = new TextDecoder().decode(await crypto.subtle.decrypt({ name: 'AES-GCM', iv: blob.slice(0, 12) }, await fidoKey(prf), blob.slice(12))); } catch (_) { throw new Error(t('fidoStale')); }
  await api('unlock', 'POST', { password: pw, keyfile });
}
function pwPrompt(title, help, run) {
  const pw = h('input', { class: 'input', type: 'password', autocomplete: 'current-password', placeholder: t('password') });
  const kf = keyFilePicker(t('keyfileUse'));
  const err = h('div', { class: 'err' });
  let closeFn;
  const go = async () => { err.textContent = ''; try { if (S.keyfile && !kf.b64) throw new Error(t('keyfileNeed')); await run(pw.value, kf.b64 || undefined); closeFn(); } catch (e) { err.textContent = e.message; } };
  pw.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(); });
  closeFn = modal({ title, center: true, body: h('div', {}, h('p', { class: 'help' }, help), h('label', { class: 'field' }, h('span', {}, t('password')), pw), S.keyfile ? kf.el : null, err),
    actions: (c) => [btn(t('cancel'), { onclick: c }), btn(t('confirm'), { cls: 'primary', onclick: go })] });
  setTimeout(() => pw.focus(), 50);
}
function helloEnable(done) {
  pwPrompt(t('helloName'), t('helloAsk'), async (password, keyfile) => { await api('hello', 'POST', { action: 'enable', password, keyfile }); toast(t('quickDone')); done(); });
}
function fidoEnable(done) {
  if (!window.PublicKeyCredential) { toast(t('fidoNoSupport'), true); return; }
  if (location.hostname !== 'localhost') {
    ask(t('fidoName'), t('fidoLocalhost'), { ok: t('fidoOpen') }).then((ok) => { if (ok) location.href = 'http://localhost:' + location.port + '/'; });
    return;
  }
  pwPrompt(t('fidoName'), t('fidoAsk'), async (password, keyfile) => {
    await api('reauth', 'POST', { password, keyfile });
    const salt = crypto.getRandomValues(new Uint8Array(32));
    const created = await navigator.credentials.create({ publicKey: { challenge: crypto.getRandomValues(new Uint8Array(32)), rp: { id: 'localhost', name: 'Ferrolho' },
      user: { id: crypto.getRandomValues(new Uint8Array(16)), name: S.vault || 'ferrolho', displayName: 'Ferrolho · ' + (S.vault || '') },
      pubKeyCredParams: [{ type: 'public-key', alg: -7 }, { type: 'public-key', alg: -257 }], timeout: 60000, attestation: 'none',
      authenticatorSelection: { userVerification: 'required', residentKey: 'discouraged' }, extensions: { prf: {} } } });
    const ext = created.getClientExtensionResults().prf;
    if (!ext || !ext.enabled) throw new Error(t('fidoNoPrf'));
    const credId = new Uint8Array(created.rawId);
    const prf = await fidoPrf(credId, salt);
    const iv = crypto.getRandomValues(new Uint8Array(12));
    const ct = new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv }, await fidoKey(prf), new TextEncoder().encode(password)));
    const blob = new Uint8Array(12 + ct.length); blob.set(iv); blob.set(ct, 12);
    await api('fido/enable', 'POST', { cred_id: b64(credId), salt: b64(salt), blob: b64(blob) });
    toast(t('quickDone')); done();
  });
}
async function quickOff(which, done) {
  if (!(await ask(t('confirmTitle'), t('quickOffAsk')))) return;
  try { await withReauth(() => api(which === 'hello' ? 'hello' : 'fido/disable', 'POST', which === 'hello' ? { action: 'disable' } : {})); toast(t('saved')); done(); } catch (e) { toast(e.message, true); }
}

async function boot() {
  const s = await api('state');
  S.touchid = !!s.touchid; S.keyfile = !!s.keyfile; S.app = !!s.app; S.quit = !!s.quit; S.restricted = !!s.restricted; S.version = s.version || ''; S.vault = s.vault || S.vault;
  if (s.unlocked) return enterMain();
  showAuth({ state: s });
}

// ---------------------------------------------------------------- shell
// Avisa quando o programa foi atualizado em disco (brew, npm, atualização) e este processo ainda é o antigo.
async function checkStale() {
  if (!S.unlocked || S.restricted || document.getElementById('stale-bar')) return;
  try {
    const st = await api('state');
    if (!st.stale) return;
    const bar = h('div', { id: 'stale-bar', class: 'stale-bar', role: 'status' }, h('span', {}, t(S.app || S.quit ? 'staleMsg' : 'staleMsgTerm')),
      btn(t('staleLater'), { cls: 'sm', onclick: () => bar.remove() }));
    document.body.prepend(bar);
  } catch (_) { /* sem rede local: ignora */ }
}

async function enterMain() {
  S.unlocked = true;
  S.home = localStorage.getItem('fl-home') === 'passwords' ? 'passwords' : 'projects';
  try { const st = await api('state'); S.vault = st.vault || S.vault; } catch (_) { /* keep last known */ }
  buildShell();
  await refresh();
  maybeShowWhatsNew();
  checkStale(); window.addEventListener('focus', checkStale);
}

async function refresh() {
  S.tree = await api('tree');
  try { S.cats = (await api('categories')).list || []; } catch (_) { S.cats = S.cats || []; }
  try { const hh = await api('health'); const mine = (l) => (l || []).filter((x) => x.project === PW).length; S.pwHealth = { weak: mine(hh.weak), reused: (hh.reused || []).filter((g) => g.some((x) => x.project === PW)).length, old: mine(hh.old) }; } catch (_) { S.pwHealth = null; }
  if (S.sel && !curProject()) S.sel = null;
  if (S.sel && S.sel.env && !curEnv()) S.sel = { project: S.sel.project, secrets: true };
  renderSidebar(); renderContent(); renderDetail();
}

// Version tag: shows the installed version; clicking asks GitHub for the latest
// release (the only network call, and only when the user asks for it).
function versionTag() {
  if (!S.version) return null;
  const a = h('a', { class: 'vtag', href: '#', title: t('verTip') }, 'v' + S.version.replace(/^v/, ''));
  let busy = false, url = 'https://github.com/lvdamaceno/ferrolho/releases/latest';
  a.addEventListener('click', async (e) => {
    e.preventDefault();
    if (a.classList.contains('old')) {
      if (busy) return; busy = true; const label = a.textContent; a.textContent = t('verDownloading');
      try { const r = await api('update-download', 'POST', {}); toast(t('verDownloaded', { p: r.path })); a.textContent = label; }
      catch (err) { a.textContent = label; toast(err.message || t('verDlFail'), true); }
      busy = false; return;
    }
    if (busy) return; busy = true; a.className = 'vtag'; a.textContent = t('verChecking');
    try {
      const r = await api('update-check', 'POST', {}); url = r.url || url;
      if (!r.known) { a.textContent = 'v' + S.version.replace(/^v/, ''); toast(t('verUnknown')); }
      else if (r.outdated) { a.className = 'vtag old'; a.textContent = t('verOld') + ' ' + r.latest; a.title = t('verOldTip'); }
      else { a.className = 'vtag ok'; a.textContent = '✓ ' + t('verOk'); }
    } catch (err) { a.textContent = 'v' + S.version.replace(/^v/, ''); toast(err.message || t('verFail'), true); }
    busy = false;
  });
  return a;
}

function buildShell() {
  els.search = h('input', { class: 'input', placeholder: t('search'), 'aria-label': t('search') });
  els.search.addEventListener('input', () => {
    S.side = els.search.value.trim().toLowerCase();
    if (S.sel || S.page) { S.sel = null; S.page = null; S.detail = null; renderDetail(); }
    renderContent();
  });
  els.content = h('main', { class: 'content' });
  els.detail = h('aside', { class: 'detail' });
  els.body = h('div', { class: 'body' }, els.content);
  const nav = (label, ic, fn, title) => btn(label, { cls: 'ghost sm nav-btn', ic, onclick: fn, title: title || label });
  const home = h('a', { class: 'brand', href: '#', title: t('home'), onclick: (e) => { e.preventDefault(); els.search.value = ''; S.side = ''; select(null); } }, logo());
  els.layout = h('div', { class: 'layout' },
    h('header', { class: 'topbar' }, home,
      S.vault ? h('span', { class: 'vault-chip', title: t('vaultChipTip') }, icon('lock', 13), S.vault) : null,
      versionTag(),
      h('div', { class: 'search top-search' }, icon('search'), els.search, h('kbd', {}, '⌘K')),
      h('span', { class: 'grow' }),
      h('nav', { class: 'top-nav' },
        nav(t('shareShort'), 'share', openShare, t('shareTitle')),
        nav(t('generatorShort'), 'sparkle', openGenerator, t('generator')),
        S.restricted ? null : nav(t('contactShort'), 'mail', openContact, t('contactTip')),
        S.restricted ? null : h('a', { class: 'btn sm sponsor', href: 'https://github.com/sponsors/lvdamaceno', target: '_blank', rel: 'noopener noreferrer', title: t('sponsorTip') }, icon('heart', 14), t('sponsor'))),
      h('span', { class: 'acct' }, accountMenuBtn())),
    els.body);
  $app.replaceChildren(els.layout);
}

// ---------------------------------------------------------------- sidebar
function renderSidebar() {} // the sidebar was replaced by the home grid + top bar

// ---------------------------------------------------------------- content
function renderContent() {
  if (!els.content) return;
  S.redrawRows = null;
  if (S.page === 'guide') return els.content.replaceChildren(guideView());
  if (S.page === 'share') return els.content.replaceChildren(shareView());
  if (!S.tree.length) return els.content.replaceChildren(welcome());
  if (!S.sel) return els.content.replaceChildren(homeView());
  const p = curProject();
  if (!p) return els.content.replaceChildren(homeView());
  let page;
  if (S.sel.secrets) page = listView({ ctx: { project: p.name, env: '' }, title: t('secretsNotes'), items: p.secrets, kind: 'secret', env: null });
  else {
    const e = curEnv();
    if (!e) return els.content.replaceChildren(homeView());
    page = listView({ ctx: { project: p.name, env: e.name }, title: e.name, items: e.vars, kind: 'var', env: e });
  }
  // breadcrumbs + project title + tabs (environments and secrets)
  const crumbs = page.querySelector('.crumbs');
  crumbs.replaceChildren(...[
    h('a', { href: '#', class: 'crumb', onclick: (ev) => { ev.preventDefault(); select(null); } }, icon('layers', 13), t('projects')),
    p.group ? h('span', { class: 'sep' }, '›') : null, p.group ? h('span', {}, p.group) : null,
    h('span', { class: 'sep' }, '›'), h('b', {}, p.name)].filter(Boolean));
  const tabs = h('div', { class: 'tabs', role: 'tablist' },
    p.envs.map((e) => h('button', { class: 'tab' + (S.sel.env === e.name ? ' on' : ''), role: 'tab', onclick: () => select({ project: p.name, env: e.name }) },
      icon('layers', 14), e.name, h('span', { class: 'n' }, e.vars.length))),
    h('button', { class: 'tab' + (S.sel.secrets ? ' on' : ''), role: 'tab', onclick: () => select({ project: p.name, secrets: true }) },
      icon('key', 14), t('secretsNotes'), h('span', { class: 'n' }, p.secrets.length)),
    h('button', { class: 'tab add', title: t('newEnv'), onclick: () => newEnv(p.name) }, icon('plus', 14), t('newEnv')));
  page.querySelector('.page-head').before(tabs);
  els.content.replaceChildren(page);
}

// Home: projects as cards, grouped by workspace (Project.group).
function homeView() {
  if (S.home === 'passwords') return passwordsView();
  const q = S.side;
  const tree = S.tree.filter((p) => p.name !== PW);
  const match = (p) => !q || p.name.toLowerCase().includes(q) || (p.group || '').toLowerCase().includes(q) || p.envs.some((e) => e.name.toLowerCase().includes(q));
  const groups = new Map();
  for (const p of tree.filter(match)) { const g = p.group || ''; if (!groups.has(g)) groups.set(g, []); groups.get(g).push(p); }
  const order = [...groups.keys()].sort((a, b) => (a === '' ? 1 : b === '' ? -1 : a.localeCompare(b)));
  // Collapsed workspaces are remembered; while searching everything stays open.
  if (!S.collapsed) { try { S.collapsed = new Set(JSON.parse(localStorage.getItem('fl-collapsed') || '[]')); } catch (_) { S.collapsed = new Set(); } }
  const col = S.collapsed, isCol = (g) => !q && col.has(g);
  const saveCol = () => { try { localStorage.setItem('fl-collapsed', JSON.stringify([...col])); } catch (_) { /* ignore */ } renderContent(); };
  // Connectors the projects of a group were imported from / are linked to (e.g. Render).
  const connName = (id) => (id === 'render' ? 'Render' : ((typeof CONNS !== 'undefined' && CONNS.find((c) => c.id === id)) || { name: id.charAt(0).toUpperCase() + id.slice(1) }).name);
  const connsOf = (list) => [...new Set(list.flatMap((p) => p.envs.map((e) => (e.render_service_id ? 'render' : e.link ? e.link.connector : '')).filter(Boolean)))].map(connName).sort();
  const allCol = order.length > 0 && order.every((g) => col.has(g));
  const card = (p) => {
    const nVars = p.envs.reduce((n, e) => n + e.vars.length, 0);
    const linked = p.envs.filter((e) => e.render_service_id || e.link).length;
    return h('button', { class: 'pcard', onclick: () => select(p.envs.length ? { project: p.name, env: p.envs[0].name } : { project: p.name, secrets: true }) },
      h('span', { class: 'pc-ic' }, icon('folder', 20)),
      h('span', { class: 'pc-name', title: p.name }, p.name),
      h('span', { class: 'pc-meta' }, t(p.envs.length === 1 ? 'cardEnvs1' : 'cardEnvs', { n: p.envs.length }) + ' · ' + t(nVars === 1 ? 'cardVars1' : 'cardVars', { n: nVars }) + ' · ' + t(p.secrets.length === 1 ? 'cardSecrets1' : 'cardSecrets', { n: p.secrets.length })),
      linked ? h('span', { class: 'chip ok pc-chip' }, h('span', { class: 'dot' }), t('cardLinked', { n: linked })) : null);
  };
  const newCard = h('button', { class: 'pcard new', onclick: newProject }, h('span', { class: 'pc-ic' }, icon('plus', 20)), h('span', { class: 'pc-name' }, t('newProject')));
  const sections = order.map((g) => h('section', { class: 'pgroup' + (isCol(g) ? ' collapsed' : '') },
    h('h3', { class: 'pgroup-title' },
      h('button', { class: 'pg-toggle', 'aria-expanded': String(!isCol(g)), title: t(isCol(g) ? 'wsExpand' : 'wsCollapse'), onclick: () => { col.has(g) ? col.delete(g) : col.add(g); saveCol(); } },
        icon(isCol(g) ? 'chevronRight' : 'chevronDown', 15), g ? icon('building', 15) : icon('folder', 15), g || t('noWorkspace'), h('span', { class: 'n' }, groups.get(g).length)),
      ...connsOf(groups.get(g)).map((c) => h('span', { class: 'ws-src', title: t('wsFrom', { c }) }, icon('cloud', 12), c)),
      h('button', { class: 'pg-add', title: t('wsAddProject', { w: g || t('noWorkspace') }), 'aria-label': t('wsAddProject', { w: g || t('noWorkspace') }), onclick: () => newProject(g) }, icon('plus', 14)),
      g ? wsMenuBtn(g, groups.get(g).length) : null),
    isCol(g) ? null : h('div', { class: 'cards' }, groups.get(g).map(card))));
  return h('div', { class: 'page home' }, homeTabs(),
    h('div', { class: 'page-head' },
      h('div', { class: 'title' }, h('h1', {}, t('projects')), h('div', { class: 'meta' }, h('span', { class: 'muted' }, t('homeSub', { n: tree.length })))),
      h('div', { class: 'actions' }, order.length && !q ? btn(t(allCol ? 'wsExpandAll' : 'wsCollapseAll'), { ic: allCol ? 'chevronsUpDown' : 'chevronsDownUp', onclick: () => { if (allCol) col.clear(); else order.forEach((g) => col.add(g)); saveCol(); } }) : null, S.restricted ? null : btn(t('importShort'), { ic: 'download', onclick: importEverything }), btn(t('newProject'), { cls: 'primary', ic: 'plus', onclick: newProject }))),
    sections.length ? sections : h('div', { class: 'empty' }, h('h3', {}, t('noMatch'))),
    !q ? h('div', { class: 'cards add-row' }, newCard) : null);
}

function welcome() {
  return h('div', { class: 'welcome' },
    h('div', { class: 'big' }, icon('lock')),
    h('h2', {}, t('welcomeTitle')), h('p', {}, t('welcomeText')),
    h('div', { class: 'actions' },
      btn(t('connectRender'), { cls: 'primary', ic: 'cloud', onclick: importFromRender }),
      btn(t('newProject'), { ic: 'plus', onclick: newProject })));
}

function listView({ ctx, title, items, kind, env }) {
  const isVar = kind === 'var';
  const rows = h('div', {});
  const filterInput = h('input', { class: 'input', placeholder: t('filter'), 'aria-label': t('filter'), value: S.filter });
  const drawRows = () => {
    const f = S.filter.toLowerCase();
    const list = items.filter((it) => !f || it.key.toLowerCase().includes(f) || (it.tags || []).some((x) => x.includes(f)) || (it.kind || '').includes(f))
      .sort((a, b) => (b.favorite ? 1 : 0) - (a.favorite ? 1 : 0));
    if (!items.length) {
      rows.replaceChildren(h('div', { class: 'empty' }, h('h3', {}, t('emptyVars')), h('p', {}, t('emptyVarsHelp')),
        btn(isVar ? t('newVar') : t('newSecret'), { cls: 'primary', ic: 'plus', onclick: () => editItem(ctx, kind) })));
    } else if (!list.length) {
      rows.replaceChildren(h('div', { class: 'empty' }, h('h3', {}, t('noMatch'))));
    } else rows.replaceChildren(...list.map((it) => itemRow(it, ctx, kind)));
  };
  filterInput.addEventListener('input', () => { S.filter = filterInput.value; drawRows(); });
  drawRows();
  S.redrawRows = drawRows;

  const meta = h('div', { class: 'meta' }, h('span', { class: 'muted' }, items.length + ' ' + (isVar ? t('vars') : t('secretsCount'))));
  if (isVar) {
    meta.append(env.link
      ? h('span', { class: 'chip ok' }, h('span', { class: 'dot' }), cname(env.link.connector) + (env.link.workspace ? ' · ' + env.link.workspace : '') + ' · ' + env.link.name)
      : env.render_service_id
        ? h('span', { class: 'chip ok' }, h('span', { class: 'dot' }), t('renderLinked') + (env.render_workspace ? ' · ' + env.render_workspace : ''))
        : h('span', { class: 'chip' }, icon('cloud', 13), t('renderNone')));
  }
  const more = btn('', { cls: 'icon', ic: 'dots', title: t('actions') });
  more.addEventListener('click', () => menu(more, [
    isVar ? { icon: 'cloud', label: t('link'), onclick: () => pickConnector(ctx.project, ctx.env) } : null,
    isVar ? { icon: 'download', label: t('importEnv'), onclick: () => importEnv(ctx.project, ctx.env) } : null,
    isVar ? { icon: 'upload', label: t('exportEnv'), onclick: () => exportEnv(ctx.project, ctx.env) } : null,
    { icon: 'folder', label: t('moveProject'), onclick: () => moveProject(ctx.project) },
    { icon: 'trash', label: t('del') + ' ' + (isVar ? ctx.env : ctx.project), danger: true,
      onclick: async () => {
        try {
          if (isVar) {
            if (await ask(t('confirmTitle'), t('confirmDelEnv', { name: ctx.env }))) { await api('env', 'DELETE', { project: ctx.project, env: ctx.env }); S.sel = { project: ctx.project, secrets: true }; refresh(); }
          } else if (await ask(t('confirmTitle'), t('confirmDelProject', { name: ctx.project }))) { await api('env', 'DELETE', { project: ctx.project, env: '' }); S.sel = null; refresh(); }
        } catch (e) { toast(e.message, true); }
      } },
  ]));
  const renderActions = isVar && (env.render_service_id || env.link)
    ? h('div', { class: 'actions' },
      btn(t('diff'), { ic: 'refresh', onclick: () => renderDiff(ctx.project, ctx.env) }),
      btn(env.link ? t('pullHost') : t('pull'), { ic: 'download', onclick: () => renderPull(ctx.project, ctx.env) }),
      btn(env.link ? t('pushHost') : t('push'), { ic: 'upload', onclick: () => renderPush(ctx.project, ctx.env) }))
    : (isVar ? h('div', { class: 'actions' }, btn(t('link'), { ic: 'cloud', onclick: () => pickConnector(ctx.project, ctx.env) })) : null);

  return h('div', { class: 'page' },
    h('div', { class: 'crumbs' }, icon('folder', 13), ctx.project),
    h('div', { class: 'page-head' },
      h('div', { class: 'title' }, h('h1', { title }, title), meta),
      h('div', { class: 'actions' }, btn(isVar ? t('newVar') : t('newSecret'), { cls: 'primary', ic: 'plus', onclick: () => editItem(ctx, kind) }), more)),
    h('div', { class: 'toolbar' }, h('div', { class: 'search' }, icon('search'), filterInput), renderActions),
    h('div', { class: 'table' },
      h('div', { class: 'tr head' }, h('span', {}, t('name')), h('span', {}, t('value')), h('span', {}, t('updated')), h('span')),
      rows));
}

function itemRow(it, ctx, kind) {
  const k = vkey(ctx, it.key);
  const val = h('span', { class: 'cell-val' });
  const eyeBtn = iconBtn('eye', t('show'), () => {});
  const paint = () => {
    const v = S.vals.get(k);
    val.className = 'cell-val' + (v !== undefined ? ' shown' : '');
    val.textContent = v !== undefined ? v.replace(/\r?\n/g, ' ↵ ') : '••••••••••••';
    eyeBtn.replaceChildren(icon(v !== undefined ? 'eyeOff' : 'eye'));
    eyeBtn.title = v !== undefined ? t('hide') : t('show');
  };
  eyeBtn.addEventListener('click', async (e) => {
    e.stopPropagation();
    if (S.vals.has(k)) S.vals.delete(k);
    else { try { S.vals.set(k, (await reveal(ctx, it.key)).value); } catch (er) { toast(er.message, true); return; } }
    paint();
    if (S.detail === it.key) renderDetail();
  });
  paint();
  const copyBtn = iconBtn('copy', t('copy'), async (e) => {
    e.stopPropagation();
    try { copyText(S.vals.has(k) ? S.vals.get(k) : (await reveal(ctx, it.key)).value); } catch (er) { toast(er.message, true); }
  });
  return h('div', { class: 'tr body' + (S.detail === it.key ? ' sel' : ''), onclick: () => { S.detail = it.key; renderDetail(); if (S.redrawRows) S.redrawRows(); } },
    h('span', { class: 'cell-key', title: it.key }, it.favorite ? h('span', { class: 'star' }, icon('star', 12)) : null, it.key, it.kind ? h('span', { class: 'chip kind' }, kindLabel(it.kind)) : null, (it.tags || []).map((x) => h('span', { class: 'chip tag' }, x)), it.due ? h('span', { class: 'chip warn', title: t('dueTitle') }, '!') : null), val,
    h('span', { class: 'cell-time', title: fullDate(it.updated_at) }, ago(it.updated_at)),
    h('span', { class: 'cell-act' }, eyeBtn, copyBtn));
}

// ---------------------------------------------------------------- detail panel
function renderDetail() {
  if (!els.layout) return;
  const open = !!S.detail && !!S.sel;
  els.body.classList.toggle('has-detail', open);
  if (!open) { els.detail.remove(); return; }
  if (!els.detail.isConnected) els.body.append(els.detail);
  const p = curProject();
  const env = curEnv();
  const items = S.sel.secrets ? (p ? p.secrets : []) : (env ? env.vars : []);
  const it = items.find((x) => x.key === S.detail);
  if (!it) { S.detail = null; els.body.classList.remove('has-detail'); els.detail.remove(); return; }
  const kind = S.sel.secrets ? 'secret' : 'var';
  const ctx = { project: S.sel.project, env: S.sel.env || '' };
  const k = vkey(ctx, it.key);
  const box = h('div', { class: 'valbox masked' }, '••••••••••••');
  const histBox = h('div', {}, h('p', { class: 'help' }, t('revealHint')));
  const eye = btn('', { ic: 'eye' });
  const extraBox = h('div', {});
  let data = null;
  const paint = () => {
    extraBox.replaceChildren(S.vals.has(k) && data ? extrasBlock(ctx, it, data) : (S.totpTimer && (clearInterval(S.totpTimer), null), h('p', { class: 'help' }, t('revealHint'))));
    const shown = !!data && S.vals.has(k);
    box.className = 'valbox' + (shown ? '' : ' masked');
    box.textContent = shown ? data.value : '••••••••••••';
    eye.replaceChildren(icon(shown ? 'eyeOff' : 'eye'), h('span', {}, shown ? t('hide') : t('show')));
    if (!shown) { histBox.replaceChildren(h('p', { class: 'help' }, t('revealHint'))); return; }
    const old = (data.history || []).slice().reverse();
    histBox.replaceChildren(h('div', { class: 'hist' }, [{ value: data.value, at: data.updated_at, cur: true }, ...old].map((x) => {
      const hv = h('span', { class: 'v' }, '••••••••');
      let on = false;
      return h('div', { class: 'hist-item' },
        h('span', { class: 'd', title: fullDate(x.at) }, ago(x.at) + (x.cur ? ' · ' + t('current') : '')), hv,
        iconBtn('eye', t('show'), () => { on = !on; hv.textContent = on ? x.value.replace(/\r?\n/g, ' ↵ ') : '••••••••'; }),
        iconBtn('copy', t('copy'), () => copyText(x.value)),
        x.cur ? null : btn(t('restore'), { cls: 'sm', onclick: async () => { try { await saveItem(ctx, kind, it.key, x.value); toast(t('saved')); } catch (e) { toast(e.message, true); } } }));
    })));
  };
  eye.addEventListener('click', async () => {
    if (S.vals.has(k)) { S.vals.delete(k); paint(); if (S.redrawRows) S.redrawRows(); return; }
    try { data = await reveal(ctx, it.key); S.vals.set(k, data.value); paint(); if (S.redrawRows) S.redrawRows(); } catch (e) { toast(e.message, true); }
  });
  paint();
  els.detail.replaceChildren(
    h('div', { class: 'detail-head' }, h('h3', { title: it.key }, it.key), iconBtn('x', t('close'), () => { S.detail = null; renderDetail(); if (S.redrawRows) S.redrawRows(); })),
    h('div', { class: 'detail-body' },
      h('div', { class: 'sect', style: 'margin-top:0' }, h('h4', {}, t('value')), box,
        h('div', { class: 'row-flex', style: 'margin-top:10px' }, eye,
          btn(t('copy'), { ic: 'copy', onclick: async () => { try { copyText(data ? data.value : (await reveal(ctx, it.key)).value); } catch (e) { toast(e.message, true); } } }),
          h('span', { class: 'grow' }),
          iconBtn('edit', t('edit'), () => editItem(ctx, kind, it.key)),
          iconBtn('trash', t('del'), async () => {
            if (!(await ask(t('confirmTitle'), t('confirmDelVar', { name: it.key })))) return;
            try {
              await api(kind === 'var' ? 'var' : 'secret', 'DELETE', kind === 'var' ? { project: ctx.project, env: ctx.env, key: it.key } : { project: ctx.project, name: it.key });
              S.detail = null; refresh();
            } catch (e) { toast(e.message, true); }
          }, 'danger'))),
      h('div', { class: 'sect' }, h('h4', {}, t('details')),
        h('div', { class: 'kv' }, h('span', {}, t('kindLabel')), h('b', {}, kindLabel(it.kind)), h('span', { class: 'grow' }),
          iconBtn('star', t('favorite'), async () => { try { const d2 = await reveal(ctx, it.key); await api('meta', 'POST', { project: ctx.project, env: ctx.env, key: it.key, meta: { kind: d2.kind || '', fields: d2.fields || [], tags: d2.tags || [], favorite: !d2.favorite, totp: d2.totp || '', rotate_days: d2.rotate_days || 0, expires_at: d2.expires_at || null } }); await refresh(); } catch (e) { toast(e.message, true); } }, it.favorite ? 'fav-on' : ''),
          btn(t('editDetails'), { cls: 'sm', ic: 'edit', onclick: () => editMeta(ctx, it) })),
        it.tags && it.tags.length ? h('div', { class: 'kv' }, h('span', {}, t('tags')), h('span', { class: 'tags' }, it.tags.map((x) => h('span', { class: 'chip' }, x)))) : null,
        h('div', { class: 'kv' }, h('span', {}, t('updated')), h('b', {}, fullDate(it.updated_at))),
        h('div', { class: 'kv' }, h('span', {}, t('versions')), h('b', {}, it.versions))),
      extraBox,
      h('div', { class: 'sect' }, h('h4', {}, t('history')), histBox)));
  if (S.vals.has(k)) reveal(ctx, it.key).then((d) => { data = d; paint(); }).catch(() => {}); // re-fetch history when value already visible
}

// ---------------------------------------------------------------- editors
async function saveItem(ctx, kind, key, value) {
  if (kind === 'var') await api('var', 'POST', { project: ctx.project, env: ctx.env, key, value });
  else await api('secret', 'POST', { project: ctx.project, name: key, value });
  S.vals.delete(vkey(ctx, key));
  await refresh();
}

async function editItem(ctx, kind, key) {
  let initial = '';
  if (key) { try { initial = (await reveal(ctx, key)).value; } catch (e) { toast(e.message, true); return; } }
  const name = h('input', { class: 'input mono', value: key || '', disabled: !!key, placeholder: kind === 'var' ? 'DATABASE_URL' : 'deploy-key' });
  const val = h('textarea', { class: 'textarea', spellcheck: 'false' }); val.value = initial;
  const err = h('div', { class: 'err' });
  const kindSel = h('select', { class: 'input' }, KINDS.map((k) => h('option', { value: k }, kindLabel(k))));
  modal({
    title: key ? t('edit') + ' · ' + key : (kind === 'var' ? t('newVar') : t('newSecret')),
    body: h('div', {}, h('label', { class: 'field' }, h('span', {}, t('name')), name),
      (!key && kind === 'secret') ? h('label', { class: 'field' }, h('span', {}, t('kindLabel')), kindSel) : null,
      h('label', { class: 'field' }, h('span', {}, t('value')), val),
      kind === 'secret' ? h('p', { class: 'help' }, t('multiline')) : null, err),
    actions: (close) => [
      btn(t('generate'), { ic: 'sparkle', cls: 'ghost', onclick: async () => { try { val.value = (await api('generate?length=32&symbols=0')).password; } catch (e) { err.textContent = e.message; } } }),
      h('span', { class: 'grow' }),
      btn(t('cancel'), { onclick: close }),
      btn(t('save'), { cls: 'primary', onclick: async () => {
        try { const nm = name.value.trim(); await saveItem(ctx, kind, nm, val.value);
          if (!key && kind === 'secret' && kindSel.value) { await api('meta', 'POST', { project: ctx.project, env: ctx.env, key: nm, meta: { kind: kindSel.value, fields: (KIND_TPL[kindSel.value] || []).map(([n, sc]) => ({ name: n, value: '', secret: !!sc })), tags: [], favorite: false, totp: '', rotate_days: 0, expires_at: null } }); await refresh(); }
          close(); S.detail = nm; renderDetail(); if (S.redrawRows) S.redrawRows(); toast(t('saved')); }
        catch (e) { err.textContent = e.message; }
      } })],
  });
}


// ---------------------------------------------------------------- passwords (apps and sites)
// Saved logins live in the reserved project PW as login-type secrets, grouped by category.
const PW = 'Senhas';
const CAT_ICONS = ['mail', 'users', 'building', 'landmark', 'globe', 'key', 'cloud', 'terminal', 'tag', 'folder', 'lock', 'star'];
function defaultCats() {
  return lang === 'en'
    ? [['Email', 'mail', '#2563eb'], ['Social networks', 'users', '#db2777'], ['Internal tools', 'building', '#7c3aed'], ['Banks', 'landmark', '#059669'], ['Other', 'tag', '#64748b']]
    : [['E-mail', 'mail', '#2563eb'], ['Redes sociais', 'users', '#db2777'], ['Ferramentas internas', 'building', '#7c3aed'], ['Bancos', 'landmark', '#059669'], ['Outros', 'tag', '#64748b']];
}
const pwCats = () => (S.cats && S.cats.length ? S.cats : defaultCats().map(([name, icon, color]) => ({ name, icon, color })));
const NOCAT = { name: '', icon: 'tag', color: '#94a3b8' };

function homeTabs() {
  const tab = (id, ic, label, n) => h('button', { class: 'home-tab' + (S.home === id ? ' on' : ''), onclick: () => { S.home = id; try { localStorage.setItem('fl-home', id); } catch (_) { /* ignore */ } renderContent(); } },
    icon(ic, 16), label, h('span', { class: 'n' }, n));
  const pw = S.tree.find((p) => p.name === PW);
  // Tabs on the left; the Connectors shortcut sits on the same line, on the opposite side (hidden on the phone profile).
  return h('div', { class: 'home-bar' },
    h('div', { class: 'home-tabs', role: 'tablist' },
      tab('projects', 'layers', t('projects'), S.tree.filter((p) => p.name !== PW).length),
      tab('passwords', 'key', t('passwords'), pw ? pw.secrets.length : 0)),
    S.restricted ? null : btn(t('connectors'), { ic: 'cloud', cls: 'home-conn', onclick: openConnectors, title: t('connectors') }));
}

const siteUrl = (u) => { u = (u || '').trim(); if (!u) return ''; if (/^https?:\/\//i.test(u)) return u; return /^[\w.-]+\.[a-z]{2,}(\/|$)/i.test(u) ? 'https://' + u : ''; };
const siteHost = (u) => { try { return new URL(siteUrl(u)).hostname.replace(/^www\./, ''); } catch (_) { return ''; } };

// Recognizes a well-known site/app from its URL, or from the item's name, using the
// glyphs bundled in brands.js. Everything is local: no icon is ever downloaded.
const TLD_WORDS = new Set(['com', 'net', 'org', 'io', 'app', 'dev', 'co', 'br', 'uk', 'gov', 'edu', 'ai', 'me', 'tv', 'us', 'info', 'biz', 'ly', 'so', 'sh', 'xyz', 'cloud', 'online', 'site', 'pt', 'es', 'fr', 'de', 'it', 'jp', 'cn', 'in', 'mx', 'ar', 'www']);
function brandOf(it) {
  if (typeof BRANDS === 'undefined') return null;
  const norm = (x) => x.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
  const pick = (w) => (BRANDS[w] ? w : BRAND_ALIASES[w] || '');
  let slug = '', color = '';
  const host = norm(siteHost(it.url));
  if (host) {
    const parts = host.split('.');
    for (let k = 0; k < parts.length - 1 && !slug; k++) slug = BRAND_HOSTS[parts.slice(k).join('.')] || '';
    const core = parts.filter((x) => !TLD_WORDS.has(x));
    const label = core[core.length - 1] || '';
    if (!slug) slug = pick(label);
    if (!slug) color = core.map((x) => BRAND_COLORS[x]).find(Boolean) || '';
  }
  if (!slug) {
    for (const w of norm(it.key).split(/[^a-z0-9]+/).filter((x) => x.length >= 3)) {
      slug = pick(w);
      if (slug) break;
      if (!color && BRAND_COLORS[w]) color = BRAND_COLORS[w];
    }
  }
  if (slug) return { title: BRANDS[slug][0], hex: BRANDS[slug][1], path: BRANDS[slug][2], size: BRANDS[slug][3] || 24 };
  return color ? { hex: color } : null;
}
// The card avatar: the brand glyph on its color, or the initial on the category color.
function brandAvatar(it) {
  const b = brandOf(it);
  const initial = (it.key.trim()[0] || '?').toUpperCase();
  if (!b) return h('span', { class: 'kc-av' }, initial);
  const n = parseInt(b.hex, 16), lum = (0.299 * (n >> 16) + 0.587 * ((n >> 8) & 255) + 0.114 * (n & 255)) / 255;
  const el = h('span', { class: 'kc-av brand', style: '--bg:#' + b.hex + ';--fg:' + (lum > 0.72 ? '#111' : '#fff'), title: b.title || '' }, b.path ? null : initial);
  if (b.path) {
    const svg = document.createElementNS(SVGNS, 'svg');
    svg.setAttribute('viewBox', '0 0 ' + b.size + ' ' + b.size); svg.setAttribute('aria-hidden', 'true'); svg.setAttribute('class', 'brand-glyph');
    const path = document.createElementNS(SVGNS, 'path'); path.setAttribute('d', b.path);
    svg.append(path); el.append(svg);
  }
  return el;
}

function passwordsView() {
  const q = S.side;
  const proj = S.tree.find((p) => p.name === PW);
  const everything = proj ? proj.secrets : [];
  const SUBS = [['logins', 'key', 'pwAccounts', (i) => !i.kind || i.kind === 'login'], ['wifi', 'wifi', 'wifiTab', (i) => i.kind === 'wifi'],
    ['cards', 'card', 'cardsTab', (i) => i.kind === 'card'], ['docs', 'note', 'docsTab', (i) => ['note', 'identity', 'ssh', 'license'].includes(i.kind)]];
  const subIds = ['logins', 'wifi', 'cards', 'docs'];
  if (!subIds.includes(S.pwSub)) { const sv = localStorage.getItem('fl-pwsub'); S.pwSub = subIds.includes(sv) ? sv : 'logins'; }
  const sub = S.pwSub;
  const all = everything.filter(SUBS[0][3]);
  const subTabs = h('div', { class: 'sub-tabs', role: 'tablist' },
    ...SUBS.map(([id, ic, lk, f]) => h('button', { class: 'sub-tab' + (sub === id ? ' on' : ''), onclick: () => { S.pwSub = id; try { localStorage.setItem('fl-pwsub', id); } catch (_) { /* ignore */ } renderContent(); } }, icon(ic, 14), t(lk), h('span', { class: 'n' }, everything.filter(f).length))));
  if (sub === 'wifi') return wifiView(everything.filter(SUBS[1][3]), subTabs, q);
  if (sub === 'cards' || sub === 'docs') return otherView(everything.filter(SUBS.find((x) => x[0] === sub)[3]), subTabs, q, sub);
  const items = all.filter((i) => !q || [i.key, i.user, i.url, i.category].some((x) => (x || '').toLowerCase().includes(q)));
  const cats = pwCats(), known = new Set(cats.map((c) => c.name));
  const groups = new Map(cats.map((c) => [c.name, []]));
  const loose = [];
  for (const i of items) (i.category && known.has(i.category) ? groups.get(i.category) : loose).push(i);
  const byName = (a, b) => (b.favorite ? 1 : 0) - (a.favorite ? 1 : 0) || a.key.localeCompare(b.key);
  if (!S.collapsed) { try { S.collapsed = new Set(JSON.parse(localStorage.getItem('fl-collapsed') || '[]')); } catch (_) { S.collapsed = new Set(); } }
  const col = S.collapsed, isCol = (k) => !q && col.has('pw:' + k);
  const toggle = (k) => { col.has('pw:' + k) ? col.delete('pw:' + k) : col.add('pw:' + k); try { localStorage.setItem('fl-collapsed', JSON.stringify([...col])); } catch (_) { /* ignore */ } renderContent(); };
  const ctx = { project: PW, env: '' };

  const card = (i, c) => {
    const href = siteUrl(i.url);
    const copyPw = async (e) => { e.stopPropagation(); try { const d = await reveal(ctx, i.key); await copyText(d.value); } catch (er) { toast(er.message, true); } };
    const fav = async (e) => { e.stopPropagation(); try { const d = await reveal(ctx, i.key); await api('meta', 'POST', { project: PW, env: '', key: i.key, meta: { kind: d.kind || '', fields: d.fields || [], tags: d.tags || [], favorite: !d.favorite, totp: d.totp || '', rotate_days: d.rotate_days || 0, expires_at: d.expires_at || null } }); await refresh(); } catch (er) { toast(er.message, true); } };
    return h('div', { class: 'kcard', tabindex: 0, role: 'button', title: i.key, style: '--cc:' + (c.color || '#64748b'),
        onclick: () => select({ project: PW, secrets: true }, i.key),
        onkeydown: (e) => { if (e.key === 'Enter') select({ project: PW, secrets: true }, i.key); } },
      brandAvatar(i),
      h('span', { class: 'kc-main' },
        h('span', { class: 'kc-name' }, i.favorite ? h('span', { class: 'star' }, icon('star', 12)) : null, i.key),
        h('span', { class: 'kc-sub' }, i.user || siteHost(i.url) || t('pwNoUser')),
        i.user && siteHost(i.url) ? h('span', { class: 'kc-host' }, siteHost(i.url)) : null),
      h('span', { class: 'kc-act' },
        iconBtn('copy', t('pwCopy'), copyPw),
        i.totp ? iconBtn('shield', t('pwCopy2fa'), copy2fa(i)) : null,
        href ? h('a', { class: 'btn icon', href, target: '_blank', rel: 'noopener noreferrer', title: t('pwOpenSite'), 'aria-label': t('pwOpenSite'), onclick: (e) => e.stopPropagation() }, icon('external', 16)) : null,
        iconBtn('star', t('favorite'), fav)));
  };
  const section = (c, list, key) => h('section', { class: 'pgroup' + (isCol(key) ? ' collapsed' : ''), style: '--cc:' + (c.color || '#64748b') },
    h('h3', { class: 'pgroup-title' },
      h('button', { class: 'pg-toggle', 'aria-expanded': String(!isCol(key)), title: t(isCol(key) ? 'wsExpand' : 'wsCollapse'), onclick: () => toggle(key) },
        icon(isCol(key) ? 'chevronRight' : 'chevronDown', 15), h('span', { class: 'cat-ic' }, icon(c.icon || 'tag', 14)), c.name || t('pwNoCat'), h('span', { class: 'n' }, list.length))),
    isCol(key) ? null : h('div', { class: 'kcards' }, list.sort(byName).map((i) => card(i, c))));

  const sections = [...cats.filter((c) => groups.get(c.name).length).map((c) => section(c, groups.get(c.name), c.name)), loose.length ? section(NOCAT, loose, '') : null].filter(Boolean);
  const empty = !all.length
    ? h('div', { class: 'empty pw-empty' }, h('div', { class: 'big' }, icon('key')), h('h3', {}, t('pwEmptyTitle')), h('p', {}, t('pwEmptyText')),
        h('div', { class: 'pw-chips' }, ...cats.map((c) => h('span', { class: 'chip', style: '--cc:' + (c.color || '#64748b') }, icon(c.icon || 'tag', 13), c.name))),
        h('div', { class: 'actions' }, btn(t('pwNew'), { cls: 'primary', ic: 'plus', onclick: newPassword })))
    : (!items.length ? h('div', { class: 'empty' }, h('h3', {}, t('noMatch'))) : null);
  return h('div', { class: 'page home' }, homeTabs(),
    h('div', { class: 'page-head' },
      h('div', { class: 'title' }, h('h1', {}, t('passwords')), h('div', { class: 'meta' }, h('span', { class: 'muted' }, t('pwSub', { n: all.length })))),
      h('div', { class: 'actions' }, btn(t('pwCategories'), { ic: 'tag', onclick: manageCategories }), btn(t('pwNew'), { cls: 'primary', ic: 'plus', onclick: () => newPassword() }))),
    subTabs, pwHealthBar(), sections, empty);
}

// Copies the current 2FA code of a password item (asks the server for the fresh code).
const copy2fa = (i) => async (e) => {
  e.stopPropagation();
  try { const r = await withReauth(() => api('totp?' + new URLSearchParams({ project: PW, env: '', key: i.key }))); await copyText(r.code); } catch (er) { toast(er.message, true); }
};

// One-line hygiene summary for the saved logins, linking to the full report.
function pwHealthBar() {
  const x = S.pwHealth; if (!x) return null;
  const bits = [[x.weak, 'pwhWeak'], [x.reused, 'pwhReused'], [x.old, 'pwhOld']].filter(([n]) => n > 0).map(([n, k]) => t(k, { n }));
  if (!bits.length) return null;
  return h('button', { class: 'pw-health', onclick: openHealth }, icon('shield', 15), h('span', {}, t('pwhTitle') + ' ' + bits.join(' · ')), h('span', { class: 'go' }, t('pwhOpen')));
}

// Wi-Fi networks: a separate section inside Passwords (items of kind 'wifi').
function wifiView(list, subTabs, q) {
  const ctx = { project: PW, env: '' };
  const items = list.filter((i) => !q || [i.key, i.ssid].some((x) => (x || '').toLowerCase().includes(q))).sort((a, b) => (b.favorite ? 1 : 0) - (a.favorite ? 1 : 0) || a.key.localeCompare(b.key));
  const card = (i) => {
    const copyPw = async (e) => { e.stopPropagation(); try { const d = await reveal(ctx, i.key); if (!d.value) { toast(t('wifiOpenNet')); return; } await copyText(d.value); } catch (er) { toast(er.message, true); } };
    return h('div', { class: 'kcard wifi', tabindex: 0, role: 'button', title: i.key, style: '--cc:#0891b2', onclick: () => select({ project: PW, secrets: true }, i.key), onkeydown: (e) => { if (e.key === 'Enter') select({ project: PW, secrets: true }, i.key); } },
      h('span', { class: 'kc-av wifi-av' }, icon('wifi', 22)),
      h('span', { class: 'kc-main' }, h('span', { class: 'kc-name' }, i.favorite ? h('span', { class: 'star' }, icon('star', 12)) : null, i.key),
        h('span', { class: 'kc-sub' }, i.ssid || t('wifiNoSsid')), i.security ? h('span', { class: 'kc-host' }, i.security) : null),
      h('span', { class: 'kc-act' }, iconBtn('qr', t('wifiQr'), showWifiQr(i)), iconBtn('copy', t('pwCopy'), copyPw)));
  };
  const empty = !list.length
    ? h('div', { class: 'empty pw-empty' }, h('div', { class: 'big' }, icon('wifi')), h('h3', {}, t('wifiEmptyTitle')), h('p', {}, t('wifiEmptyText')), h('div', { class: 'actions' }, btn(t('wifiNew'), { cls: 'primary', ic: 'plus', onclick: newWifi })))
    : (!items.length ? h('div', { class: 'empty' }, h('h3', {}, t('noMatch'))) : null);
  return h('div', { class: 'page home' }, homeTabs(),
    h('div', { class: 'page-head' },
      h('div', { class: 'title' }, h('h1', {}, t('passwords')), h('div', { class: 'meta' }, h('span', { class: 'muted' }, t('wifiSub', { n: list.length })))),
      h('div', { class: 'actions' }, btn(t('wifiNew'), { cls: 'primary', ic: 'plus', onclick: newWifi }))),
    subTabs, items.length ? h('div', { class: 'kcards' }, items.map(card)) : null, empty);
}

function newWifi() {
  const name = h('input', { class: 'input', placeholder: t('wifiNamePh'), maxlength: 64 });
  const ssid = h('input', { class: 'input', placeholder: t('wifiSsidPh'), maxlength: 32, autocomplete: 'off' });
  const secs = ['WPA2/WPA3', 'WPA2', 'WPA3', 'WPA', 'WEP', t('wifiOpen')];
  const sec = h('select', { class: 'input' }, secs.map((x) => h('option', { value: x }, x)));
  const pw = h('input', { class: 'input mono', type: 'password', autocomplete: 'new-password', placeholder: t('pwPassword') });
  const bar = h('div', { class: 'pw-bar' }, h('i'));
  const eye = iconBtn('eye', t('show'), () => { pw.type = pw.type === 'password' ? 'text' : 'password'; });
  pw.addEventListener('input', () => { bar.dataset.s = strength(pw.value); });
  const err = h('div', { class: 'err' });
  const go = async (close) => {
    err.textContent = '';
    const nm = name.value.trim(), open = sec.value === t('wifiOpen');
    if (!nm || !ssid.value.trim() || (!open && !pw.value)) { err.textContent = t('wifiNeed'); return; }
    if ((S.tree.find((p) => p.name === PW) || { secrets: [] }).secrets.some((x) => x.key === nm)) { err.textContent = t('pwExists'); return; }
    try {
      await api('secret', 'POST', { project: PW, name: nm, value: open ? '' : pw.value });
      await api('meta', 'POST', { project: PW, env: '', key: nm, meta: { kind: 'wifi', fields: [{ name: 'SSID', value: ssid.value.trim() }, { name: 'Segurança', value: sec.value }], tags: [], favorite: false, totp: '', rotate_days: 0, expires_at: null } });
      close(); S.home = 'passwords'; S.pwSub = 'wifi'; await refresh(); toast(t('saved'));
    } catch (e) { err.textContent = e.message; }
  };
  modal({ title: t('wifiNew'), wide: true, center: true,
    body: h('div', {}, h('label', { class: 'field' }, h('span', {}, t('name')), name),
      h('div', { class: 'form-grid2' }, h('label', { class: 'field' }, h('span', {}, t('wifiSsid')), ssid), h('label', { class: 'field' }, h('span', {}, t('wifiSecurity')), sec)),
      h('label', { class: 'field' }, h('span', {}, t('pwPassword')), h('div', { class: 'row-flex' }, pw, eye), bar), h('p', { class: 'help' }, t('pwNameHelp')), err),
    actions: (close) => { [name, ssid, pw].forEach((i) => i.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(close); }));
      return [btn(t('generate'), { ic: 'sparkle', cls: 'ghost', onclick: async () => { try { pw.value = (await api('generate?length=20&symbols=0')).password; pw.type = 'text'; bar.dataset.s = strength(pw.value); } catch (e) { err.textContent = e.message; } } }),
        h('span', { class: 'grow' }), btn(t('cancel'), { onclick: close }), btn(t('save'), { cls: 'primary', onclick: () => go(close) })]; } });
}


// Wi-Fi QR code, generated here in the browser (qr.js): nothing is sent anywhere.
const showWifiQr = (i) => async (e) => {
  e.stopPropagation();
  try {
    const d = await withReauth(() => reveal({ project: PW, env: '' }, i.key));
    const esc = (x) => String(x).replace(/([\;,:"])/g, '\\$1');
    const open = !d.value;
    const sec = (i.security || '').toUpperCase().startsWith('WEP') ? 'WEP' : (open ? 'nopass' : 'WPA');
    const text = `WIFI:T:${sec};S:${esc(i.ssid || i.key)};${open ? '' : 'P:' + esc(d.value) + ';'};`;
    const box = h('div', { class: 'qr-box' });
    box.innerHTML = QR.svg(text, 260); // our own generator output: only fixed markup and numbers
    modal({ title: t('wifiQrTitle', { n: i.key }), center: true, body: h('div', { class: 'qr-wrap' }, box, h('p', { class: 'help' }, t('wifiQrHelp'))), actions: (c) => [btn(t('close'), { cls: 'primary', onclick: c })] });
  } catch (er) { toast(er.message, true); }
};

// Cards, notes, identities, SSH keys and licenses kept next to the logins.
function otherView(list, subTabs, q, sub) {
  const kinds = sub === 'cards' ? ['card'] : ['note', 'identity', 'ssh', 'license'];
  const ctx = { project: PW, env: '' };
  const items = list.filter((i) => !q || [i.key, i.sub].some((x) => (x || '').toLowerCase().includes(q))).sort((a, b) => (b.favorite ? 1 : 0) - (a.favorite ? 1 : 0) || a.key.localeCompare(b.key));
  const ic = { card: 'card', note: 'note', identity: 'users', ssh: 'key', license: 'tag' };
  const card = (i) => {
    const copyVal = async (e) => { e.stopPropagation(); try { const d = await withReauth(() => reveal(ctx, i.key)); await copyText(d.value); } catch (er) { toast(er.message, true); } };
    return h('div', { class: 'kcard', tabindex: 0, role: 'button', title: i.key, style: '--cc:#7c3aed', onclick: () => select({ project: PW, secrets: true }, i.key), onkeydown: (e) => { if (e.key === 'Enter') select({ project: PW, secrets: true }, i.key); } },
      h('span', { class: 'kc-av other-av' }, icon(ic[i.kind] || 'key', 22)),
      h('span', { class: 'kc-main' }, h('span', { class: 'kc-name' }, i.favorite ? h('span', { class: 'star' }, icon('star', 12)) : null, i.key), h('span', { class: 'kc-sub' }, i.sub || t('kinds')[i.kind] || ''), i.sub ? h('span', { class: 'kc-host' }, t('kinds')[i.kind] || '') : null),
      h('span', { class: 'kc-act' }, iconBtn('copy', t('pwCopy'), copyVal)));
  };
  const add = () => newOther(kinds);
  const label = sub === 'cards' ? 'cardsTab' : 'docsTab';
  const empty = !list.length
    ? h('div', { class: 'empty pw-empty' }, h('div', { class: 'big' }, icon(ic[kinds[0]])), h('h3', {}, t(sub + 'EmptyTitle')), h('p', {}, t(sub + 'EmptyText')), h('div', { class: 'actions' }, btn(t('otherNew'), { cls: 'primary', ic: 'plus', onclick: add })))
    : (!items.length ? h('div', { class: 'empty' }, h('h3', {}, t('noMatch'))) : null);
  return h('div', { class: 'page home' }, homeTabs(),
    h('div', { class: 'page-head' }, h('div', { class: 'title' }, h('h1', {}, t('passwords')), h('div', { class: 'meta' }, h('span', { class: 'muted' }, t(label) + ' · ' + list.length))),
      h('div', { class: 'actions' }, btn(t('otherNew'), { cls: 'primary', ic: 'plus', onclick: add }))),
    subTabs, items.length ? h('div', { class: 'kcards' }, items.map(card)) : null, empty);
}

function newOther(kinds) {
  const name = h('input', { class: 'input', placeholder: t('wifiNamePh').replace(/.*/, t('otherNamePh')), maxlength: 64 });
  const kindSel = h('select', { class: 'input' }, kinds.map((k) => h('option', { value: k }, t('kinds')[k])));
  const fieldsBox = h('div', {});
  let inputs = [], main = null;
  const draw = () => {
    const k = kindSel.value;
    inputs = (KIND_TPL[k] || []).map(([nm, sec]) => ({ nm, sec, el: h('input', { class: 'input' + (sec ? ' mono' : ''), type: sec ? 'password' : 'text', autocomplete: 'off', placeholder: nm }) }));
    const longText = k === 'note' || k === 'ssh';
    main = longText ? h('textarea', { class: 'textarea mono', style: 'min-height:110px', placeholder: t(k === 'note' ? 'otherNote' : 'otherKey') })
      : h('input', { class: 'input mono', type: 'password', autocomplete: 'off', placeholder: t(k === 'card' ? 'otherCardNo' : k === 'identity' ? 'otherIdMain' : 'otherLicense') });
    fieldsBox.replaceChildren(...inputs.map((x) => h('label', { class: 'field' }, h('span', {}, x.nm), x.el)), h('label', { class: 'field' }, h('span', {}, t(k === 'note' ? 'otherNote' : k === 'ssh' ? 'otherKey' : k === 'card' ? 'otherCardNo' : k === 'identity' ? 'otherIdMain' : 'otherLicense')), main));
  };
  kindSel.addEventListener('change', draw); draw();
  const err = h('div', { class: 'err' });
  modal({ title: t('otherNew'), wide: true, center: true,
    body: h('div', {}, kinds.length > 1 ? h('label', { class: 'field' }, h('span', {}, t('kind')), kindSel) : null, h('label', { class: 'field' }, h('span', {}, t('name')), name), fieldsBox, err),
    actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('save'), { cls: 'primary', onclick: async () => {
      err.textContent = ''; const nm = name.value.trim();
      if (!nm) { err.textContent = t('wifiNeed'); return; }
      if ((S.tree.find((p) => p.name === PW) || { secrets: [] }).secrets.some((x) => x.key === nm)) { err.textContent = t('pwExists'); return; }
      try {
        await api('secret', 'POST', { project: PW, name: nm, value: main.value });
        await api('meta', 'POST', { project: PW, env: '', key: nm, meta: { kind: kindSel.value, fields: inputs.filter((x) => x.el.value.trim()).map((x) => ({ name: x.nm, value: x.el.value.trim(), secret: !!x.sec })), tags: [], favorite: false, totp: '', rotate_days: 0, expires_at: null } });
        close(); S.home = 'passwords'; S.pwSub = kinds[0] === 'card' ? 'cards' : 'docs'; await refresh(); toast(t('saved'));
      } catch (e) { err.textContent = e.message; }
    } })] });
}

// New saved password: name, category, site, user and password in one dialog.
function newPassword(preCat) {
  const cats = pwCats();
  const name = h('input', { class: 'input', placeholder: t('pwNamePh'), maxlength: 64 });
  const cat = h('select', { class: 'input' }, cats.map((c) => h('option', { value: c.name }, c.name)));
  if (typeof preCat === 'string' && cats.some((c) => c.name === preCat)) cat.value = preCat;
  const url = h('input', { class: 'input', placeholder: 'https://', inputmode: 'url', autocomplete: 'off' });
  const user = h('input', { class: 'input', placeholder: t('pwUserPh'), autocomplete: 'off' });
  const pw = h('input', { class: 'input mono', type: 'password', autocomplete: 'new-password', placeholder: t('pwPassword') });
  const bar = h('div', { class: 'pw-bar' }, h('i'));
  const eye = iconBtn('eye', t('show'), () => { pw.type = pw.type === 'password' ? 'text' : 'password'; });
  pw.addEventListener('input', () => { bar.dataset.s = strength(pw.value); });
  const err = h('div', { class: 'err' });
  const go = async (close) => {
    err.textContent = '';
    const nm = name.value.trim();
    if (!nm || !pw.value) { err.textContent = t('pwNeed'); return; }
    if ((S.tree.find((p) => p.name === PW) || { secrets: [] }).secrets.some((x) => x.key === nm)) { err.textContent = t('pwExists'); return; }
    try {
      await api('secret', 'POST', { project: PW, name: nm, value: pw.value });
      await api('meta', 'POST', { project: PW, env: '', key: nm, meta: { kind: 'login', fields: [{ name: 'usuário', value: user.value.trim() }, { name: 'URL', value: url.value.trim() }], tags: [], favorite: false, totp: '', rotate_days: 0, expires_at: null, category: cat.value } });
      close(); S.home = 'passwords'; await refresh(); toast(t('saved'));
    } catch (e) { err.textContent = e.message; }
  };
  modal({ title: t('pwNew'), wide: true, center: true,
    body: h('div', {},
      h('div', { class: 'form-grid2' }, h('label', { class: 'field' }, h('span', {}, t('name')), name), h('label', { class: 'field' }, h('span', {}, t('pwCategory')), cat)),
      h('div', { class: 'form-grid2' }, h('label', { class: 'field' }, h('span', {}, t('pwSite')), url), h('label', { class: 'field' }, h('span', {}, t('pwUser')), user)),
      h('label', { class: 'field' }, h('span', {}, t('pwPassword')), h('div', { class: 'row-flex' }, pw, eye), bar),
      h('p', { class: 'help' }, t('pwNameHelp')), err),
    actions: (close) => { [name, url, user, pw].forEach((i) => i.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(close); }));
      return [btn(t('generate'), { ic: 'sparkle', cls: 'ghost', onclick: async () => { try { pw.value = (await api('generate?length=20&symbols=1')).password; pw.type = 'text'; bar.dataset.s = strength(pw.value); } catch (e) { err.textContent = e.message; } } }),
        h('span', { class: 'grow' }), btn(t('cancel'), { onclick: close }), btn(t('save'), { cls: 'primary', onclick: () => go(close) })]; } });
}

// Create, rename, recolor and delete categories. Renaming moves the passwords along.
function manageCategories() {
  const rows = pwCats().map((c) => ({ orig: c.name, name: c.name, icon: c.icon || 'tag', color: c.color || '#64748b' }));
  const box = h('div', { class: 'cat-edit' });
  const err = h('div', { class: 'err' });
  const draw = () => box.replaceChildren(...rows.map((r, i) => {
    const color = h('input', { type: 'color', value: r.color, 'aria-label': t('pwColor') }); color.addEventListener('input', () => { r.color = color.value; });
    const name = h('input', { class: 'input', value: r.name, maxlength: 40, placeholder: t('pwCatName') }); name.addEventListener('input', () => { r.name = name.value; });
    const ic = h('select', { class: 'input cat-ic-sel', 'aria-label': t('pwIcon') }, CAT_ICONS.map((k) => h('option', { value: k }, k))); ic.value = CAT_ICONS.includes(r.icon) ? r.icon : 'tag'; ic.addEventListener('change', () => { r.icon = ic.value; });
    return h('div', { class: 'field-row cat-row' }, color, name, ic, iconBtn('x', t('del'), () => { rows.splice(i, 1); draw(); }));
  }), btn(t('pwAddCat'), { ic: 'plus', cls: 'sm', onclick: () => { rows.push({ orig: '', name: '', icon: 'tag', color: '#64748b' }); draw(); } }));
  draw();
  modal({ title: t('pwCategories'), wide: true, center: true, body: h('div', {}, h('p', { class: 'help' }, t('pwCatHelp')), box, err),
    actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('save'), { cls: 'primary', onclick: async () => {
      const list = rows.map((r) => ({ name: r.name.trim(), icon: r.icon, color: r.color })).filter((r) => r.name);
      const renames = {}; rows.forEach((r) => { if (r.orig && r.name.trim() && r.orig !== r.name.trim()) renames[r.orig] = r.name.trim(); });
      try { await api('categories', 'POST', { list, renames }); close(); await refresh(); toast(t('saved')); } catch (e) { err.textContent = e.message; }
    } })] });
}

// Workspace chooser shared by 'new project' and 'move project'.
function wsPicker(pre) {
  const known = [...new Set(S.tree.map((p) => p.group || '').filter(Boolean))].sort((x, y) => x.localeCompare(y));
  const sel = h('select', { class: 'input' }, [['', t('noWorkspace')], ...known.map((g) => [g, g]), ['__new', t('wsNew')]].map(([v, l]) => h('option', { value: v }, l)));
  sel.value = known.includes(pre) ? pre : '';
  const wn = h('input', { class: 'input', placeholder: t('wsNewName'), style: 'margin-top:8px;display:none' });
  sel.addEventListener('change', () => { const nw = sel.value === '__new'; wn.style.display = nw ? '' : 'none'; if (nw) wn.focus(); });
  const node = h('label', { class: 'field' }, h('span', {}, t('wsLabel')), sel, wn, h('div', { class: 'help' }, t('wsHelp')));
  // value() returns the chosen workspace, or null (and focuses the field) when a new name is missing.
  const value = () => { if (sel.value !== '__new') return sel.value; const w = wn.value.trim(); if (!w) { wn.focus(); return null; } return w; };
  return { node, value, inputs: [wn] };
}

function newProject(defGroup) {
  const n = h('input', { class: 'input', placeholder: t('projectName') });
  const wp = wsPicker(typeof defGroup === 'string' ? defGroup : '');
  const err = h('div', { class: 'err' });
  const go = async (close) => {
    err.textContent = '';
    const nm = n.value.trim();
    const w = wp.value();
    if (w === null) { err.textContent = t('wsNameNeeded'); return; }
    if (S.tree.some((p) => p.name === nm)) { err.textContent = t('projectExists'); return; }
    try { await api('env', 'POST', { project: nm, env: '', workspace: w }); S.open.add(nm); S.sel = { project: nm, secrets: true }; S.detail = null; close(); refresh(); } catch (e) { err.textContent = e.message; }
  };
  modal({ title: t('newProject'), body: h('div', {}, h('label', { class: 'field' }, h('span', {}, t('projectName')), n), wp.node, err),
    actions: (close) => { [n, ...wp.inputs].forEach((i) => i.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(close); })); return [btn(t('cancel'), { onclick: close }), btn(t('create'), { cls: 'primary', onclick: () => go(close) })]; } });
}

// Move one project to another workspace (or none).
function moveProject(project) {
  const cur = (S.tree.find((p) => p.name === project) || {}).group || '';
  const wp = wsPicker(cur);
  const err = h('div', { class: 'err' });
  modal({ title: t('moveProject') + ' · ' + project, body: h('div', {}, wp.node, err),
    actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('save'), { cls: 'primary', onclick: async () => {
      const w = wp.value();
      if (w === null) { err.textContent = t('wsNameNeeded'); return; }
      try { await api('project/move', 'POST', { project, workspace: w }); close(); await refresh(); toast(t('wsDone')); } catch (e) { err.textContent = e.message; }
    } })] });
}

// Options of one workspace: rename, dissolve (keep projects) or delete (projects go to the trash).
function wsMenuBtn(g, n) {
  const b = h('button', { class: 'pg-add', title: t('wsMenu'), 'aria-label': t('wsMenu') }, icon('dots', 14));
  b.addEventListener('click', (e) => {
    e.stopPropagation();
    menu(b, [
      { icon: 'edit', label: t('wsRename'), onclick: () => renameWorkspace(g) },
      { icon: 'folder', label: t('wsUngroup'), onclick: async () => {
        if (!(await ask(t('confirmTitle'), t('wsUngroupConfirm', { w: g, n })))) return;
        try { await api('workspace', 'POST', { action: 'ungroup', name: g }); dropCollapsed(g); await refresh(); toast(t('wsDone')); } catch (er) { toast(er.message, true); }
      } },
      { icon: 'trash', label: t('wsDelete'), danger: true, onclick: async () => {
        if (!(await ask(t('confirmTitle'), t('wsDeleteConfirm', { w: g, n })))) return;
        try { await api('workspace', 'POST', { action: 'delete', name: g }); dropCollapsed(g); S.sel = null; await refresh(); toast(t('wsDeleted', { n })); } catch (er) { toast(er.message, true); }
      } },
    ]);
  });
  return b;
}
function dropCollapsed(g) { if (S.collapsed && S.collapsed.delete(g)) { try { localStorage.setItem('fl-collapsed', JSON.stringify([...S.collapsed])); } catch (_) { /* ignore */ } } }

function renameWorkspace(g) {
  const n = h('input', { class: 'input', value: g });
  const err = h('div', { class: 'err' });
  const go = async (close) => {
    const to = n.value.trim();
    if (!to || to === g) { close(); return; }
    try {
      await api('workspace', 'POST', { action: 'rename', name: g, to });
      if (S.collapsed && S.collapsed.has(g)) { dropCollapsed(g); S.collapsed.add(to); try { localStorage.setItem('fl-collapsed', JSON.stringify([...S.collapsed])); } catch (_) { /* ignore */ } }
      close(); await refresh(); toast(t('wsDone'));
    } catch (e) { err.textContent = e.message; }
  };
  modal({ title: t('wsRename') + ' · ' + g, body: h('div', {}, h('label', { class: 'field' }, h('span', {}, t('wsLabel')), n), h('div', { class: 'help' }, t('wsRenameHelp')), err),
    actions: (close) => { n.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(close); }); setTimeout(() => { n.focus(); n.select(); }, 30); return [btn(t('cancel'), { onclick: close }), btn(t('save'), { cls: 'primary', onclick: () => go(close) })]; } });
}

function newEnv(project) {
  const n = h('input', { class: 'input', placeholder: 'production' });
  const err = h('div', { class: 'err' });
  const go = async (close) => { try { const nm = n.value.trim(); await api('env', 'POST', { project, env: nm }); S.open.add(project); S.sel = { project, env: nm }; S.detail = null; close(); refresh(); } catch (e) { err.textContent = e.message; } };
  modal({ title: t('newEnv') + ' · ' + project, body: h('div', {}, h('label', { class: 'field' }, h('span', {}, t('envName')), n), err),
    actions: (close) => { n.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(close); }); return [btn(t('cancel'), { onclick: close }), btn(t('create'), { cls: 'primary', onclick: () => go(close) })]; } });
}

function importEnv(project, env) {
  const ta = h('textarea', { class: 'textarea', placeholder: 'KEY=value\nOTHER="with spaces"', style: 'min-height:220px', spellcheck: 'false' });
  const err = h('div', { class: 'err' });
  modal({ title: t('importTitle'), body: h('div', {}, h('p', { class: 'help' }, t('pasteEnv')), ta, err),
    actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('importVars'), { cls: 'primary', onclick: async () => {
      try { await api('import', 'POST', { project, env, text: ta.value }); close(); refresh(); toast(t('saved')); } catch (e) { err.textContent = e.message; }
    } })] });
}

async function exportEnv(project, env) {
  try {
    const r = await withReauth(() => api('export?' + new URLSearchParams({ project, env })));
    const ta = h('textarea', { class: 'textarea', readonly: true, style: 'min-height:260px' }); ta.value = r.text;
    modal({ title: t('exportTitle') + ' · ' + project + '/' + env, body: ta, actions: (close) => [btn(t('copy'), { ic: 'copy', onclick: () => copyText(r.text) }), btn(t('close'), { cls: 'primary', onclick: close })] });
  } catch (e) { toast(e.message, true); }
}

// ---------------------------------------------------------------- generator / audit / palette
async function openGenerator() {
  const out = h('input', { class: 'input mono', readonly: true });
  const len = h('input', { type: 'range', min: 8, max: 64, value: 24, style: 'width:100%' });
  const lenLabel = h('b', {}, '24');
  const sym = h('input', { type: 'checkbox', checked: true });
  const gen = async () => {
    lenLabel.textContent = len.value;
    try { out.value = (await api('generate?length=' + len.value + '&symbols=' + (sym.checked ? 1 : 0))).password; } catch (e) { toast(e.message, true); }
  };
  len.addEventListener('input', gen); sym.addEventListener('change', gen);
  await gen();
  modal({ title: t('generator'), body: h('div', {}, out,
    h('label', { class: 'field' }, h('span', {}, t('length') + ': ', lenLabel), len),
    h('label', { class: 'row-flex', style: 'margin-top:12px' }, sym, t('symbols'))),
  actions: (close) => [btn(t('generate'), { ic: 'refresh', onclick: gen }), btn(t('copy'), { ic: 'copy', cls: 'primary', onclick: () => copyText(out.value) }), btn(t('close'), { onclick: close })] });
}

async function openAudit() {
  try {
    const a = await api('audit');
    modal({ title: t('audit'), wide: true, body: h('div', { style: 'max-height:60vh;overflow:auto' }, a.slice(0, 300).map((x) =>
      h('div', { class: 'audit-row' }, h('span', {}, fullDate(x.at)), h('span', {}, x.action), h('span', { title: x.detail }, x.detail)))),
    actions: (close) => [btn(t('close'), { onclick: close })] });
  } catch (e) { toast(e.message, true); }
}

function openPalette() {
  if (document.querySelector('.palette')) return;
  const entries = [];
  for (const p of S.tree) {
    entries.push({ label: p.name, kind: 'folder', path: '', go: () => select({ project: p.name, secrets: true }) });
    for (const e of p.envs) {
      entries.push({ label: e.name, kind: 'layers', path: p.name, go: () => select({ project: p.name, env: e.name }) });
      for (const v of e.vars) entries.push({ label: v.key, kind: 'key', mono: true, path: p.name + ' / ' + e.name, go: () => select({ project: p.name, env: e.name }, v.key) });
    }
    for (const v of p.secrets) entries.push({ label: v.key, kind: 'key', mono: true, path: p.name + ' / ' + t('secretsNotes'), go: () => select({ project: p.name, secrets: true }, v.key) });
  }
  const input = h('input', { class: 'input', placeholder: t('search2'), 'aria-label': t('search2') });
  const list = h('div', { class: 'palette-list' });
  let idx = 0, shown = [];
  const ov = h('div', { class: 'overlay' }, h('div', { class: 'palette' }, input, list));
  const close = () => { ov.remove(); modalStack = modalStack.filter((m) => m !== close); };
  const draw = () => {
    const q = input.value.trim().toLowerCase();
    shown = entries.filter((e) => !q || (e.label + ' ' + e.path).toLowerCase().includes(q)).slice(0, 60);
    idx = Math.min(idx, Math.max(0, shown.length - 1));
    list.replaceChildren(...(shown.length ? shown.map((e, i) => h('div', { class: 'pal-item' + (i === idx ? ' active' : ''), onclick: () => { close(); e.go(); } },
      icon(e.kind), h('span', { class: e.mono ? 'mono' : '' }, e.label), h('span', { class: 'path' }, e.path))) : [h('div', { class: 'empty' }, t('noResults'))]));
    const a = list.querySelector('.active'); if (a && a.scrollIntoView) a.scrollIntoView({ block: 'nearest' });
  };
  input.addEventListener('input', () => { idx = 0; draw(); });
  input.addEventListener('keydown', (e) => {
    if (e.key === 'ArrowDown') { e.preventDefault(); idx = Math.min(idx + 1, shown.length - 1); draw(); }
    else if (e.key === 'ArrowUp') { e.preventDefault(); idx = Math.max(idx - 1, 0); draw(); }
    else if (e.key === 'Enter' && shown[idx]) { close(); shown[idx].go(); }
  });
  ov.addEventListener('mousedown', (e) => { if (e.target === ov) close(); });
  document.body.append(ov);
  modalStack.push(close);
  draw();
  input.focus();
}

// ---------------------------------------------------------------- Render
let CONNS = [];
const cname = (id) => (id === 'render' ? 'Render' : (CONNS.find((c) => c.id === id) || { name: id }).name);

async function openConnectors() {
  let list;
  try { list = await api('connectors'); CONNS = list; } catch (e) { toast(e.message, true); return; }
  let close;
  const card = (c) => {
    const on = h('button', { class: 'btn sm ' + (c.enabled ? 'primary' : ''), type: 'button' }, c.enabled ? t('connOn') : t('connOff'));
    on.addEventListener('click', async () => {
      try { await api('connectors/enable', 'POST', { id: c.id, enabled: !c.enabled }); close(); openConnectors(); } catch (e) { toast(e.message, true); }
    });
    const cfg = btn(t('connConfig'), { cls: 'sm', onclick: () => (c.builtin ? openRenderSettings() : openConnector(c)) });
    return h('div', { class: 'conn-card' },
      h('div', { class: 'conn-main' }, h('div', { class: 'conn-name' }, icon('cloud'), c.name, c.caps.read ? null : h('span', { class: 'chip' }, t('connReadOnly'))),
        h('div', { class: 'faint' }, connDesc(c)),
        h('div', { class: 'faint' }, c.accounts.length ? c.accounts.join(' · ') : t('connNoAccounts'))),
      h('div', { class: 'conn-act' }, on, cfg));
  };
  close = modal({ title: t('connectors'), wide: true, center: true,
    body: h('div', {}, h('p', { class: 'help' }, t('connHelp')), h('div', { class: 'conn-list' }, list.map(card))),
    actions: (c) => [btn(t('close'), { onclick: c })] });
}

async function openConnector(info) {
  const section = (title, ...kids) => h('section', { class: 'section' }, title ? h('h4', { class: 'section-title' }, title) : null, kids);
  const body = h('div', {});
  const report = h('div', { class: 'report' });
  const err = h('div', { class: 'err' });
  const draw = async () => {
    const fresh = (await api('connectors')).find((c) => c.id === info.id) || info;
    const label = h('input', { class: 'input', placeholder: t('connLabelPh'), 'aria-label': t('connLabelPh') });
    const token = h('input', { class: 'input', type: 'password', autocomplete: 'off', placeholder: t('connTokenPh'), 'aria-label': t('connTokenPh') });
    const add = async () => {
      err.textContent = '';
      try { await api('connectors/account', 'POST', { id: info.id, label: label.value, token: token.value }); token.value = ''; draw(); toast(t('saved')); } catch (e) { err.textContent = e.message; }
    };
    token.addEventListener('keydown', (e) => { if (e.key === 'Enter') add(); });
    const accounts = fresh.accounts.length
      ? h('div', { class: 'list' }, fresh.accounts.map((a) => h('div', { class: 'svc' }, icon('key'), h('span', { class: 'nm grow' }, a),
        iconBtn('trash', t('del'), async () => { try { await api('connectors/account', 'DELETE', { id: info.id, label: a }); draw(); } catch (e) { toast(e.message, true); } }))))
      : h('p', { class: 'help' }, t('connNoAccounts'));
    const list = async () => {
      report.replaceChildren(h('p', { class: 'help' }, '…'));
      try {
        const r = await api('connectors/services?id=' + encodeURIComponent(info.id));
        const groups = new Map();
        r.services.forEach((x) => { const k = x.workspace || x.account; if (!groups.has(k)) groups.set(k, []); groups.get(k).push(x); });
        report.replaceChildren(
          ...r.errors.map((e) => h('div', { class: 'callout warn' }, e)),
          r.services.length ? h('div', { class: 'list' }, [...groups].map(([ws, items]) => [h('div', { class: 'group-title' }, ws),
            items.map((x) => h('div', { class: 'svc' }, icon('cloud'), h('span', { class: 'nm grow' }, x.name), h('span', { class: 'faint' }, x.type || '')))])) : h('p', { class: 'help' }, t('connNoServices')));
      } catch (e) { report.replaceChildren(h('div', { class: 'callout danger' }, e.message)); }
    };
    const importAll = async () => {
      report.replaceChildren(h('p', { class: 'help' }, '…'));
      try {
        const r = await api('connectors/import-all', 'POST', { id: info.id });
        await refresh();
        report.replaceChildren(...r.errors.map((e) => h('div', { class: 'callout warn' }, e)),
          h('div', { class: 'callout info' }, t('connImported') + ': ' + r.results.filter((x) => !x.error).length + '/' + r.results.length),
          conflictNote(r.results, () => api('connectors/import-all', 'POST', { id: info.id, on_conflict: 'update' })),
          h('div', { class: 'list' }, r.results.map((x) => h('div', { class: 'svc' }, icon(x.error ? 'x' : 'check'), h('span', { class: 'nm grow' }, x.project), h('span', { class: x.error ? 'err' : 'faint' }, x.error || x.count + ' ' + t('vars'))))));
      } catch (e) { report.replaceChildren(h('div', { class: 'callout danger' }, e.message)); }
    };
    body.replaceChildren(
      h('p', { class: 'help' }, connDesc(info)), info.caps.read ? null : h('div', { class: 'callout warn' }, t('connReadOnly')),
      section(t('connCreateToken'), h('p', { class: 'help' }, info.token_help), btn(info.name, { ic: 'external', onclick: () => window.open(info.token_url, '_blank', 'noopener') })),
      section(t('connAccounts'), accounts),
      section(t('connAddAccount'), h('div', { class: 'form-grid' }, label, token, btn(t('connAddAccount'), { cls: 'primary', ic: 'plus', onclick: add })), err),
      fresh.accounts.length ? section(t('connServices'), h('div', { class: 'row-flex wrap' }, info.caps.read ? btn(t('connImportAll'), { cls: 'primary', ic: 'download', onclick: importAll }) : null, btn(t('connList'), { ic: 'refresh', onclick: list })), report) : null);
  };
  modal({ title: info.name, wide: true, center: true, body, actions: (c) => [btn(t('close'), { onclick: c })] });
  await draw();
}

async function pickConnector(project, env) {
  let list;
  try { list = await api('connectors'); CONNS = list; } catch (e) { toast(e.message, true); return; }
  const on = list.filter((c) => c.enabled && (c.builtin || c.accounts.length));
  if (!on.length) { toast(t('connNone'), true); return; }
  if (on.length === 1) return on[0].builtin ? linkService(project, env) : linkConnectorService(on[0], project, env);
  const close = modal({ title: t('connLinkPick'), center: true,
    body: h('div', { class: 'list' }, on.map((c) => h('div', { class: 'svc pick', onclick: () => { close(); c.builtin ? linkService(project, env) : linkConnectorService(c, project, env); } }, icon('cloud'), h('span', { class: 'nm grow' }, c.name)))),
    actions: (c) => [btn(t('cancel'), { onclick: c })] });
}

async function linkConnectorService(c, project, env) {
  let r;
  try { r = await api('connectors/services?id=' + encodeURIComponent(c.id)); } catch (e) { toast(e.message, true); return; }
  const groups = new Map();
  r.services.forEach((x) => { const k = x.workspace || x.account; if (!groups.has(k)) groups.set(k, []); groups.get(k).push(x); });
  const close = modal({ title: t('link') + ' · ' + c.name + ' · ' + project + '/' + env, wide: true,
    body: h('div', { class: 'list' }, r.services.length ? [...groups].map(([ws, items]) => [h('div', { class: 'group-title' }, ws),
      items.map((x) => h('div', { class: 'svc pick', onclick: async () => {
        try { await api('connectors/link', 'POST', { project, env, id: c.id, service_id: x.id, account: x.account, name: x.name, workspace: x.workspace }); close(); await refresh(); toast(t('linked')); } catch (e) { toast(e.message, true); }
      } }, icon('cloud'), h('span', { class: 'nm grow' }, x.name), h('span', { class: 'faint' }, x.type || '')))]) : h('p', { class: 'help' }, t('connNoServices'))),
    actions: (cl) => [btn(t('cancel'), { onclick: cl })] });
}

// Corner menu: settings, lock and (desktop app only) quit, grouped in one place.
function accountMenuBtn() {
  const b = iconBtn('menu', t('menuTip'), () => {
    const R = S.restricted; // phone / remote session: the server only allows part of the app
    menu(b, [
      { icon: 'list', label: t('audit'), onclick: openAudit },
      R ? null : { icon: 'terminal', label: t('cliGuide'), onclick: openCliGuide },
      { icon: 'shield', label: t('health'), onclick: openHealth },
      R ? null : { icon: 'refresh', label: t('importFrom'), onclick: openImportFrom },
      R ? null : { icon: 'download', label: t('backups'), onclick: openBackups },
      { icon: 'trash', label: t('trash'), onclick: openTrash },
      R ? null : { icon: 'users', label: t('handover'), onclick: openHandover },
      R ? null : { icon: 'puzzle', label: t('extTitle'), onclick: openExtensions },
      R ? null : { icon: 'phone', label: t('lanTitle'), onclick: openLAN },
      R ? null : { icon: 'globe', label: t('egTitle'), onclick: openEgress },
      { icon: 'star', label: t('relTitle'), onclick: openReleases },
      R ? null : { icon: 'gear', label: t('settings'), onclick: openSettings },
      { icon: 'lock', label: t('lock'), onclick: async () => { await api('lock', 'POST', {}).catch(() => {}); showAuth({ msg: ' ' }); } },
      S.quit ? { icon: 'power', label: t('quitApp'), danger: true, onclick: quitApp } : null,
    ]);
  });
  return b;
}

// Browser extension: pair with a one-time code, list and revoke pairings.
function renameExtension(x, done) {
  const n = h('input', { class: 'input', value: x.name, maxlength: 60 });
  const err = h('div', { class: 'err' });
  const go = async (close) => {
    const to = n.value.trim();
    if (!to || to === x.name) { close(); return; }
    try { await api('ext/rename', 'POST', { id: x.id, name: to }); close(); done(); toast(t('saved')); } catch (e) { err.textContent = e.message; }
  };
  modal({ title: t('extRename') + ' · ' + x.name, center: true, body: h('div', {}, h('p', { class: 'help' }, t('extRenameHelp')), n, err),
    actions: (close) => { n.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(close); }); setTimeout(() => { n.focus(); n.select(); }, 30); return [btn(t('cancel'), { onclick: close }), btn(t('save'), { cls: 'primary', onclick: () => go(close) })]; } });
}

async function openExtensions() {
  const body = h('div', {});
  let timer = null;
  modal({ title: t('extTitle'), wide: true, center: true, body, actions: (c) => [btn(t('close'), { onclick: () => { clearInterval(timer); c(); } })] });
  const codeBox = h('div', {});
  const listBox = h('div', {});
  const drawList = async () => {
    let list = [];
    try { list = await api('ext/list'); } catch (e) { listBox.replaceChildren(h('div', { class: 'err' }, e.message)); return; }
    listBox.replaceChildren(h('h4', {}, t('extPaired')),
      list.length ? h('div', { class: 'list' }, list.map((x) => {
        const loc = lang === 'en' ? 'en' : 'pt-BR';
        const used = x.last_use && !x.last_use.startsWith('0001');
        return h('div', { class: 'svc' }, icon('globe'),
          h('div', { class: 'grow' },
            h('div', { class: 'nm' }, x.name, h('span', { class: 'faint' }, ' · ' + t(x.kind === 'firefox' ? 'extKindFirefox' : 'extKindChromium'))),
            h('div', { class: 'help' }, t('extPairedOn', { d: new Date(x.created_at).toLocaleDateString(loc) }) + ' · ' + (used ? t('extLastUse', { d: new Date(x.last_use).toLocaleString(loc) }) : t('extNever')))),
          btn(t('extRename'), { cls: 'sm', onclick: () => renameExtension(x, drawList) }),
          btn(t('extRevoke'), { cls: 'sm danger', onclick: async () => { if (await ask(t('confirmTitle'), t('extRevokeAsk', { n: x.name }))) { try { await api('ext/revoke', 'POST', { id: x.id }); drawList(); } catch (e) { toast(e.message, true); } } } }));
      }))
        : h('p', { class: 'help' }, t('extNone')));
  };
  const gen = btn(t('extGen'), { cls: 'primary', ic: 'key', onclick: async () => {
    try {
      const r = await withReauth(() => api('ext/code', 'POST', {}));
      let left = r.expires_in;
      const num = h('div', { class: 'pair-code' }, r.code.slice(0, 4) + ' ' + r.code.slice(4));
      const info = h('div', { class: 'help' });
      const tick = () => { if (left <= 0) { clearInterval(timer); codeBox.replaceChildren(h('p', { class: 'help' }, t('extExpired')), gen); return; } info.textContent = t('extCodeHelp', { s: left }); left--; };
      clearInterval(timer); timer = setInterval(tick, 1000); tick();
      codeBox.replaceChildren(num, info);
      const poll = setInterval(async () => { if (!document.body.contains(num)) { clearInterval(poll); return; } try { const l = await api('ext/list'); if (l.length !== (drawList.n || 0)) { drawList.n = l.length; drawList(); } } catch (_) { /* ignore */ } }, 2000);
    } catch (e) { toast(e.message, true); }
  } });
  body.append(h('div', { class: 'callout info' }, icon('lock', 15), ' ', t('extIntro')),
    h('h4', {}, t('extStep1')), h('p', { class: 'help' }, t('extInstall')),
    h('h4', {}, t('extStep2')), codeBox, listBox);
  codeBox.append(h('p', { class: 'help' }, t('extPairHelp')), gen);
  await drawList(); drawList.n = (await api('ext/list').catch(() => [])).length;
}

// Release notes (from CHANGELOG.md, the same text for the first-open summary and the history).
// Notes use **bold** and `code`; they are built as DOM nodes, never as HTML.
function noteNodes(text) {
  return text.split(/(\*\*[^*]+\*\*|`[^`]+`)/).filter(Boolean).map((p) =>
    p.startsWith('**') && p.endsWith('**') && p.length > 4 ? h('b', {}, p.slice(2, -2)) : p.startsWith('`') && p.endsWith('`') && p.length > 2 ? h('code', {}, p.slice(1, -1)) : p);
}
function releaseBlock(rel) {
  const when = rel.date ? new Date(rel.date + 'T00:00:00').toLocaleDateString(lang === 'en' ? 'en' : 'pt-BR') : '';
  return h('div', { style: 'margin-bottom:14px' }, h('h4', {}, 'v' + rel.version, when ? h('span', { class: 'faint' }, ' · ' + when) : null),
    h('ul', { class: 'help' }, ((lang === 'en' && rel.notes_en && rel.notes_en.length) ? rel.notes_en : rel.notes).map((n) => h('li', {}, noteNodes(n)))));
}
async function openReleases() {
  let r;
  try { r = await api('releases'); } catch (e) { toast(e.message, true); return; }
  modal({ title: t('relTitle'), wide: true, center: true,
    body: h('div', {}, r.releases.length ? r.releases.map(releaseBlock) : h('p', { class: 'help' }, t('relNone'))),
    actions: (c) => [btn(t('close'), { cls: 'primary', onclick: c })] });
}
// First open of a new version: show its summary once (marked as seen in the vault).
async function maybeShowWhatsNew() {
  try {
    const r = await api('releases');
    if (!r.unseen || !r.unseen.length) return;
    api('releases/seen', 'POST', { version: r.current }).catch(() => {});
    modal({ title: t('relNewTitle', { v: r.current }), wide: true, center: true,
      body: h('div', {}, r.unseen.map(releaseBlock)),
      actions: (c) => [btn(t('relHistory'), { onclick: () => { c(); openReleases(); } }), btn(t('close'), { cls: 'primary', onclick: c })] });
  } catch (_) { /* the notes are a courtesy: never block the app */ }
}

// Phone over the local network: turn it on, scan a QR to pair, list and remove devices.
async function openEgress() {
  const body = h('div', {});
  modal({ title: t('egTitle'), wide: true, center: true, body, actions: (c) => [btn(t('close'), { onclick: c })] });
  let d;
  try { d = await api('egress'); } catch (e) { body.append(h('div', { class: 'err' }, e.message)); return; }
  const loc = lang === 'en' ? 'en' : 'pt-BR';
  const name = (id) => id === 'connectors' ? t('egCatConnectors') : ((d.services.find((x) => x.id === id) || {}).name || id);
  const stay = h('div', { class: 'list' },
    h('div', { class: 'svc' }, icon('puzzle'), h('span', { class: 'nm grow' }, t('egStayExt', { n: d.extensions.length }))),
    h('div', { class: 'svc' }, icon('phone'), h('span', { class: 'nm grow' }, t('egStayLan', { s: d.lan.enabled ? t('egOn') : t('egOff'), n: d.lan.devices.length }))),
    h('div', { class: 'svc' }, icon('globe'), h('span', { class: 'nm grow' }, t('egStayRemote', { s: d.remote ? t('egOn') : t('egOff') }))));
  const on = d.services.filter((x) => x.enabled), off = d.services.filter((x) => !x.enabled);
  const ext = h('div', { class: 'list' }, on.map((x) => h('div', { class: 'svc' }, icon('cloud'),
    h('div', { class: 'grow' },
      h('div', { class: 'nm' }, x.name, h('span', { class: 'faint' }, ' · ' + (x.kind === 'manual' ? t('egManual') : t('egAccts', { l: x.accounts.join(', ') })))),
      h('div', { class: 'mono faint' }, x.host),
      h('div', { class: 'help' }, t('egSends') + ' ' + x.sends.map((k) => t('egSends' + k[0].toUpperCase() + k.slice(1))).join('; '))))));
  const act = { list: 'egActList', diff: 'egActDiff', pull: 'egActPull', push: 'egActPush', import: 'egActImport', check: 'egActCheck', download: 'egActDownload' };
  const log = d.log.length ? h('div', { class: 'list' }, d.log.map((e) => h('div', { class: 'svc' }, icon(e.ok ? 'check' : 'x'),
    h('span', { class: 'nm grow' }, name(e.service) + ' · ' + t(act[e.action] || 'egActCheck'),
      h('span', { class: 'faint' }, ' · ' + new Date(e.at).toLocaleString(loc) + ' · ' + t(e.initiator === 'extension' ? 'egExtInit' : 'egUserInit') + (e.ok ? '' : ' · ' + t('egFailed')))))))
    : h('p', { class: 'help' }, t('egNone'));
  body.replaceChildren(h('div', { class: 'callout info' }, icon('lock', 15), ' ', t('egIntro')), h('p', { class: 'help' }, t('egNever')),
    h('h4', {}, t('egStay')), stay,
    h('h4', {}, t('egExternal')), ext, off.length ? h('p', { class: 'help' }, t('egOffSvcs', { l: off.map((x) => x.name).join(', ') })) : null,
    h('h4', {}, t('egActivity')), log, d.log_total > d.log.length ? h('p', { class: 'help' }, t('egMore', { n: d.log.length, t: d.log_total })) : null,
    h('p', { class: 'help' }, t('egNote')));
}

async function openLAN() {
  const body = h('div', {});
  let timer = null, poll = null;
  const stop = () => { clearInterval(timer); clearInterval(poll); };
  modal({ title: t('lanTitle'), wide: true, center: true, body, actions: (c) => [btn(t('close'), { onclick: () => { stop(); c(); } })] });
  const draw = async () => {
    stop();
    let st;
    try { st = await api('lan/status'); } catch (e) { body.replaceChildren(h('div', { class: 'err' }, e.message)); return; }
    if (!st.enabled) {
      body.replaceChildren(h('div', { class: 'callout info' }, icon('lock', 15), ' ', t('lanIntro')),
        h('p', { class: 'help' }, t('lanOffHelp')), h('p', { class: 'help' }, t('lanWifiWarn')),
        btn(t('lanTurnOn'), { cls: 'primary', onclick: async () => { try { await withReauth(() => api('lan/enable', 'POST', {})); draw(); } catch (e) { toast(e.message, true); } } }));
      return;
    }
    // QR of the first-access address (no pairing code): saves typing the URL on the phone.
    let first = st.url_name ? 'name' : 'ip';
    const addrBox = h('div', { class: 'qr-box' });
    const paintAddr = () => { addrBox.innerHTML = QR.svg(first === 'name' ? st.url_name : st.url_ip, 200); }; // our own generator output
    paintAddr();
    const addrSel = st.url_name && st.url_ip ? h('select', { class: 'input', onchange: () => { first = addrSel.value; paintAddr(); } },
      h('option', { value: 'name' }, t('lanQrName')), h('option', { value: 'ip' }, t('lanQrIp'))) : null;
    const qrBox = h('div', {});
    const gen = btn(t('lanGenQr'), { cls: 'primary', ic: 'key', onclick: async () => {
      try {
        const r = await withReauth(() => api('lan/code', 'POST', {}));
        let use = r.url_name ? 'name' : 'ip', left = r.expires_in;
        const box = h('div', { class: 'qr-box' }), info = h('div', { class: 'help' });
        const paint = () => { box.innerHTML = QR.svg(use === 'name' ? r.url_name : r.url_ip, 240); }; // our own generator output
        const sel = h('select', { class: 'input', onchange: () => { use = sel.value; paint(); } },
          ...[r.url_name ? ['name', t('lanQrName')] : null, r.url_ip ? ['ip', t('lanQrIp')] : null].filter(Boolean).map(([v, l]) => h('option', { value: v }, l)));
        sel.value = use; paint();
        const num = h('div', { class: 'pair-code' }, r.code.slice(0, 4) + ' ' + r.code.slice(4));
        const tick = () => { if (left <= 0) { clearInterval(timer); qrBox.replaceChildren(h('p', { class: 'help' }, t('lanExpired')), gen); return; } info.textContent = t('lanScanHelp', { s: left }); left--; };
        clearInterval(timer); timer = setInterval(tick, 1000); tick();
        qrBox.replaceChildren(h('div', { class: 'qr-wrap' }, box, num, info), h('label', { class: 'field' }, sel));
      } catch (e) { toast(e.message, true); }
    } });
    qrBox.append(gen);
    const fmtD = (iso) => new Date(iso).toLocaleDateString(lang === 'en' ? 'en' : 'pt-BR');
    const certNote = !st.cert_expires ? null : st.cert_warn
      ? h('div', { class: 'callout warn' }, icon('lock', 15), ' ', st.cert_days < 0 ? t('lanCertGone', { d: fmtD(st.cert_expires) }) : t('lanCertSoon', { n: st.cert_days, d: fmtD(st.cert_expires) }))
      : h('p', { class: 'help' }, t('lanCertValid', { d: fmtD(st.cert_expires) }));
    const list = st.devices.length ? h('div', { class: 'list' }, st.devices.map((x) => h('div', { class: 'svc' }, icon('globe'),
      h('span', { class: 'nm grow' }, x.name, h('span', { class: 'faint' }, ' · ' + fmtD(x.created) + (x.last_seen ? ' · ' + t('lanSeen', { d: fmtD(x.last_seen) }) : '') + (x.expired ? ' · ' + t('lanDevExpired') : ''))),
      btn(t('lanRevoke'), { cls: 'sm danger', onclick: async () => { if (await ask(t('confirmTitle'), t('lanRevokeAsk', { n: x.name }))) { try { await api('lan/revoke', 'POST', { id: x.id }); draw(); } catch (e) { toast(e.message, true); } } } }))))
      : h('p', { class: 'help' }, t('lanNone'));
    body.replaceChildren(h('div', { class: 'callout info' }, icon('lock', 15), ' ', t('lanIntro')), h('p', { class: 'help' }, t('lanWifiWarn')),
      h('h4', {}, t('lanStep1')), h('p', { class: 'help' }, t('lanCertHelp')),
      h('div', { class: 'mono' }, st.url_name || st.url_ip), st.url_name && st.url_ip ? h('div', { class: 'mono faint' }, st.url_ip) : null,
      h('p', { class: 'help' }, t('lanQr1Help')), h('div', { class: 'qr-wrap' }, addrBox, addrSel),
      h('div', { class: 'mono faint', style: 'word-break:break-all' }, st.fingerprint), certNote,
      h('h4', {}, t('lanStep2')), qrBox,
      h('h4', {}, t('lanDevices')), list, h('p', { class: 'help' }, t('lanDevTtl', { n: st.device_days })),
      h('p', {}, btn(t('lanTurnOff'), { cls: 'sm', onclick: async () => { try { await api('lan/disable', 'POST', {}); draw(); } catch (e) { toast(e.message, true); } } })));
    const n = st.devices.length;
    poll = setInterval(async () => {
      if (!document.body.contains(body)) { stop(); return; }
      try { const s2 = await api('lan/status'); if (s2.devices.length !== n) { if (s2.devices.length > n) toast(t('lanPairedOk')); draw(); } } catch (_) { /* ignore */ }
    }, 3000);
  };
  await draw();
}

// Handover: builds a separate copy of the open vault, locked with a NEW password
// for the person receiving it. Nothing about the open vault changes.
function openHandover() {
  const chk = (label, on) => { const c = h('input', { type: 'checkbox' }); c.checked = on; return { c, el: h('label', { class: 'chk-line' }, c, h('span', {}, label)) }; };
  const oHist = chk(t('hoHistory'), true), oAudit = chk(t('hoAudit'), true), oTrash = chk(t('hoTrash'), true), oConn = chk(t('hoConnectors'), false);
  const pw = h('input', { class: 'input', type: 'password', autocomplete: 'new-password', placeholder: t('hoNewPw') });
  const pw2 = h('input', { class: 'input', type: 'password', autocomplete: 'new-password', placeholder: t('hoNewPw2') });
  const err = h('div', { class: 'err' });
  const catNames = [...new Set(((S.tree.find((p) => p.name === PW) || { secrets: [] }).secrets).filter((i) => i.kind !== 'wifi' && i.category).map((i) => i.category))];
  const scope = h('select', { class: 'input' }, h('option', { value: '' }, t('hoScopeAll')),
    ...S.tree.filter((p) => p.name !== PW).map((p) => h('option', { value: 'p:' + p.name }, t('hoScopeProject', { n: p.name }))),
    ...catNames.map((c) => h('option', { value: 'c:' + c }, t('hoScopeCat', { n: c }))));
  modal({ title: t('handover') + ' · ' + (S.vault || ''), wide: true, center: true,
    body: h('div', {},
      h('div', { class: 'callout info' }, t('hoIntro', { v: S.vault || '' })),
      h('h4', {}, t('hoScope')), h('label', { class: 'field' }, scope), h('p', { class: 'help' }, t('hoScopeHelp')),
      h('h4', {}, t('hoStep1')), oHist.el, oAudit.el, oTrash.el, oConn.el,
      h('h4', {}, t('hoStep2')), h('p', { class: 'help' }, t('hoPwHelp')), h('label', { class: 'field' }, pw), h('label', { class: 'field' }, pw2), err,
      h('h4', {}, t('hoStep3')), h('ul', { class: 'help' }, ...['hoTip1', 'hoTip2', 'hoTip3', 'hoTip4'].map((k) => h('li', {}, t(k))))),
    actions: (c) => [btn(t('cancel'), { onclick: c }), btn(t('hoCreate'), { cls: 'primary', ic: 'download', onclick: async () => {
      err.textContent = '';
      if (pw.value !== pw2.value) { err.textContent = t('hoMismatch'); return; }
      try {
        const r = await withReauth(() => api('vaults/handover', 'POST', { project: scope.value.startsWith('p:') ? scope.value.slice(2) : '', category: scope.value.startsWith('c:') ? scope.value.slice(2) : '', password: pw.value, dropHistory: oHist.c.checked, dropAudit: oAudit.c.checked, dropTrash: oTrash.c.checked, dropConnectors: oConn.c.checked }));
        saveBlob(unb64(r.data), r.name); c(); toast(t('hoDone', { n: r.name }));
      } catch (e) { err.textContent = e.message; }
    } })] });
}

// Quit the desktop app (it keeps running in the background otherwise).
async function quitApp() {
  if (!(await ask(t('confirmTitle'), t('quitAsk'), { ok: t('quitApp') }))) return;
  await api('quit', 'POST', {}).catch(() => {});
  document.body.replaceChildren(h('p', { class: 'help', style: 'padding:40px;text-align:center' }, t('quitDone')));
}

// Contact: a mailto: link does nothing on machines without a mail app, and most
// people use webmail, so just show the address with a copy button.
const CONTACT_EMAIL = 'contato.damacenotech@gmail.com';
function openContact() {
  modal({
    title: t('contactTitle'), center: true,
    body: h('div', {}, h('p', { class: 'help' }, t('contactHelp')),
      h('input', { class: 'input mono', readonly: true, value: CONTACT_EMAIL, 'aria-label': 'E-mail', onfocus: (e) => e.target.select() })),
    actions: () => [
      btn(t('copyEmail'), { ic: 'copy', cls: 'primary', onclick: async () => { try { await navigator.clipboard.writeText(CONTACT_EMAIL); toast(t('copied')); } catch (_) { toast('Clipboard indisponível', true); } } }),
    ],
  });
}

// Troca segura é uma página (não uma janela): Receber de um lado, Enviar do outro. A página é montada uma vez por abertura
// e reaproveitada nos redesenhos (ex.: após gravar), para não perder o que está na tela.
async function openShare() {
  const a = await api('share/address').catch((e) => { toast(e.message, true); return null; });
  if (!a) return;
  S.shareEl = buildSharePage(a); S.page = 'share'; S.sel = null; S.detail = null; S.vals.clear();
  renderDetail(); renderContent();
  if (els.content) els.content.scrollTop = 0;
}

function shareView() {
  if (!S.shareEl) return homeView();
  const dl = S.shareEl.querySelector('#sh-projects');
  if (dl) dl.replaceChildren(...S.tree.map((p) => h('option', { value: p.name })));
  return S.shareEl;
}

function buildSharePage(a) {
  const section = (title, ...kids) => h('section', { class: 'section' }, h('h4', { class: 'section-title' }, title), kids);
  const addrBox = h('input', { class: 'input mono', readonly: true, value: a.address });
  addrBox.value = a.address;
  // receive
  const paste = h('textarea', { class: 'textarea', placeholder: t('shPaste'), style: 'min-height:90px' });
  const file = h('input', { type: 'file', accept: '.ferrolho,.txt', style: 'display:none' });
  file.addEventListener('change', () => { const f = file.files[0]; if (!f) return; const fr = new FileReader(); fr.onload = () => { paste.value = String(fr.result); }; fr.readAsText(f); });
  const proj = h('input', { class: 'input', placeholder: t('shProject'), list: 'sh-projects' });
  const projList = h('datalist', { id: 'sh-projects' }, S.tree.map((p) => h('option', { value: p.name })));
  const rname = h('input', { class: 'input', placeholder: t('shName') });
  const rerr = h('div', { class: 'err' }), rok = h('div', { class: 'help' });
  // Receber em duas etapas: primeiro mostra nome e destino (sem gravar); a gravação só acontece com uma confirmação,
  // e substituir um item existente exige autorização explícita (o servidor revalida na hora de gravar).
  const pbox = h('div', { style: 'margin-top:8px' });
  const body = () => ({ text: paste.value, project: proj.value.trim(), name: rname.value.trim() });
  const doReceive = async () => {
    rerr.textContent = ''; rok.textContent = ''; pbox.replaceChildren();
    if (!proj.value.trim() || !paste.value.trim()) { rerr.textContent = t('shEmpty'); return; }
    let pv;
    try { pv = await api('share/preview', 'POST', body()); } catch (e) { rerr.textContent = e.message; return; }
    const row = (k, v) => h('div', {}, h('b', {}, k + ': '), v);
    const commit = async (replace) => {
      rerr.textContent = '';
      try {
        const r = await api('share/receive', 'POST', Object.assign(body(), replace ? { replaceat: pv.replace_token } : {}));
        pbox.replaceChildren();
        rok.textContent = t('shSaved') + ' “' + r.name + '”.';
        // A observação do remetente pode ser sensível: só aparece por ação explícita e some ao fechar a janela.
        if (r.note) {
          const note = r.note;
          const nb = btn(t('shNoteShow'), { cls: 'sm', onclick: () => { nb.replaceWith(h('span', {}, ' ' + t('shNote') + ' ' + note)); } });
          rok.append(' ', nb);
        }
        paste.value = ''; await refresh();
      } catch (e) {
        if (e.status === 409) { rerr.textContent = e.message + ' ' + t('shPvChanged'); await doReceive(); rerr.textContent = e.message + ' ' + t('shPvChanged'); }
        else rerr.textContent = e.message;
      }
    };
    const dest = pv.project + (pv.kind === 'var' ? '/' + pv.env : '') + ' (' + (pv.kind === 'var' ? t('shPvVar') : t('shPvSecret')) + (pv.new_project ? ', ' + t('shPvNewProj') : '') + ')';
    pbox.append(h('div', { class: 'callout ' + (pv.exists ? 'danger' : 'warn') },
      h('strong', {}, t('shPvTitle')), row(t('shPvDest'), dest), row(t('shPvName'), pv.name),
      pv.sender_name && pv.sender_name !== pv.name ? row(t('shPvSender'), pv.sender_name) : null,
      h('div', {}, t('shPvUnverified')), pv.exists ? h('div', {}, t('shPvExists')) : null,
      h('div', { class: 'row-flex', style: 'margin-top:8px' },
        pv.exists ? btn(t('shPvReplace'), { cls: 'danger', onclick: () => commit(true) }) : btn(t('shPvSave'), { cls: 'primary', onclick: () => commit(false) }),
        pv.exists ? btn(t('shPvRecheck'), { onclick: doReceive }) : null,
        btn(t('cancel'), { onclick: () => pbox.replaceChildren() }))));
  };
  // send
  const to = h('input', { class: 'input mono', placeholder: t('shTo') });
  const sname = h('input', { class: 'input', placeholder: t('shSecretName') });
  const sval = h('textarea', { class: 'textarea', placeholder: t('shValue'), style: 'min-height:70px' });
  const snote = h('input', { class: 'input', placeholder: t('shNoteOpt') });
  // Gerar senha: criada e cifrada no servidor; o valor nunca chega à tela. A cópia no cofre é opt-in.
  const genOn = h('input', { type: 'checkbox' });
  const glen = h('input', { type: 'range', min: 8, max: 64, value: 24, style: 'width:100%' });
  const glenLabel = h('b', {}, '24');
  glen.addEventListener('input', () => { glenLabel.textContent = glen.value; });
  const gsym = h('input', { type: 'checkbox', checked: true });
  const keepOn = h('input', { type: 'checkbox' });
  const gproj = h('input', { class: 'input', placeholder: t('shGenProject'), list: 'sh-projects' });
  const gcopyName = h('input', { class: 'input', placeholder: t('shGenCopyName') });
  const keepBox = h('div', { style: 'margin-top:8px', hidden: true }, h('label', { class: 'row-flex' }, keepOn, t('shGenSave')),
    h('p', { class: 'help' }, t('shGenSaveHint')), h('div', { class: 'form-grid', hidden: true }, gproj, gcopyName));
  const keepFields = keepBox.lastChild;
  const genBox = h('div', { style: 'margin-top:8px', hidden: true }, h('label', { class: 'field' }, h('span', {}, t('length') + ': ', glenLabel), glen),
    h('label', { class: 'row-flex' }, gsym, t('symbols')));
  const valBox = h('div', { style: 'margin-top:8px' }, sval);
  genOn.addEventListener('change', () => { genBox.hidden = keepBox.hidden = !genOn.checked; valBox.hidden = genOn.checked; if (!genOn.checked) { keepOn.checked = false; keepFields.hidden = true; } });
  keepOn.addEventListener('change', () => { keepFields.hidden = !keepOn.checked; });
  const serr = h('div', { class: 'err' });
  const out = h('div', {});
  const doSeal = async () => {
    serr.textContent = ''; out.replaceChildren();
    try {
      const body = { to: to.value.trim(), name: sname.value.trim(), note: snote.value.trim() };
      if (genOn.checked) {
        body.generate = { length: Number(glen.value), symbols: gsym.checked };
        if (keepOn.checked) body.save = { project: gproj.value.trim(), name: gcopyName.value.trim() };
      } else body.value = sval.value;
      const r = await api('share/send', 'POST', body);
      const ta = h('textarea', { class: 'textarea mono', readonly: true, style: 'min-height:120px' }); ta.value = r.text;
      const dl = () => { const u = URL.createObjectURL(new Blob([r.text], { type: 'text/plain' })); const l = h('a', { href: u, download: 'segredo.ferrolho' }); document.body.append(l); l.click(); l.remove(); setTimeout(() => URL.revokeObjectURL(u), 1000); };
      out.replaceChildren(h('p', { class: 'help' }, (r.generated ? t('shGenDone') + ' ' : '') + (r.saved ? t('shGenSaved') + ' ' + r.saved + '. ' : '') + t('shRecipient') + ': ' + r.fingerprint + ' · ' + t('shResult')), ta,
        h('div', { class: 'row-flex', style: 'margin-top:8px' }, btn(t('copy'), { ic: 'copy', onclick: () => copyText(r.text) }), btn(t('shDownload'), { ic: 'download', onclick: dl })));
      sval.value = '';
    } catch (e) { serr.textContent = e.message; }
  };
  const recvCol = h('div', { class: 'share-col' }, h('h2', {}, icon('download', 16), t('shRecv')),
    h('p', { class: 'help' }, t('shRecvHint')), paste, file,
    h('div', { class: 'form-grid2', style: 'margin-top:10px' }, proj, rname), projList,
    h('div', { class: 'row-flex', style: 'margin-top:10px' }, btn(t('shFile'), { ic: 'download', onclick: () => file.click() }), btn(t('shReceive'), { cls: 'primary', onclick: doReceive })),
    rerr, rok, pbox);
  const sendCol = h('div', { class: 'share-col' }, h('h2', {}, icon('share', 16), t('shSend')),
    h('p', { class: 'help' }, t('shSendHint')), to,
    h('div', { style: 'margin-top:8px' }, sname), valBox,
    h('label', { class: 'row-flex', style: 'margin-top:8px' }, genOn, t('shGen')), h('p', { class: 'help' }, t('shGenHint')), genBox, keepBox,
    h('div', { style: 'margin-top:8px' }, snote), serr,
    h('div', { style: 'margin-top:10px' }, btn(t('shSeal'), { cls: 'primary', onclick: doSeal })), out);
  return h('div', { class: 'page share-page' },
    h('div', { class: 'crumbs' },
      h('a', { href: '#', class: 'crumb', onclick: (ev) => { ev.preventDefault(); select(null); } }, icon('layers', 13), t('projects')),
      h('span', { class: 'sep' }, '›'), h('b', {}, t('shareTitle'))),
    h('div', { class: 'page-head' }, h('div', { class: 'title' }, h('h1', {}, t('shareTitle')))),
    h('p', { class: 'help' }, t('shareHelp')),
    h('div', { class: 'share-addr' }, h('h4', { class: 'section-title' }, t('shMy')), h('p', { class: 'help' }, t('shMyHint')), addrBox,
      h('div', { class: 'row-flex', style: 'margin-top:8px' }, btn(t('copy'), { ic: 'copy', onclick: () => copyText(a.address) }), h('span', { class: 'faint' }, t('shFp') + ': ' + a.fingerprint))),
    h('div', { class: 'share-cols' }, sendCol, recvCol));
}

async function openRenderSettings() {
  let st;
  try { st = await api('render/key'); } catch (e) { toast(e.message, true); return; }
  const label = h('input', { class: 'input', placeholder: t('keyLabel'), 'aria-label': t('keyLabel') });
  const key = h('input', { class: 'input', type: 'password', placeholder: 'rnd_…', autocomplete: 'off', 'aria-label': 'API key' });
  const err = h('div', { class: 'err' });
  const report = h('div', { class: 'report' });
  const section = (title, ...kids) => h('section', { class: 'section' }, title ? h('h4', { class: 'section-title' }, title) : null, kids);

  const perms = h('ul', { class: 'perms' }, ['Services → Read', 'Environment variables and secret files → Read & write', 'Projects and environments → Read']
    .map((x) => h('li', {}, icon('check'), x)));
  const keyList = st.labels.length
    ? h('div', { class: 'list flat' }, st.labels.map((l) => h('div', { class: 'svc' }, icon('key'), h('span', { class: 'nm grow' }, l),
      iconBtn('trash', t('del'), async () => { if (await ask(t('confirmTitle'), t('confirmDelKey'))) { try { await api('render/key', 'DELETE', { label: l }); closeAllModals(); openRenderSettings(); } catch (e) { toast(e.message, true); } } }, 'danger'))))
    : h('p', { class: 'hint' }, t('noKeys'));
  const run = async () => {
    report.replaceChildren(h('p', { class: 'hint' }, '…'));
    try { report.replaceChildren(servicesReport(await api('render/services'), true, false)); } catch (e) { report.replaceChildren(h('div', { class: 'callout danger' }, e.message)); }
  };
  const addKey = async () => {
    try { await api('render/key', 'POST', { label: label.value.trim(), key: key.value }); closeAllModals(); openRenderSettings(); toast(t('saved')); } catch (e) { err.textContent = e.message; }
  };
  key.addEventListener('keydown', (e) => { if (e.key === 'Enter') addKey(); });

  modal({
    title: t('renderTitle'), wide: true, center: true,
    body: h('div', {},
      section(null, h('div', { class: 'callout info' }, t('renderHelp'))),
      section(t('renderPermsTitle'), h('p', { class: 'hint' }, t('renderPermsOr')), perms,
        h('a', { class: 'btn', href: 'https://dashboard.render.com/u/settings?add-api-key', target: '_blank', rel: 'noopener noreferrer' }, icon('external'), h('span', {}, t('openRender')))),
      section(t('keysTitle'), keyList),
      section(t('addKeyTitle'),
        h('div', { class: 'form-grid' },
          h('label', { class: 'field flat' }, h('span', {}, t('keyLabel')), label),
          h('label', { class: 'field flat' }, h('span', {}, 'API key'), key),
          btn(t('addKey'), { cls: 'primary', ic: 'plus', onclick: addKey })),
        err),
      st.labels.length ? section(t('servicesTitle'),
        h('div', { class: 'row-flex wrap' },
          btn(t('importAll'), { cls: 'primary', ic: 'download', onclick: () => { closeAllModals(); importFromRender(); } }),
          btn(t('testKeys'), { ic: 'refresh', onclick: run })),
        report) : null),
    actions: (close) => [btn(t('close'), { onclick: close })],
  });
}

// Group services like the Render dashboard: Workspace › Project.
function groupServices(services) {
  const groups = {};
  for (const x of services) { const k = x.workspace + (x.project ? ' › ' + x.project : ''); (groups[k] = groups[k] || []).push(x); }
  return Object.entries(groups);
}

function servicesReport(r, canImport, offerAll = true) {
  const parts = [];
  if (r.errors.length) parts.push(h('div', { class: 'callout danger' }, r.errors.map((e) => h('div', {}, '⚠ ' + e))));
  if (!r.services.length) { parts.push(h('p', { class: 'help' }, t('noServices'))); return h('div', {}, parts); }
  if (canImport && offerAll) parts.push(h('div', { style: 'margin:12px 0 0' }, btn(t('importAll') + ' (' + r.services.length + ')', { cls: 'primary', ic: 'download', onclick: () => importAll(r.services.length) })));
  parts.push(h('div', { class: 'list' }, groupServices(r.services).map(([ws, list]) => [
    h('div', { class: 'group-title' }, ws),
    list.map((x) => h('div', { class: 'svc' }, icon('cloud'), h('span', { class: 'nm grow' }, x.name), h('span', { class: 'faint' }, (x.environment ? x.environment + ' · ' : '') + x.type),
      canImport ? btn(t('importVars'), { cls: 'sm', onclick: () => importService(x) }) : null)),
  ])));
  return h('div', {}, parts);
}

// One-click entry point: list what the stored keys can see, then offer to import everything.
async function importFromRender() {
  let st;
  try { st = await api('render/key'); } catch (e) { toast(e.message, true); return; }
  if (!st.labels.length) { openRenderSettings(); return; }
  try {
    const r = await api('render/services');
    if (!r.services.length) { modal({ title: t('importAll'), body: servicesReport(r, false), actions: (c) => [btn(t('close'), { onclick: c })] }); return; }
    importAll(r.services.length, r.errors);
  } catch (e) { toast(e.message, true); }
}

// Imports from every ACTIVE connector (Render + the hosting connectors that have an account and can be read).
async function importEverything() {
  let list;
  try { list = await api('connectors'); } catch (e) { toast(e.message, true); return; }
  const active = list.filter((c) => c.enabled && c.accounts.length && (c.builtin || (c.caps && c.caps.read)));
  const writeOnly = list.filter((c) => c.enabled && c.accounts.length && !c.builtin && !(c.caps && c.caps.read));
  if (!active.length) { toast(t('importNone'), true); openConnectors(); return; }
  const out = h('div', {});
  const err = h('div', { class: 'err' });
  modal({ title: t('importShort'), wide: true, center: true,
    body: h('div', {}, h('p', { class: 'help' }, t('importEverythingHelp')),
      h('div', { class: 'list' }, active.map((c) => h('div', { class: 'svc' }, icon('cloud'), h('span', { class: 'nm grow' }, c.name || cname(c.id)), h('span', { class: 'faint' }, c.accounts.join(', '))))),
      writeOnly.length ? h('p', { class: 'help' }, t('importWriteOnly', { names: writeOnly.map((c) => c.name || cname(c.id)).join(', ') })) : null, err, out),
    actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('importShort'), { cls: 'primary', ic: 'download', onclick: async (ev) => {
      const b = ev.currentTarget; b.disabled = true; err.textContent = '';
      const rows = [], warns = [];
      for (const c of active) {
        out.replaceChildren(h('p', { class: 'help' }, t('importing', { name: c.name || cname(c.id) })));
        try {
          const r = c.builtin ? await api('render/import-all', 'POST', {}) : await api('connectors/import-all', 'POST', { id: c.id });
          (r.errors || []).forEach((e) => warns.push((c.name || cname(c.id)) + ': ' + e));
          (r.results || []).forEach((x) => rows.push({ from: c.name || cname(c.id), ...x }));
        } catch (e) { warns.push((c.name || cname(c.id)) + ': ' + e.message); }
      }
      await refresh();
      const ok = rows.filter((x) => !x.error).length;
      out.replaceChildren(
        h('div', { class: ok ? 'callout info' : 'callout warn' }, t('importedTotal', { n: ok, t: rows.length })),
        warns.map((w) => h('div', { class: 'callout warn' }, '⚠ ' + w)),
        conflictNote(rows, async () => { for (const c of active) await api(c.builtin ? 'render/import-all' : 'connectors/import-all', 'POST', c.builtin ? { on_conflict: 'update' } : { id: c.id, on_conflict: 'update' }); }),
        h('div', { class: 'list' }, rows.map((x) => h('div', { class: 'svc' }, icon(x.error ? 'x' : 'check'), h('span', { class: 'nm grow' }, x.project || x.service), h('span', { class: 'faint' }, x.from),
          h('span', { class: x.error ? 'err' : 'faint', style: 'margin:0' }, x.error ? x.error : x.count + ' ' + t('varsImported'))))));
      b.remove();
    } })] });
}

// Aviso depois de importar variáveis: algumas já existiam com outro valor e foram mantidas.
function conflictNote(rows, rerun) {
  const n = rows.reduce((a, x) => a + (x.conflicts || 0), 0);
  if (!n) return null;
  const box = h('div', { class: 'callout warn' });
  const b = btn(t('varUpdateAll', { n }), { onclick: async () => {
    b.disabled = true;
    try { await rerun(); await refresh(); box.replaceChildren(t('varUpdatedDone')); } catch (e) { box.replaceChildren(e.message); }
  } });
  box.replaceChildren(t('varConflictNote', { n }), ' ', b);
  return box;
}

function importAll(n, warnings = []) {
  const err = h('div', { class: 'err' });
  modal({ title: t('importAll'), body: h('div', {}, warnings.map((w) => h('div', { class: 'callout warn' }, '⚠ ' + w)), h('p', { class: 'help' }, t('importAllHelp', { n })), err),
    actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('importAll'), { cls: 'primary', onclick: async (ev) => {
      const b = ev.currentTarget; b.disabled = true;
      try {
        const r = await api('render/import-all', 'POST', {});
        closeAllModals();
        await refresh();
        modal({ title: t('importAll'), wide: true,
          body: h('div', {}, r.errors.map((e) => h('div', { class: 'callout danger' }, '⚠ ' + e)),
            conflictNote(r.results, () => api('render/import-all', 'POST', { on_conflict: 'update' })),
            h('div', { class: 'list' }, r.results.map((x) => h('div', { class: 'svc' }, icon(x.error ? 'x' : 'check'), h('span', { class: 'nm grow' }, x.project || x.service),
              h('span', { class: x.error ? 'err' : 'faint', style: 'margin:0' }, x.error ? x.error : x.count + ' ' + t('varsImported') + (x.skipped ? ' · ' + x.skipped + ' ' + t('ignored') : '')))))),
          actions: (c) => [btn(t('close'), { cls: 'primary', onclick: c })] });
      } catch (e) { err.textContent = e.message; b.disabled = false; }
    } })] });
}

function importService(x) {
  const clean = (v) => v.replace(/[^\p{L}\p{N}._ -]/gu, '-').replace(/^[ ._-]+/, '').slice(0, 64);
  const pj = h('input', { class: 'input', value: clean(x.project || 'Sem projeto') });
  const en = h('input', { class: 'input', value: clean(x.name) });
  const err = h('div', { class: 'err' });
  modal({ title: t('importVars') + ' · ' + x.name,
    body: h('div', {}, h('label', { class: 'field' }, h('span', {}, t('projectName')), pj), h('label', { class: 'field' }, h('span', {}, t('envName')), en), err),
    actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('importVars'), { cls: 'primary', onclick: async () => {
      try {
        const r = await api('render/import', 'POST', { project: pj.value.trim(), env: en.value.trim(), service_id: x.id, workspace: x.workspace, key_label: x.key_label });
        closeAllModals(); S.open.add(pj.value.trim()); S.sel = { project: pj.value.trim(), env: en.value.trim() }; S.detail = null;
        await refresh(); toast(r.imported + ' ' + t('varsImported'));
      } catch (e) { err.textContent = e.message; }
    } })] });
}

async function linkService(project, env) {
  let r;
  try { r = await api('render/services'); } catch (e) { toast(e.message, true); return; }
  if (!r.services.length) { modal({ title: t('link'), body: servicesReport(r, false), actions: (c) => [btn(t('close'), { onclick: c })] }); return; }
  const close = modal({ title: t('link') + ' · ' + project + '/' + env, wide: true,
    body: h('div', {}, h('p', { class: 'help' }, t('linkHelp')),
      h('div', { class: 'list' }, groupServices(r.services).map(([ws, list]) => [
        h('div', { class: 'group-title' }, ws),
        list.map((x) => h('div', { class: 'svc pick', onclick: async () => {
          try { await api('render/link', 'POST', { project, env, service_id: x.id, workspace: x.workspace, key_label: x.key_label }); close(); await refresh(); toast(t('linked')); } catch (e) { toast(e.message, true); }
        } }, icon('cloud'), h('span', { class: 'nm grow' }, x.name), h('span', { class: 'faint' }, (x.environment ? x.environment + ' · ' : '') + x.type))),
      ]))),
    actions: (c) => [btn(t('cancel'), { onclick: c })] });
}

function diffBody(d, generic) {
  if (!d.added.length && !d.changed.length && !d.removed.length) return h('div', { class: 'callout info' }, t('noDiff'));
  const sec = (title, cls, sign, arr) => arr.length ? h('div', { class: 'sect' }, h('h4', {}, title + ' (' + arr.length + ')'), arr.map((k) => h('div', { class: 'diff-row ' + cls }, h('span', {}, sign), k))) : null;
  return h('div', {}, sec(t('diffAdded'), 'add', '+', d.added), sec(t('diffChanged'), 'chg', '~', d.changed), sec(generic ? t('connRemoteOnly') : t('diffRemoved'), 'rem', '−', d.removed));
}

const envOf = (project, env) => { const p = S.tree.find((x) => x.name === project); return p ? p.envs.find((e) => e.name === env) : null; };
const baseOf = (project, env) => { const e = envOf(project, env); return e && e.link ? 'connectors' : 'render'; };
async function renderDiff(project, env) {
  try {
    const d = await api(baseOf(project, env) + '/diff?' + new URLSearchParams({ project, env }));
    modal({ title: t('diff'), body: diffBody(d), actions: (c) => [btn(t('close'), { onclick: c })] });
  } catch (e) { toast(e.message, true); }
}

async function renderPull(project, env) {
  try { await api(baseOf(project, env) + '/pull', 'POST', { project, env }); await refresh(); toast(t('pulled')); } catch (e) { toast(e.message, true); }
}

async function renderPush(project, env) {
  try {
    const base = baseOf(project, env);
    const info = envOf(project, env);
    let d = { added: [], changed: [], removed: [] }, canCompare = true;
    try { d = await api(base + '/diff?' + new URLSearchParams({ project, env })); } catch (e) { if (base === 'render') throw e; canCompare = false; }
    const generic = base === 'connectors';
    const target = generic ? cname(info.link.connector) + ' · ' + (info.link.workspace ? info.link.workspace + ' · ' : '') + info.link.name : (info && info.render_workspace ? info.render_workspace + ' · ' : '') + (info ? info.render_service_id : '');
    modal({ title: t('push'), wide: true,
      body: h('div', {}, h('div', { class: 'row-flex' }, h('b', {}, t('pushTarget') + ':'), h('span', { class: 'chip ok' }, h('span', { class: 'dot' }), target)),
        h('div', { class: 'callout ' + (!generic && d.removed.length ? 'danger' : 'warn') }, generic ? t('connPushNote') : t('pushWarn')),
        canCompare ? diffBody(d, generic) : h('div', { class: 'callout info' }, t('connNoCompare'))),
      actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('push'), { cls: 'primary', ic: 'upload', onclick: async () => {
        try { await api(base + '/push', 'POST', { project, env, confirm: true }); close(); toast(t('pushed')); } catch (e) { toast(e.message, true); }
      } })] });
  } catch (e) { toast(e.message, true); }
}

// ---------------------------------------------------------------- helpers: base64 + key files
function b64(buf) {
  const u = new Uint8Array(buf); let s = '';
  for (let i = 0; i < u.length; i += 0x8000) s += String.fromCharCode.apply(null, u.subarray(i, i + 0x8000));
  return btoa(s);
}
const unb64 = (s) => Uint8Array.from(atob(s), (c) => c.charCodeAt(0));
const readFile = (file, asText) => new Promise((res, rej) => { const fr = new FileReader(); fr.onload = () => res(fr.result); fr.onerror = () => rej(new Error('leitura falhou')); asText ? fr.readAsText(file) : fr.readAsArrayBuffer(file); });
function saveBlob(data, name, type = 'application/octet-stream') {
  const u = URL.createObjectURL(new Blob([data], { type }));
  const a = h('a', { href: u, download: name }); document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(u), 1500);
}
// A file input that remembers the chosen key file (as base64) in `.b64`.
function keyFilePicker(label) {
  const box = { b64: '' };
  const input = h('input', { type: 'file', style: 'display:none' });
  const name = h('span', { class: 'faint' }, '');
  input.addEventListener('change', async () => { const f = input.files[0]; if (!f) return; box.b64 = b64(await readFile(f)); name.textContent = f.name; });
  box.el = h('div', { class: 'row-flex' }, btn(label || t('keyfileChoose'), { ic: 'key', onclick: () => input.click() }), name, input);
  return box;
}

// ---------------------------------------------------------------- item kinds
const KINDS = ['', 'login', 'wifi', 'card', 'identity', 'ssh', 'license', 'note'];
const KIND_TPL = {
  login: [['usuário', 0], ['URL', 0]], wifi: [['SSID', 0], ['Segurança', 0]], card: [['titular', 0], ['validade', 0], ['código (CVV)', 1]],
  identity: [['nome completo', 0], ['e-mail', 0], ['telefone', 0], ['documento', 1]],
  ssh: [['chave pública', 0], ['passphrase', 1]], license: [['produto', 0], ['e-mail da licença', 0]], note: [],
};
const kindLabel = (k) => t('kinds')[k || 'generic'];

async function editMeta(ctx, it) {
  let d;
  try { d = await reveal(ctx, it.key); } catch (e) { toast(e.message, true); return; }
  const kindSel = h('select', { class: 'input' }, KINDS.map((k) => h('option', { value: k }, kindLabel(k))));
  kindSel.value = d.kind || '';
  let fields = (d.fields || []).map((f) => ({ ...f }));
  const fieldBox = h('div', { class: 'fields-edit' });
  const drawFields = () => {
    fieldBox.replaceChildren(...fields.map((f, i) => {
      const n = h('input', { class: 'input', placeholder: t('fieldName'), value: f.name }); n.addEventListener('input', () => { f.name = n.value; });
      const v = h('input', { class: 'input', type: f.secret ? 'password' : 'text', placeholder: t('fieldValue'), value: f.value }); v.addEventListener('input', () => { f.value = v.value; });
      const sec = h('input', { type: 'checkbox', title: t('hiddenField') }); sec.checked = !!f.secret;
      sec.addEventListener('change', () => { f.secret = sec.checked; v.type = f.secret ? 'password' : 'text'; });
      return h('div', { class: 'field-row' }, n, v, h('label', { class: 'chk', title: t('hiddenField') }, sec, icon('eyeOff', 14)), iconBtn('x', t('del'), () => { fields.splice(i, 1); drawFields(); }));
    }), btn(t('addField'), { ic: 'plus', cls: 'sm', onclick: () => { fields.push({ name: '', value: '', secret: false }); drawFields(); } }));
  };
  drawFields();
  kindSel.addEventListener('change', () => {
    if (!fields.length || fields.every((f) => !f.value)) fields = (KIND_TPL[kindSel.value] || []).map(([name, secret]) => ({ name, value: '', secret: !!secret }));
    drawFields();
  });
  const tags = h('input', { class: 'input', placeholder: t('tagsPh'), value: (d.tags || []).join(', ') });
  const isPw = ctx.project === PW && !ctx.env;
  const catSel = h('select', { class: 'input' }, [['', t('pwNoCat')], ...pwCats().map((c) => [c.name, c.name])].map(([v, l]) => h('option', { value: v }, l)));
  catSel.value = d.category || '';
  const fav = h('input', { type: 'checkbox' }); fav.checked = !!d.favorite;
  const totp = h('input', { class: 'input mono', type: 'password', placeholder: t('totpPh'), value: d.totp || '', autocomplete: 'off' });
  const rot = h('input', { class: 'input', type: 'number', min: 0, max: 3650, placeholder: '0', value: d.rotate_days || 0 });
  const exp = h('input', { class: 'input', type: 'date', value: d.expires_at ? d.expires_at.slice(0, 10) : '' });
  const err = h('div', { class: 'err' });
  modal({ title: t('editDetails') + ' · ' + it.key, wide: true, center: true,
    body: h('div', {},
      h('div', { class: 'form-grid2' }, h('label', { class: 'field' }, h('span', {}, t('kindLabel')), kindSel), h('label', { class: 'field' }, h('span', {}, t('tags')), tags)),
      isPw ? h('label', { class: 'field' }, h('span', {}, t('pwCategory')), catSel) : null,
      h('label', { class: 'chk-line' }, fav, h('span', {}, t('favorite'))),
      h('div', { class: 'sect' }, h('h4', {}, t('fields')), fieldBox),
      h('div', { class: 'form-grid2' }, h('label', { class: 'field' }, h('span', {}, 'TOTP'), totp), h('label', { class: 'field' }, h('span', {}, t('rotateDays')), rot)),
      h('label', { class: 'field' }, h('span', {}, t('expires')), exp), err),
    actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('save'), { cls: 'primary', onclick: async () => {
      try {
        await api('meta', 'POST', { project: ctx.project, env: ctx.env, key: it.key, meta: { kind: kindSel.value, fields: fields.filter((f) => f.name.trim()), tags: tags.value.split(','), favorite: fav.checked, category: isPw ? catSel.value : undefined, totp: totp.value.trim(), rotate_days: +rot.value || 0, expires_at: exp.value ? new Date(exp.value + 'T12:00:00Z').toISOString() : null } });
        close(); await refresh(); toast(t('saved'));
      } catch (e) { err.textContent = e.message; }
    } })] });
}

// Códigos de recuperação de 2FA de um item: um por vez, revelar/copiar não consome, só «Marcar como usado».
function backupCodesBlock(ctx, it) {
  const box = h('div', { class: 'sect' });
  const loc = lang === 'en' ? 'en' : 'pt-BR';
  const q = { project: ctx.project, name: it.key };
  const call = (action, extra = {}) => api('codes', 'POST', { action, ...q, ...extra });
  const shown = h('div', {});
  const draw = async () => {
    let st;
    try { st = await api('codes?' + new URLSearchParams(q)); } catch (e) { box.replaceChildren(h('div', { class: 'err' }, e.message)); return; }
    const showNext = async () => {
      try {
        const r = await withReauth(() => call('next'));
        const code = h('span', { class: 'totp-code mono' }, r.code);
        shown.replaceChildren(h('div', { class: 'kv', style: 'flex-wrap:wrap;justify-content:flex-start;align-items:center' }, code, iconBtn('copy', t('copy'), () => copyText(r.code)),
          btn(t('bcMarkUsed'), { cls: 'sm primary', onclick: async () => { try { await call('use', { id: r.id }); shown.replaceChildren(); toast(t('bcMarked')); draw(); } catch (e) { toast(e.message, true); } } }),
          btn(t('bcHide'), { cls: 'sm', onclick: () => shown.replaceChildren() })), h('p', { class: 'help' }, t('bcHint')));
      } catch (e) { toast(e.message, true); }
    };
    const importCodes = () => {
      const ta = h('textarea', { class: 'textarea mono', placeholder: t('bcImportHelp'), style: 'min-height:140px', spellcheck: 'false', autocomplete: 'off' });
      const rep = h('input', { type: 'checkbox' }); const err = h('div', { class: 'err' });
      modal({ title: t('bcImport') + ' · ' + it.key, center: true, body: h('div', {}, h('p', { class: 'help' }, t('bcImportHelp')), ta,
        st.total ? h('label', { class: 'row-flex', style: 'margin-top:8px' }, rep, t('bcReplace')) : null, err),
      actions: (close) => [btn(t('cancel'), { onclick: () => { ta.value = ''; close(); } }), btn(t('bcImport'), { cls: 'primary', onclick: async () => {
        try { const r = await call('import', { text: ta.value, replace: rep.checked }); ta.value = ''; close(); toast(t('bcImported', { n: r.added })); draw(); } catch (e) { err.textContent = e.message; }
      } })] });
    };
    const usedList = st.used.length ? h('details', { class: 'sect' }, h('summary', {}, t('bcUsed', { n: st.used.length })),
      st.used.map((u) => h('div', { class: 'kv' }, h('span', { class: 'faint grow' }, '•••• · ' + t('bcUsedAt', { d: new Date(u.used_at).toLocaleString(loc) })),
        btn(t('bcUndo'), { cls: 'sm', onclick: async () => { try { await call('undo', { id: u.id }); draw(); } catch (e) { toast(e.message, true); } } })))) : null;
    box.replaceChildren(h('h4', {}, t('bcTitle')),
      h('p', { class: 'help' }, st.total ? t('bcCount', { n: st.left, t: st.total }) : t('bcNone')),
      h('div', { class: 'row-flex wrap' }, st.left ? btn(t('bcNext'), { ic: 'key', cls: 'sm', onclick: showNext }) : null, btn(t('bcImport'), { ic: 'plus', cls: 'sm', onclick: importCodes }),
        st.total ? btn(t('bcClear'), { cls: 'sm danger', onclick: async () => { if (await ask(t('confirmTitle'), t('bcClearAsk'))) { try { await withReauth(() => call('clear')); shown.replaceChildren(); draw(); } catch (e) { toast(e.message, true); } } } }) : null),
      shown, usedList);
  };
  draw();
  return box;
}

// Extra info shown in the detail panel once the value was revealed.
function extrasBlock(ctx, it, data) {
  const out = h('div', {});
  if (S.totpTimer) { clearInterval(S.totpTimer); S.totpTimer = null; }
  if (data.fields && data.fields.length) {
    out.append(h('div', { class: 'sect' }, h('h4', {}, t('fields')), data.fields.map((f) => {
      const v = h('span', { class: 'v mono' }, f.secret ? '••••••••' : f.value); let on = !f.secret;
      return h('div', { class: 'kv' }, h('span', {}, f.name), v, f.secret ? iconBtn('eye', t('show'), () => { on = !on; v.textContent = on ? f.value : '••••••••'; }) : null, iconBtn('copy', t('copy'), () => copyText(f.value)));
    })));
  }
  if (data.totp) {
    const code = h('span', { class: 'totp-code mono' }, '······'), left = h('span', { class: 'faint' }, '');
    let remain = 0;
    const load = async () => { try { const r = await withReauth(() => api('totp?' + new URLSearchParams({ project: ctx.project, env: ctx.env, key: it.key }))); code.textContent = r.code.replace(/(\d{3})(\d+)/, '$1 $2'); code.dataset.raw = r.code; remain = r.remaining; } catch (e) { code.textContent = '—'; left.textContent = e.message; } };
    load();
    S.totpTimer = setInterval(() => { if (!code.isConnected) { clearInterval(S.totpTimer); return; } if (--remain <= 0) load(); else left.textContent = remain + 's'; }, 1000);
    out.append(h('div', { class: 'sect' }, h('h4', {}, t('totpTitle')), h('div', { class: 'kv' }, code, left, iconBtn('copy', t('copy'), () => copyText(code.dataset.raw || '')))));
  }
  if (!ctx.env) out.append(backupCodesBlock(ctx, it));
  const files = h('div', {});
  const drawFiles = (list) => {
    files.replaceChildren(...(list || []).map((a) => h('div', { class: 'kv' }, icon('download', 14), h('span', { class: 'grow' }, a.name),
      iconBtn('download', t('shDownload'), async () => { try { const r = await withReauth(() => api('attachment?' + new URLSearchParams({ project: ctx.project, env: ctx.env, key: it.key, name: a.name }))); saveBlob(unb64(r.data), a.name); } catch (e) { toast(e.message, true); } }),
      iconBtn('trash', t('del'), async () => { try { await api('attachment', 'DELETE', { project: ctx.project, env: ctx.env, key: it.key, name: a.name }); const d2 = await reveal(ctx, it.key); drawFiles(d2.attachments); refresh(); } catch (e) { toast(e.message, true); } }))));
  };
  drawFiles(data.attachments);
  const pick = h('input', { type: 'file', style: 'display:none' });
  pick.addEventListener('change', async () => {
    const f = pick.files[0]; if (!f) return;
    try { await api('attachment', 'POST', { project: ctx.project, env: ctx.env, key: it.key, name: f.name, data: b64(await readFile(f)) }); const d2 = await reveal(ctx, it.key); drawFiles(d2.attachments); refresh(); toast(t('saved')); } catch (e) { toast(e.message, true); }
  });
  out.append(h('div', { class: 'sect' }, h('h4', {}, t('attachments')), files, pick, btn(t('addFile'), { ic: 'plus', cls: 'sm', onclick: () => pick.click() })));
  return out;
}

// ---------------------------------------------------------------- settings / security / backups / trash / health / import
const sec = (title, ...kids) => h('section', { class: 'section' }, title ? h('h4', { class: 'section-title' }, title) : null, kids);

async function openSettings() {
  const st = await api('state');
  const body = h('div', {});
  let closeFn;
  const draw = async () => {
    const sc = await api('security');
    const themeBtn = btn(t('theme') + ': ' + ({ auto: 'auto', dark: t('dark'), light: t('light') })[LS.get('theme', 'light')], { ic: 'sun', onclick: () => { LS.set('theme', ({ light: 'dark', dark: 'auto', auto: 'light' })[LS.get('theme', 'light')]); applyTheme(); draw(); } });
    const langBtn = btn(t('language'), { ic: 'globe', onclick: () => { LS.set('lang', lang === 'pt' ? 'en' : 'pt'); location.reload(); } });
    const clip = h('select', { class: 'input' }, [['10', '10 s'], ['30', '30 s'], ['60', '60 s'], ['0', t('never')]].map(([v, l]) => h('option', { value: v }, l)));
    clip.value = LS.get('clip', '30'); clip.addEventListener('change', () => { LS.set('clip', clip.value); toast(t('saved')); });
    const vsel = h('select', { class: 'input' }, st.vaults.map((n) => h('option', { value: n }, n))); vsel.value = st.vault;
    vsel.addEventListener('change', async () => { await api('vaults/select', 'POST', { name: vsel.value }); closeFn(); const s2 = await api('state'); S.keyfile = !!s2.keyfile; showAuth({ setup: !s2.exists, touch: s2.touchid, keyfile: s2.keyfile, state: s2, msg: ' ' }); });
    const newName = h('input', { class: 'input', placeholder: t('vaultName') });
    const newVault = btn(t('newVault'), { ic: 'plus', onclick: async () => {
      try { await api('vaults/select', 'POST', { name: newName.value.trim() }); closeFn(); const s2 = await api('state'); showAuth({ setup: !s2.exists, touch: s2.touchid, keyfile: s2.keyfile, state: s2, msg: ' ' }); } catch (e) { toast(e.message, true); }
    } });
    body.replaceChildren(
      sec(t('appearance'), h('div', { class: 'row-flex wrap' }, themeBtn, langBtn), h('label', { class: 'field', style: 'margin-top:10px' }, h('span', {}, t('clipboard')), clip)),
      sec(t('vaults'), h('label', { class: 'field' }, h('span', {}, t('switchVault')), vsel), h('div', { class: 'form-grid', style: 'grid-template-columns:1fr auto;margin-top:10px' }, newName, newVault)),
      sec(t('security'),
        h('div', { class: 'kv' }, h('span', {}, t('keyfile')), h('b', {}, sc.keyfile ? t('connOn') : t('connOff')), h('span', { class: 'grow' }), btn(sc.keyfile ? t('keyfileDisable') : t('keyfileEnable'), { cls: 'sm', onclick: () => keyFileDialog(sc.keyfile, draw) })),
        h('p', { class: 'help' }, t('keyfileHelp')),
        h('div', { class: 'kv' }, h('span', {}, t('recovery')), h('b', {}, sc.recovery ? t('connOn') : t('connOff')), h('span', { class: 'grow' }),
          btn(sc.recovery ? t('recoveryRenew') : t('recoveryCreate'), { cls: 'sm', onclick: () => recoveryDialog(draw) }),
          sc.recovery ? btn(t('recoveryRemove'), { cls: 'sm', onclick: async () => { if (await ask(t('confirmTitle'), t('recoveryRemoveAsk'), { ok: t('recoveryRemove') })) { await api('security', 'POST', { action: 'recovery-remove' }); draw(); } } }) : null),
        h('p', { class: 'help' }, t('recoveryHelp'))),
      sec(t('quickTitle'),
        sc.hello_ok ? [h('div', { class: 'kv' }, icon('fingerprint', 15), h('span', {}, t('helloName')), h('b', {}, sc.hello ? t('connOn') : t('connOff')), h('span', { class: 'grow' }),
          btn(sc.hello ? t('quickOff') : t('quickOn'), { cls: 'sm', onclick: () => sc.hello ? quickOff('hello', draw) : helloEnable(draw) })), h('p', { class: 'help' }, t('helloHelp'))] : null,
        h('div', { class: 'kv' }, icon('key', 15), h('span', {}, t('fidoName')), h('b', {}, sc.fido ? t('connOn') : t('connOff')), h('span', { class: 'grow' }),
          btn(sc.fido ? t('quickOff') : t('quickOn'), { cls: 'sm', onclick: () => sc.fido ? quickOff('fido', draw) : fidoEnable(draw) })),
        h('p', { class: 'help' }, t('fidoHelp'))),
      sec(t('tools'), h('div', { class: 'row-flex wrap' },
        h('a', { class: 'btn', href: 'https://lvdamaceno.github.io/ferrolho/#download', target: '_blank', rel: 'noopener noreferrer' }, icon('download', 15), t('getApps')))),
      h('div', { class: 'sponsor-box' }, icon('heart', 20), h('span', { class: 'grow' }, t('sponsorLine')), h('a', { class: 'btn sm sponsor', href: 'https://github.com/sponsors/lvdamaceno', target: '_blank', rel: 'noopener noreferrer' }, icon('heart', 14), t('sponsorBtn'))));
  };
  closeFn = modal({ title: t('settings'), wide: true, center: true, body, actions: (c) => [btn(t('close'), { onclick: c })] });
  await draw();
}

function keyFileDialog(enabled, done) {
  const pw = h('input', { class: 'input', type: 'password', placeholder: t('password'), autocomplete: 'off' });
  const cur = keyFilePicker(t('keyfileCurrent')), nw = keyFilePicker(t('keyfileChoose'));
  const err = h('div', { class: 'err' });
  const close = modal({ title: enabled ? t('keyfileDisable') : t('keyfileEnable'), center: true,
    body: h('div', {}, h('p', { class: 'help' }, enabled ? t('keyfileOffHelp') : t('keyfileOnHelp')),
      h('label', { class: 'field' }, h('span', {}, t('password')), pw),
      enabled ? cur.el : null,
      enabled ? null : h('div', {}, nw.el, h('div', { style: 'margin-top:8px' }, btn(t('keyfileGenerate'), { ic: 'sparkle', onclick: () => { const k = crypto.getRandomValues(new Uint8Array(64)); saveBlob(k, 'ferrolho.keyfile'); nw.b64 = b64(k); nw.el.querySelector('span').textContent = 'ferrolho.keyfile'; } }))), err),
    actions: (c) => [btn(t('cancel'), { onclick: c }), btn(t('confirm'), { cls: 'primary', onclick: async () => {
      try {
        if (!enabled && !nw.b64) throw new Error(t('keyfileNeed'));
        await withReauth(() => api('security', 'POST', { action: enabled ? 'keyfile-off' : 'keyfile-set', password: pw.value, keyfile: nw.b64 || undefined, current: cur.b64 || undefined }));
        c(); done(); toast(t('saved'));
      } catch (e) { err.textContent = e.message; }
    } })] });
  return close;
}

function recoveryDialog(done) {
  const out = h('div', {});
  const close = modal({ title: t('recoveryCreate'), wide: true, center: true, body: out, actions: (c) => [btn(t('close'), { onclick: () => { c(); done(); } })] });
  out.replaceChildren(h('p', { class: 'help' }, t('recoveryWarn')), btn(t('recoveryGenerate'), { cls: 'primary', ic: 'sparkle', onclick: async () => {
    try {
      const r = await withReauth(() => api('security', 'POST', { action: 'recovery-create' }));
      const nIn = h('input', { class: 'input', type: 'number', min: 2, max: 20, value: 5 }), kIn = h('input', { class: 'input', type: 'number', min: 2, max: 20, value: 3 });
      const shares = h('div', {});
      out.replaceChildren(h('div', { class: 'callout warn' }, t('recoveryOnce')), h('div', { class: 'recovery-key mono' }, r.key),
        h('div', { class: 'row-flex' }, btn(t('copy'), { ic: 'copy', onclick: () => copyText(r.key) }), btn(t('print'), { ic: 'download', onclick: () => saveBlob('FERROLHO — CHAVE DE RECUPERAÇÃO\n\n' + r.key + '\n\nGuarde em lugar seguro, longe do computador.\n', 'ferrolho-recuperacao.txt', 'text/plain') })),
        h('div', { class: 'sect' }, h('h4', {}, t('recoverySplit')), h('p', { class: 'help' }, t('recoverySplitHelp')),
          h('div', { class: 'form-grid2' }, h('label', { class: 'field' }, h('span', {}, t('recoveryN')), nIn), h('label', { class: 'field' }, h('span', {}, t('recoveryK')), kIn)),
          btn(t('recoverySplitDo'), { onclick: async () => {
            try { const s2 = await api('security', 'POST', { action: 'recovery-split', key: r.key, n: +nIn.value, k: +kIn.value });
              shares.replaceChildren(...s2.shares.map((x, i) => h('div', { class: 'kv' }, h('span', {}, '#' + (i + 1)), h('span', { class: 'v mono' }, x), iconBtn('copy', t('copy'), () => copyText(x))))); } catch (e) { toast(e.message, true); } } }), shares));
    } catch (e) { toast(e.message, true); }
  } }));
  return close;
}

async function openBackups() {
  const body = h('div', {});
  const close = modal({ title: t('backups'), wide: true, center: true, body, actions: (c) => [btn(t('close'), { onclick: c })] });
  const draw = async () => {
    const r = await api('backups');
    const keep = h('input', { class: 'input', type: 'number', min: 1, max: 365, value: r.settings.keep || 10 });
    const every = h('input', { class: 'input', type: 'number', min: 1, max: 8760, value: r.settings.interval_hours || 24 });
    const off = h('input', { type: 'checkbox' }); off.checked = !r.settings.disabled;
    const res = h('div', {});
    body.replaceChildren(h('p', { class: 'help' }, t('backupsHelp') + ' ' + r.dir),
      h('label', { class: 'chk-line' }, off, h('span', {}, t('backupAuto'))),
      h('div', { class: 'form-grid2' }, h('label', { class: 'field' }, h('span', {}, t('backupKeep')), keep), h('label', { class: 'field' }, h('span', {}, t('backupEvery')), every)),
      h('div', { class: 'row-flex' }, btn(t('save'), { cls: 'primary', onclick: async () => { try { await api('backups', 'POST', { action: 'settings', disabled: !off.checked, keep: +keep.value, interval_hours: +every.value }); toast(t('saved')); } catch (e) { toast(e.message, true); } } }),
        btn(t('backupNow'), { ic: 'download', onclick: async () => { try { await api('backups', 'POST', { action: 'now' }); toast(t('saved')); draw(); } catch (e) { toast(e.message, true); } } })),
      h('div', { class: 'sect' }, h('h4', {}, t('backupList')), r.files.length ? r.files.map((f) => h('div', { class: 'kv' }, h('span', { class: 'mono grow' }, f.name), h('span', { class: 'faint' }, ago(f.at)),
        btn(t('backupVerify'), { cls: 'sm', onclick: () => verifyBackup(f.name) }))) : h('p', { class: 'help' }, t('backupNone')), res));
  };
  await draw();
  return close;
}

async function verifyBackup(name) {
  let need;
  try { need = await api('backups', 'POST', { action: 'inspect', name }); } catch (e) { toast(e.message, true); return; }
  const pw = h('input', { class: 'input', type: 'password', placeholder: t('password'), autocomplete: 'off' });
  const rec = h('textarea', { class: 'textarea', placeholder: t('rhRec'), autocomplete: 'off', spellcheck: 'false', style: 'min-height:60px' });
  const kf = keyFilePicker();
  const mode = need.recovery ? h('select', { class: 'input' }, h('option', { value: 'pw' }, t('rhModePw')), h('option', { value: 'rec' }, t('rhModeRec'))) : null;
  const pwBox = h('div', {}, h('label', { class: 'field' }, h('span', {}, t('password')), pw), need.keyfile ? kf.el : null);
  const recBox = h('div', { hidden: true }, rec);
  if (mode) mode.addEventListener('change', () => { const r = mode.value === 'rec'; pwBox.hidden = r; recBox.hidden = !r; });
  const query = h('input', { class: 'input', placeholder: t('rhFind') });
  const err = h('div', { class: 'err' });
  const result = h('div', {});
  const clear = () => { pw.value = ''; rec.value = ''; };
  const run = async () => {
    err.textContent = ''; result.replaceChildren();
    const body = { action: 'rehearse', name, query: query.value.trim() };
    if (mode && mode.value === 'rec') body.recovery = rec.value.trim();
    else { body.password = pw.value; if (need.keyfile) body.keyfile = kf.b64 || undefined; }
    try {
      const r = await api('backups', 'POST', body);
      const list = r.searched ? (r.matches.length
        ? [h('p', { class: 'help' }, t('rhMatches', { n: r.matches_total })), h('div', { class: 'list flat' }, r.matches.map((m) => h('div', { class: 'svc' }, icon('key'),
          h('span', { class: 'nm grow' }, [m.project, m.env, m.name].filter(Boolean).join(' / '), h('span', { class: 'faint' }, ' · ' + m.kind))))),
        r.matches_total > r.matches.length ? h('p', { class: 'help' }, t('rhMore', { n: r.matches_total - r.matches.length })) : null]
        : [h('p', { class: 'help' }, t('rhNoMatch'))]) : [];
      result.replaceChildren(h('div', { class: 'callout info' }, icon('check', 15), ' ', t('rhSummary', { p: r.projects, e: r.envs, v: r.vars, s: r.secrets })), ...list, h('p', { class: 'help' }, t('rhClean')));
    } catch (e) { err.textContent = e.message; }
  };
  modal({ title: t('backupVerify') + ' · ' + name, center: true, wide: true,
    body: h('div', {}, h('p', { class: 'help' }, t('backupVerifyHelp')), mode ? h('label', { class: 'field' }, h('span', {}, t('rhMode')), mode) : null, pwBox, recBox,
      h('label', { class: 'field' }, query), err, result),
    actions: (c) => [btn(t('close'), { onclick: () => { clear(); c(); } }), btn(t('rhRun'), { cls: 'primary', onclick: run })] });
}

async function openTrash() {
  const body = h('div', {});
  modal({ title: t('trash'), wide: true, center: true, body, actions: (c) => [btn(t('close'), { onclick: c })] });
  const draw = async () => {
    const list = await api('trash');
    body.replaceChildren(h('p', { class: 'help' }, t('trashHelp')),
      ...(list.length ? [h('div', { class: 'list' }, list.map((x) => h('div', { class: 'svc' }, icon('trash'), h('span', { class: 'nm grow' }, [x.project, x.env, x.name].filter(Boolean).join(' / ') + ' · ' + x.kind), h('span', { class: 'faint' }, ago(x.deleted_at)),
        btn(t('restore'), { cls: 'sm', onclick: async () => { try { await api('trash', 'POST', { action: 'restore', id: x.id }); await refresh(); draw(); } catch (e) { toast(e.message, true); } } }),
        iconBtn('x', t('trashPurge'), async () => { try { await api('trash', 'POST', { action: 'purge', id: x.id }); draw(); } catch (e) { toast(e.message, true); } })))),
        h('div', { style: 'margin-top:10px' }, btn(t('trashEmpty'), { cls: 'danger', onclick: async () => { if (await ask(t('confirmTitle'), t('trashEmptyAsk'), { ok: t('trashEmpty') })) { await api('trash', 'POST', { action: 'empty' }); draw(); } } }))]
        : [h('p', { class: 'help' }, t('trashNone'))]));
  };
  await draw();
}

async function openHealth() {
  const body = h('div', {});
  modal({ title: t('health'), wide: true, center: true, body, actions: (c) => [btn(t('close'), { onclick: c })] });
  const goto = (r) => { S.sel = r.env ? { project: r.project, env: r.env } : { project: r.project, secrets: true }; S.detail = r.name; S.open.add(r.project); closeAllModals(); renderSidebar(); renderContent(); renderDetail(); };
  const group = (title, refs) => refs.length ? h('div', { class: 'sect' }, h('h4', {}, title + ' (' + refs.length + ')'), refs.map((r) => h('div', { class: 'svc pick', onclick: () => goto(r) }, icon('key'), h('span', { class: 'nm grow' }, [r.project, r.env, r.name].filter(Boolean).join(' / ')), r.detail ? h('span', { class: 'faint' }, r.detail) : null))) : null;
  const res = h('div', {});
  const draw = async () => {
    const r = await api('health');
    const bad = r.weak.length + r.reused.length + r.old.length + r.expiring.length;
    body.replaceChildren(...[h('p', { class: 'help' }, t('healthSummary', { n: r.total })),
      bad ? null : h('div', { class: 'callout info' }, t('healthOk')),
      group(t('healthWeak'), r.weak || []), ...(r.reused || []).map((g) => group(t('healthReused'), g)), group(t('healthOld'), (r.old || []).map((x) => ({ ...x, detail: x.detail + ' d' }))), group(t('healthExpiring'), r.expiring || []),
      h('div', { class: 'sect' }, h('h4', {}, t('healthBreach')), h('p', { class: 'help' }, t('healthBreachHelp')),
        btn(t('healthBreachRun'), { ic: 'refresh', onclick: async () => {
          res.replaceChildren(h('p', { class: 'help' }, '…'));
          try { const b = await api('health/breach', 'POST', {});
            const fd = b.found || [];
            res.replaceChildren(...[h('div', { class: fd.length ? 'callout danger' : 'callout info' }, t('healthBreachDone', { n: b.checked, f: fd.length })), group(t('healthBreachFound'), fd.map((x) => ({ ...x, detail: x.detail + '×' })))].filter(Boolean)); } catch (e) { res.replaceChildren(h('div', { class: 'callout danger' }, e.message)); } } }), res)].filter(Boolean));
  };
  await draw();
}

function openImportFrom() {
  const fmt = h('select', { class: 'input' }, [['auto', t('importAuto')], ['bitwarden-json', 'Bitwarden (JSON)'], ['csv', 'CSV (Bitwarden, 1Password, Chrome/Edge/Brave, LastPass, KeePass)']].map(([v, l]) => h('option', { value: v }, l)));
  const text = h('textarea', { class: 'textarea', placeholder: t('importPaste'), style: 'min-height:90px' });
  const file = h('input', { type: 'file', accept: '.json,.csv,.txt', style: 'display:none' });
  file.addEventListener('change', async () => { const f = file.files[0]; if (f) text.value = await readFile(f, true); });
  const proj = h('input', { class: 'input', value: S.home === 'passwords' ? PW : (lang === 'en' ? 'Imported' : 'Importados'), placeholder: t('importProject') });
  const cats = pwCats().map((c) => c.name);
  const cat = h('select', { class: 'input' }, h('option', { value: '' }, t('importNoCat')), ...cats.map((c) => h('option', { value: c }, c)));
  const catRow = h('label', { class: 'field' }, h('span', {}, t('importCat')), cat, h('span', { class: 'help' }, t('importCatHelp')));
  const sync = () => { catRow.style.display = proj.value.trim() === PW ? '' : 'none'; };
  proj.addEventListener('input', sync); sync();
  const err = h('div', { class: 'err' }), ok = h('div', { class: 'help' });
  modal({ title: t('importFrom'), wide: true, center: true,
    body: h('div', {}, h('div', { class: 'callout info' }, icon('lock', 15), ' ', t('importDest', { v: S.vault || '—' })), h('p', { class: 'help' }, t('importFromHelp')), h('label', { class: 'field' }, h('span', {}, t('importFormat')), fmt), h('div', { class: 'field' }, text, file, h('div', { style: 'margin-top:10px' }, btn(t('shFile'), { ic: 'upload', onclick: () => file.click() }))),
      h('label', { class: 'field' }, h('span', {}, t('importProject')), proj), catRow, err, ok),
    actions: (c) => [btn(t('close'), { onclick: c }), btn(t('importRun'), { cls: 'primary', onclick: async () => {
      err.textContent = ok.textContent = '';
      const payload = { format: fmt.value, text: text.value, project: proj.value.trim(), category: cat.value };
      const finish = async (mode) => {
        const r = await api('import-manager', 'POST', { ...payload, on_duplicate: mode });
        text.value = '';
        ok.replaceChildren(h('div', {}, t('importResult2', { f: r.found, n: r.new, u: r.updated, k: r.kept, s: r.skipped }) + ' ' + t('importDest', { v: S.vault || '—' })));
        await refresh();
      };
      try {
        const p = await api('import-manager', 'POST', { ...payload, dry_run: true });
        if (!p.conflicts) { await finish('keep'); return; }
        const mode = h('select', { class: 'input' }, [['keep', t('importModeKeep')], ['update', t('importModeUpdate')], ['skip', t('importModeSkip')]].map(([v, l]) => h('option', { value: v }, l)));
        ok.replaceChildren(h('div', {},
          h('div', { class: 'callout warn' }, t('importPreview', { f: p.found, n: p.new, i: p.identical, c: p.conflicts })),
          h('div', { class: 'list' }, p.list.map((c) => h('div', { class: 'svc' }, icon('lock', 15), h('span', { class: 'nm grow' }, c.existing), h('span', { class: 'faint' }, [c.site, c.user].filter(Boolean).join(' · '))))),
          p.conflicts > p.list.length ? h('p', { class: 'help' }, '…') : null,
          h('label', { class: 'field' }, h('span', {}, t('importConflictAsk', { c: p.conflicts })), mode),
          btn(t('importConfirm'), { cls: 'primary', onclick: async (ev) => { const b = ev.currentTarget; b.disabled = true; try { await finish(mode.value); } catch (e) { err.textContent = e.message; b.disabled = false; } } })));
      } catch (e) { err.textContent = e.message; }
    } })] });
}

// Forgot the password / lost key file: unlock with the recovery key (or shares).
function openRecoveryUnlock(onDone) {
  const key = h('input', { class: 'input mono', placeholder: 'FRK1-XXXXXX-…', autocomplete: 'off' });
  const shares = h('textarea', { class: 'textarea mono', placeholder: t('recoverySharesPh'), style: 'min-height:70px' });
  const pw = h('input', { class: 'input', type: 'password', placeholder: t('newPasswordPh'), autocomplete: 'off' });
  const err = h('div', { class: 'err' });
  modal({ title: t('recoveryUse'), center: true,
    body: h('div', {}, h('p', { class: 'help' }, t('recoveryUseHelp')), h('label', { class: 'field' }, h('span', {}, t('recoveryKey')), key), h('label', { class: 'field' }, h('span', {}, t('recoverySharesAlt')), shares),
      h('label', { class: 'field' }, h('span', {}, t('newPasswordPh')), pw), err),
    actions: (c) => [btn(t('cancel'), { onclick: c }), btn(t('confirm'), { cls: 'primary', onclick: async () => {
      try {
        let k = key.value.trim();
        const parts = shares.value.split(/\s+/).filter(Boolean);
        if (!k && parts.length) k = (await api('recovery/combine', 'POST', { shares: parts })).key;
        await api('unlock-recovery', 'POST', { key: k, new_password: pw.value }); c(); onDone();
      } catch (e) { err.textContent = e.message; }
    } })] });
}
const CLI_GUIDE = {"pt": {"cli": [{"id": "install", "title": "Instalar pelo terminal", "items": [{"t": "p", "x": "Escolha **um** jeito, o que você já usa. Todos instalam a linha de comando `ferrolho`; depois, `ferrolho ui` abre a interface no navegador. Os instaladores por script e o npm **conferem o SHA-256** do arquivo baixado antes de instalar."}, {"t": "table", "rows": [["Sistema", "Comando"], ["macOS · Linux", "`curl -fsSL https://lvdamaceno.github.io/ferrolho/install.sh | sh`"], ["Windows (PowerShell)", "`irm https://lvdamaceno.github.io/ferrolho/install.ps1 | iex`"], ["Homebrew", "`brew tap lvdamaceno/ferrolho https://github.com/lvdamaceno/ferrolho && brew trust lvdamaceno/ferrolho && brew install ferrolho`"], ["Homebrew (app do Mac)", "`brew install --cask lvdamaceno/ferrolho/ferrolho-app` (depois do `brew tap` acima): instala o app e também o comando `ferrolho` do terminal, num comando só. O app ainda não é assinado, então o macOS avisa na primeira abertura"], ["npm", "`npx ferrolho ui` (ou `npm install -g ferrolho`)"], ["Go", "`go install github.com/lvdamaceno/ferrolho/cmd/ferrolho@latest`"], ["Scoop (Windows)", "`scoop bucket add ferrolho https://github.com/lvdamaceno/ferrolho` + `scoop install ferrolho`"], ["Nix", "`nix run github:lvdamaceno/ferrolho -- ui`"]]}, {"t": "p", "x": "**Script (macOS · Linux):** instala em `~/.local/bin`. Se o terminal disser que `ferrolho` não foi encontrado, adicione a pasta ao PATH (o instalador mostra a linha certa). Para uma versão específica ou outra pasta, acrescente `-s -- --version v0.8.1 --prefix ~/bin` depois do `sh`."}, {"t": "p", "x": "**Windows:** instala em `%LOCALAPPDATA%\\Ferrolho` e coloca a pasta `cli` no PATH do usuário; abra um novo terminal depois. Também instala o app `Ferrolho.exe` (duplo clique)."}, {"t": "p", "x": "**Homebrew:** o `brew trust` é exigido pelo Homebrew atual para repositórios (taps) de terceiros; ele só autoriza este. **Go:** precisa do Go 1.26+ e não inclui o Touch ID. **npm:** baixa o programa na primeira execução e guarda em cache."}, {"t": "p", "x": "**Atualizar:** rode o mesmo comando de novo (script, `go install`) ou use o do gerenciador (`brew upgrade ferrolho` para o terminal e `brew upgrade --cask ferrolho-app` para o app do Mac, `scoop update ferrolho`). Para conferir a versão:"}, {"t": "code", "x": "ferrolho version"}, {"t": "tip", "x": "Quer o aplicativo de duplo clique? Baixe pela seção Baixar da página inicial. A linha de comando e o app usam o **mesmo cofre**."}]}, {"id": "start", "title": "Antes de começar", "items": [{"t": "p", "x": "O Ferrolho tem duas formas de uso que mexem no **mesmo cofre**: a interface (`ferrolho ui` ou o app) e a linha de comando (CLI). Tudo que você guarda numa aparece na outra."}, {"t": "p", "x": "**Abrir o terminal:** no Mac, o app *Terminal*; no Windows, o *PowerShell*; no Linux, o terminal da sua distribuição. Os comandos abaixo são digitados lá e confirmados com Enter. Se o `ferrolho` não for encontrado, rode-o pela pasta onde ele está (`./ferrolho` no Mac/Linux, `.\\ferrolho.exe` no Windows) ou veja *Usar de qualquer pasta* na instalação."}, {"t": "p", "x": "**A forma geral de um comando é:** `ferrolho COMANDO ARGUMENTOS`. Vários comandos usam um **ALVO**, que é `projeto/ambiente` (ex.: `meuapp/production`). Se você der só o projeto, o ambiente usado é `default`."}, {"t": "p", "x": "**Senha mestra:** é pedida no terminal a cada comando (ou o Touch ID, se ativado). O que você digita não aparece na tela, e isso é normal. Por segurança, não existe variável de ambiente com a senha."}, {"t": "p", "x": "**Outro cofre:** use `--vault CAMINHO` antes do comando, ou a variável `FERROLHO_VAULT`. O cofre padrão fica em `~/.ferrolho/vault.db`."}, {"t": "code", "x": "ferrolho --vault ~/trabalho.db ls"}]}, {"id": "first", "title": "Primeiros passos em 2 minutos", "items": [{"t": "p", "x": "1. Crie o cofre (só na primeira vez). Ele pede e confirma a senha mestra:"}, {"t": "code", "x": "ferrolho init"}, {"t": "p", "x": "2. Guarde sua primeira variável. Sem o valor no comando, o Ferrolho pergunta sem mostrar na tela:"}, {"t": "code", "x": "ferrolho set meuapp/production DATABASE_URL"}, {"t": "p", "x": "3. Leia de volta e liste:"}, {"t": "code", "x": "ferrolho get meuapp/production DATABASE_URL\nferrolho ls                      # projetos\nferrolho ls meuapp               # ambientes do projeto\nferrolho ls meuapp/production    # variáveis (valores ocultos)"}, {"t": "p", "x": "4. Prefere a interface? `ferrolho ui` abre no navegador (ou use o app de duplo clique)."}]}, {"id": "vars", "title": "Variáveis do dia a dia", "items": [{"t": "table", "rows": [["set ALVO CHAVE [VALOR]", "Grava ou atualiza. Sem VALOR pergunta oculto; com `-` lê da entrada padrão"], ["get ALVO CHAVE", "Imprime o valor"], ["ls [ALVO|PROJETO]", "Lista projetos, ambientes ou variáveis. `--show` mostra os valores; `--json` dá saída para scripts"], ["rm ALVO CHAVE", "Remove uma variável (vai para a lixeira)"], ["rmenv ALVO", "Remove um ambiente, ou o projeto inteiro se só PROJETO; pede confirmação"]]}, {"t": "code", "x": "ferrolho set loja/staging API_KEY            # pergunta o valor, sem mostrar\nferrolho ls loja/staging --show              # confere os valores\nferrolho rm loja/staging API_KEY"}, {"t": "tip", "x": "Evite escrever o valor direto no comando (`ferrolho set ALVO CHAVE segredo`): ele fica salvo no histórico do terminal. Omita o valor ou use `-` com a entrada padrão."}]}, {"id": "run", "title": "Usar as variáveis nos seus programas", "items": [{"t": "p", "x": "O **`run`** inicia um programa já com as variáveis do ambiente, **sem criar nenhum arquivo `.env` no disco**. É a forma mais segura de usar:"}, {"t": "code", "x": "ferrolho run meuapp/production -- npm start\nferrolho run meuapp/production -- python manage.py migrate"}, {"t": "p", "x": "Tudo depois do `--` é o comando a executar. Se você já tem um `.env`, importe-o uma vez e depois apague o arquivo:"}, {"t": "code", "x": "ferrolho import meuapp/production .env\nferrolho export meuapp/production > .env        # gera .env (cuidado: texto puro)\nferrolho export meuapp/production --json        # JSON, bom para scripts"}, {"t": "p", "x": "Em scripts, a entrada padrão evita expor o valor:"}, {"t": "code", "x": "echo \"$TOKEN\" | ferrolho set meuapp/production API_TOKEN -\nferrolho export meuapp/production --json | jq 'keys'"}, {"t": "tip", "x": "Os comandos precisam da senha mestra, então scripts totalmente automáticos (sem ninguém digitando) não são suportados de propósito: é isso que mantém o cofre seguro."}]}, {"id": "secrets", "title": "Segredos livres: tokens, chaves e notas", "items": [{"t": "p", "x": "Para o que não é \"variável de ambiente\" (chaves SSH, certificados, tokens, notas de várias linhas), use `secret`, que é por **projeto**:"}, {"t": "code", "x": "ferrolho secret set meuapp deploy-key - < ~/.ssh/id_ed25519   # lê de um arquivo\nferrolho secret get meuapp deploy-key\nferrolho secret ls meuapp\nferrolho secret rm meuapp deploy-key"}, {"t": "p", "x": "Para itens com campos (login, cartão…), anexos e código de 2 etapas, use a interface. No CLI, o código de 2 etapas sai com `ferrolho totp PROJETO NOME`."}]}, {"id": "gen", "title": "Gerar senhas e trocar a senha mestra", "items": [{"t": "code", "x": "ferrolho gen                 # senha forte de 24 caracteres\nferrolho gen 32 --no-symbols   # 32 caracteres só com letras e números\nferrolho passwd                # troca a senha mestra"}, {"t": "p", "x": "A nova senha mestra precisa ser forte (o Ferrolho recusa senhas fracas)."}]}, {"id": "hosting", "title": "Render e conectores de hospedagem", "items": [{"t": "p", "x": "Guarde o token da plataforma uma vez; ele fica **dentro do cofre**, criptografado:"}, {"t": "code", "x": "ferrolho render key \"Meu Workspace\"      # cola a API key do Render\nferrolho render import-all                 # traz todos os serviços (não altera o Render)\nferrolho render import-all --on-conflict update   # se a variável já existe com outro valor: keep (padrão) | update; num terminal, pergunta"}, {"t": "code", "x": "ferrolho connector list                  # Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io, GitHub Actions\nferrolho connector token vercel \"Minha conta\"\nferrolho connector services vercel\nferrolho connector link meuapp/production vercel meu-site"}, {"t": "p", "x": "Depois de ligar um ambiente a um serviço, o ciclo é sempre o mesmo: **compare**, **traga** ou **envie**:"}, {"t": "code", "x": "ferrolho render diff meuapp/production     # só nomes de chaves, nunca valores\nferrolho render pull meuapp/production     # Render → cofre\nferrolho render push meuapp/production     # cofre → Render (SUBSTITUI as variáveis do serviço)\nferrolho connector push meuapp/production  # só adiciona e altera, nunca apaga"}, {"t": "tip", "x": "Sempre rode `diff` antes de `push`. No Render o `push` substitui tudo o que existe lá; nos outros conectores só adiciona e altera."}]}, {"id": "share", "title": "Enviar e receber segredos com segurança", "items": [{"t": "p", "x": "Para pedir ou mandar um segredo sem expô-lo no WhatsApp ou e-mail, ele vai **criptografado dentro de um arquivo**, que só o destinatário consegue abrir:"}, {"t": "p", "x": "**Quem vai receber** mostra o próprio endereço e o envia (o endereço é público e pode ir por WhatsApp):"}, {"t": "code", "x": "ferrolho share address        # imprime algo como ferrolho1abc…"}, {"t": "p", "x": "**Quem vai enviar** cria o arquivo para aquele endereço (nem precisa de cofre) e manda o arquivo:"}, {"t": "code", "x": "ferrolho send --to ferrolho1abc… --name SENHA_BANCO --note \"para a Ana\" --out segredo.ferrolho"}, {"t": "p", "x": "**Quem recebeu** abre o arquivo e já guarda no cofre:"}, {"t": "code", "x": "ferrolho receive segredo.ferrolho meuapp --name SENHA_BANCO"}, {"t": "p", "x": "Antes de gravar, o `receive` mostra **o nome e o destino** e avisa que a **autoria não é verificada** (qualquer pessoa com o seu endereço público pode ter criado a mensagem). Em terminal ele pergunta se pode gravar; se já existir um item com o mesmo nome, pergunta se você quer **renomear**, **substituir** (o valor antigo vai para o histórico) ou **cancelar**. Em scripts, a colisão é um erro, a menos que você use `--name NOVO` ou `--overwrite`; `--yes` pula a pergunta."}, {"t": "p", "x": "A **observação** do remetente não aparece na saída do `receive` (pode ser sensível e a saída vai para histórico e logs); use `--show-note` para vê-la."}]}, {"id": "security", "title": "Segurança extra", "items": [{"t": "table", "rows": [["keyfile new ARQ | enable ARQ | disable", "Arquivo-chave: segundo fator além da senha. Depois use `--keyfile ARQ` (ou `FERROLHO_KEYFILE`) nos comandos"], ["recovery create | remove", "Chave de recuperação para imprimir e guardar fora do computador"], ["recovery split N K", "Divide a chave (pedida sem eco) em N partes; quaisquer K recuperam o cofre"], ["recover | recovery-combine", "Recupera o acesso (com a chave ou com K partes) e define nova senha"], ["touchid on|off|status", "Destravar com Touch ID (macOS)"], ["trash list|restore ID|purge ID|empty", "Lixeira: itens apagados ficam 30 dias"], ["health", "Senhas fracas, repetidas, antigas e prestes a vencer (sem mostrar valores)"], ["audit", "Histórico de ações (nunca grava valores)"]]}, {"t": "tip", "x": "Guarde a chave de recuperação longe do computador. Sem a senha, sem o arquivo-chave e sem a chave de recuperação, ninguém consegue abrir o cofre, nem nós."}]}, {"id": "backup", "title": "Backups e importação de outros gerenciadores", "items": [{"t": "code", "x": "ferrolho backup ~/Dropbox/cofre.bak          # cópia (já criptografada) para onde quiser\nferrolho backup now                         # backup em ~/.ferrolho/backups\nferrolho backup list\nferrolho backup verify ~/Dropbox/cofre.bak  # prova que abre com a senha\nferrolho backup rehearse ~/Dropbox/cofre.bak banco  # ensaia a recuperação: contagens e nomes que casam, sem restaurar nada"}, {"t": "code", "x": "ferrolho import-from bitwarden.json --project Importados\nferrolho import-from --format csv senhas.csv\nferrolho import-from senhas.csv --dry-run              # só mostra novos, iguais e conflitos\nferrolho import-from senhas.csv --on-duplicate update  # keep | skip | update; sem a opção, num terminal, ele pergunta"}, {"t": "p", "x": "Quando a mesma conta (site + usuário) já existe com **outra senha**, o Ferrolho pergunta se você quer atualizar, manter as duas ou pular. Ao atualizar, a senha antiga vai para o histórico do item."}, {"t": "tip", "x": "Depois de importar, apague o arquivo exportado: ele contém as senhas em texto puro."}]}, {"id": "lan", "title": "Usar no celular (rede local)", "items": [{"t": "p", "x": "Para abrir o cofre pelo navegador do celular, **sem instalar nada nele**, ligue o acesso pela rede local. Ele é opcional e fica **desligado por padrão**; só funciona com o celular no mesmo Wi-Fi e com o Ferrolho aberto no computador."}, {"t": "code", "x": "ferrolho ui --lan                 # mostra os endereços, a impressão digital do certificado e um código de 8 números\nferrolho lan devices               # aparelhos pareados\nferrolho lan revoke ID             # remove um aparelho (vale na hora)"}, {"t": "p", "x": "No celular: abra o endereço mostrado, instale o certificado do seu computador (uma vez) e digite o código (ou escaneie o QR da tela **Usar no celular** do app). Os aparelhos pareados continuam pareados nas próximas versões."}, {"t": "tip", "x": "Pelo celular o acesso é **restrito**: não exporta, não faz backup nem entrega do cofre, não mexe em conectores, extensão ou configurações de segurança. A senha mestra continua sendo pedida. Opcional: `--remote-host NOME.ts.net` libera o acesso pelo Tailscale (veja o README)."}]}, {"id": "trouble", "title": "Problemas comuns", "items": [{"t": "table", "rows": [["command not found: ferrolho", "O programa não está no PATH. Rode pela pasta dele (`./ferrolho`) ou copie para uma pasta do PATH"], ["senha incorreta", "Digite com calma (não aparece na tela). Muitas tentativas seguidas ativam uma espera"], ["pede arquivo-chave", "O cofre exige o segundo fator: `ferrolho --keyfile ARQ comando`"], ["cofre não encontrado", "Rode `ferrolho init`, ou aponte o cofre certo com `--vault`"], ["apaguei sem querer", "`ferrolho trash list` e `ferrolho trash restore ID` (30 dias)"]]}, {"t": "p", "x": "Para ver todos os comandos a qualquer momento: `ferrolho help`."}]}], "ui": [{"id": "u-first", "title": "Primeiro acesso: criar e abrir o cofre", "items": [{"t": "p", "x": "Ao abrir o Ferrolho pela primeira vez, você cria o cofre. A **senha mestra** protege tudo e **não pode ser recuperada** se for esquecida (a menos que você crie uma chave de recuperação, veja a seção 10). Prefira uma **frase longa**: o medidor mostra a força e o Ferrolho **recusa senhas fracas**."}, {"t": "img", "src": "setup", "alt": "Tela de criação do cofre"}, {"t": "p", "x": "Marque **Exigir arquivo-chave** se quiser um segundo fator: além da senha, o cofre só abre com um arquivo que o Ferrolho gera e baixa para você. Guarde esse arquivo em outro lugar."}, {"t": "p", "x": "Nas próximas vezes aparece a tela de entrada. Digite a senha (e escolha o arquivo-chave, se houver) ou use o **Touch ID** no Mac. Se você tiver mais de um cofre, escolha qual abrir no seletor. **Esqueci a senha** leva à recuperação por chave."}, {"t": "img", "src": "unlock", "alt": "Tela de entrada com arquivo-chave e Touch ID"}, {"t": "tip", "x": "O cofre **trava sozinho** após 10 minutos sem uso, e também quando a tela do Mac bloqueia ou o computador dorme."}]}, {"id": "u-home", "title": "Tela inicial: seus projetos em cards", "items": [{"t": "p", "x": "Cada **projeto** é um card, com a quantidade de ambientes, variáveis e segredos, e um selo verde quando há ambientes **conectados a uma hospedagem**. Os projetos que vêm do Render ou de conectores ficam agrupados por **workspace**."}, {"t": "img", "src": "home", "alt": "Tela inicial com projetos em cards"}, {"t": "p", "x": "No topo: **Novo projeto** cria um projeto vazio, e **Importar** traz os serviços de todos os conectores ativos (veja a seção 6). A barra superior, sempre visível, leva a **Conectores, Enviar, Auditoria, Gerador, Guia, Configurações** e **Travar**. A busca filtra os cards; para buscar dentro de tudo, use **⌘K**."}]}, {"id": "u-project", "title": "Dentro de um projeto", "items": [{"t": "p", "x": "Clique num card. Os **ambientes** (ou serviços) e **Segredos e notas** são **abas**; **Novo ambiente** fica à direita das abas. A trilha no topo (*Projetos › Workspace › Projeto*) volta ao início."}, {"t": "img", "src": "project", "alt": "Listagem de variáveis de um ambiente com painel de detalhes"}, {"t": "p", "x": "Cada linha mostra o **nome**, o **valor oculto** e quando foi alterado. O 👁 mostra ou oculta o valor, e o ícone de copiar copia (a área de transferência é limpa depois do tempo definido em Configurações). **Filtrar** procura pelo nome. **Nova variável** abre o editor, com o botão *Gerar* para criar um valor forte; valores de várias linhas são aceitos."}, {"t": "p", "x": "O menu **⋯** do ambiente tem: ligar a uma hospedagem, importar `.env`, exportar `.env` e excluir. Quando o ambiente está ligado a uma hospedagem, aparecem **Ver diferenças**, **Atualizar da hospedagem** e **Enviar à hospedagem**."}]}, {"id": "u-detail", "title": "Painel de detalhes e histórico", "items": [{"t": "p", "x": "Clicar numa linha abre o painel à direita: o valor (mostrar/copiar), o **tipo**, as datas e o número de versões. Depois de mostrar o valor aparece o **Histórico**, onde cada versão antiga pode ser vista, copiada ou **restaurada**. O ✏️ edita e a lixeira apaga (o item vai para a Lixeira por 30 dias)."}, {"t": "tip", "x": "Mostrar um valor sensível pode pedir a sua senha de novo, mesmo com o cofre aberto. É uma proteção contra quem se sentar ao computador desbloqueado."}]}, {"id": "u-secrets", "title": "Segredos e notas: tipos, etiquetas, 2 etapas e anexos", "items": [{"t": "p", "x": "Em **Segredos e notas** fica tudo que não é variável de ambiente. Cada item tem um **tipo**: Login, Cartão, Identidade, Chave SSH, Licença ou Nota segura. Cada tipo já traz campos prontos (usuário, URL, validade…), e você pode criar os seus, inclusive **campos ocultos**."}, {"t": "img", "src": "secrets", "alt": "Segredos com tipos, favoritos, etiquetas, campos e código de 2 etapas"}, {"t": "p", "x": "⭐ **Favoritos** ficam no topo da lista. **Etiquetas** (ex.: *finanças*, *infra*) ajudam a filtrar; o campo Filtrar também procura por etiqueta e tipo. Um **!** laranja avisa que o item pede troca ou está para vencer."}, {"t": "p", "x": "Para editar tudo isso, clique em **Detalhes** no painel:"}, {"t": "img", "src": "edit", "alt": "Editor de detalhes do item"}, {"t": "p", "x": "Aqui você escolhe o **tipo**, as **etiquetas**, marca como **favorito**, edita os **campos**, cola a chave do app autenticador em **TOTP** (o código de 6 dígitos aparece no painel, com contagem regressiva), define **Lembrar de trocar a cada N dias** e uma data de **expiração**. Os **anexos** (até 5 arquivos de 1 MiB por item) são adicionados no painel de detalhes."}]}, {"id": "u-pass", "title": "Senhas: contas, Wi-Fi, cartões e notas", "items": [{"t": "p", "x": "A aba **Senhas** (ao lado de *Projetos*, na tela inicial) guarda a sua vida digital, separada das variáveis de projetos. Ela tem quatro sub-abas: **Contas**, **Wi-Fi**, **Cartões** e **Notas e documentos**."}, {"t": "img", "src": "passwords", "alt": "Aba Senhas com categorias e ícones de marcas"}, {"t": "p", "x": "Em **Contas**, cada login aparece como um cartão dentro de uma **categoria** (E-mail, Redes sociais, Ferramentas internas, Bancos, Outros ou as que você criar em **Categorias**). O cartão mostra o ícone da marca (embutido no app: nada é baixado), o usuário e o site. Os botões do cartão **copiam a senha**, **copiam o código 2FA** (quando há), **abrem o site** e marcam como favorito. Clicar no cartão abre o painel de detalhes."}, {"t": "p", "x": "Um aviso no topo resume a **saúde das senhas** (fracas, repetidas e antigas) e abre o relatório completo."}, {"t": "img", "src": "pwdetail", "alt": "Detalhes de uma conta com código 2FA"}, {"t": "p", "x": "**Códigos de recuperação do 2FA:** ao revelar uma conta, a seção **Códigos de recuperação (2FA)** guarda a lista de códigos de uso único que o site entrega ao ativar o 2 etapas. Use **Importar códigos** (cole a lista, um por linha), veja quantos restam e clique em **Mostrar próximo código** para ver **um por vez**. Mostrar ou copiar **não consome** o código: só depois que o site aceitá-lo, clique em **Marcar como usado**. Os usados saem da próxima seleção e dá para **Desfazer** um engano. Os códigos ficam só no cofre cifrado e nunca aparecem na auditoria; ver um exige confirmar a senha de novo."}, {"t": "p", "x": "**Nova senha** pede nome, categoria, site, usuário e senha (há um gerador e um medidor de força)."}, {"t": "p", "x": "Em **Wi-Fi** você guarda o **nome da rede (SSID)**, o tipo de segurança e a senha. O botão de **QR Code** mostra um código que a câmera do celular lê para conectar. Ele é gerado no seu computador e não é salvo nem enviado."}, {"t": "img", "src": "wifi", "alt": "Redes Wi-Fi salvas"}, {"t": "p", "x": "**Cartões** guardam titular, validade, número e CVV. **Notas e documentos** guardam notas seguras, documentos, chaves SSH e licenças de software. Tudo é cifrado no mesmo cofre."}, {"t": "img", "src": "cards", "alt": "Cartões salvos"}, {"t": "tip", "x": "**Importar:** menu ≡ → *Importar de outro gerenciador*. Escolha o formato (Chrome/Edge/Brave, Bitwarden, 1Password, LastPass, KeePass), cole ou envie o arquivo e use **Senhas** como destino para tudo cair na aba Senhas, com a categoria que você escolher. Depois apague o arquivo exportado: ele tem as senhas em texto puro."}]}, {"id": "u-ext", "title": "Extensão do navegador (Chrome, Edge e Brave)", "items": [{"t": "p", "x": "A extensão preenche usuário e senha nos sites usando o Ferrolho que está aberto no seu computador. Por enquanto a instalação é **manual** (não está em loja de extensões)."}, {"t": "p", "x": "**Instalar:** baixe `ferrolho-extension.zip` na página de versões do Ferrolho e descompacte. Abra `chrome://extensions` (ou `edge://extensions`, `brave://extensions`), ligue o **Modo do desenvolvedor**, clique em **Carregar sem compactação** e escolha a pasta descompactada."}, {"t": "p", "x": "**Parear (uma vez):** no Ferrolho, menu ≡ → **Extensão do navegador** → **Gerar código de pareamento**. Clique no ícone do Ferrolho no navegador e digite o código (vale 2 minutos e funciona uma única vez)."}, {"t": "img", "src": "extension", "alt": "Pareamento da extensão no app"}, {"t": "p", "x": "**Vários navegadores:** cada um que você pareia aparece na lista com o nome do navegador (repetidos ganham «(2)»), o tipo, a data do pareamento e o **último uso** (ou «ainda sem uso»). Use **Renomear** para reconhecê-los (por exemplo, «Chrome do trabalho») e **Remover** para revogar só aquele navegador: ele deixa de ser aceito e os outros continuam funcionando."}, {"t": "p", "x": "**Usar:** abra a página de login, clique no ícone e em **Preencher**. O botão **2FA** preenche o código de 2 etapas (ou o copia). Para **salvar um login novo**, digite no site, abra a extensão e clique em **Salvar login desta página**; se o mesmo usuário já existir com outra senha, ela pergunta antes de atualizar. O app precisa estar aberto e o cofre destravado."}, {"t": "p", "x": "**Trocou a senha no site?** Antes de enviar o formulário de troca, abra a extensão e clique em **Atualizar senha depois de trocar no site**. Ela lê os campos de senha da página (atual, nova e confirmação); se não der para ter certeza de qual é a nova, pede que você escolha o campo antes de salvar. Depois você **escolhe a conta** do site que será atualizada (as outras não mudam) e confirma. Se a senha atual digitada no site não for a guardada naquela conta, a extensão avisa e só atualiza se você insistir."}, {"t": "tip", "x": "**Como ela protege você:** só conversa com o app em `127.0.0.1` (sem internet nem servidores); o pareamento usa código de uso único e o app guarda só o hash do token; a senha só é entregue se o endereço da aba for o mesmo salvo no item (sites parecidos são recusados, `http` só em `localhost`, nada em iframes); cada uso aparece na Auditoria. Você remove extensões pareadas no mesmo menu."}]}, {"id": "u-phone", "title": "Usar no celular", "items": [{"t": "p", "x": "Abra o Ferrolho pelo **navegador do celular** (Safari ou Chrome), com o celular no mesmo Wi-Fi do computador. **Não há nada para instalar** no celular: o cofre continua no computador, que precisa ficar ligado com o Ferrolho aberto."}, {"t": "p", "x": "**Ligar:** menu ≡ → **Usar no celular** → **Ligar acesso pelo celular** (pede a senha de novo). A tela mostra o endereço (com um QR para abri-lo sem digitar), a impressão digital do certificado e o botão **Gerar QR de pareamento**."}, {"t": "p", "x": "**No celular, uma vez só:** escaneie o QR do endereço, instale o certificado (no iPhone o botão **Instalar certificado** baixa um perfil; depois ligue a confiança em *Ajustes → Geral → Sobre → Ajustes de Confiança de Certificado*) e escaneie o **QR de pareamento** (ou digite o código). Dê um nome ao aparelho e entre com a senha mestra."}, {"t": "p", "x": "**Depois:** use *Adicionar à tela de início* para ter o ícone do Ferrolho (com um selo de telefone) no celular. Aparelhos pareados e o certificado ficam guardados ao lado do cofre e valem nas próximas versões; remova um aparelho na mesma tela."}, {"t": "tip", "x": "Pelo celular o acesso é **restrito**: ele não exporta, não faz backup e não mexe em conectores, extensão ou segurança. Use só em Wi-Fi que você controla. Se você trocar de Wi-Fi, o acesso se refaz sozinho; o endereço pelo nome (`.local`) continua valendo, e o pelo IP pode precisar de um certificado novo se ainda não houver aparelhos pareados."}]}, {"id": "u-egress", "title": "O que pode sair deste computador", "items": [{"t": "p", "x": "Menu ≡ → **O que pode sair deste computador?** mostra, **sem internet**, para onde o Ferrolho pode falar e o que cada destino recebe: a **extensão**, o **celular** e o **acesso remoto** ficam na sua máquina ou na sua rede; já os **conectores** ligados (Render, Vercel e outros), a **verificação de senhas vazadas** e a **checagem de atualização** contatam serviços externos, e só quando você clica."}, {"t": "p", "x": "A tela também lista as **operações externas já feitas**: serviço, ação, horário, quem iniciou e se deu certo. Esse registro fica **dentro do cofre cifrado** (as 500 mais recentes) e guarda só esses campos: nunca senhas, tokens, valores ou endereços completos. Pedidos recusados antes de sair não entram. Pelo celular essa tela não existe."}]}, {"id": "u-updates", "title": "Novidades, histórico e atualização", "items": [{"t": "p", "x": "Na **primeira abertura de cada versão** o Ferrolho mostra um resumo do que mudou. O **Histórico de versões** (menu ≡) lista as mudanças de todas as versões, da mais recente para a mais antiga, com a data de lançamento."}, {"t": "p", "x": "A etiqueta de versão na barra do topo (`v0.6.0`) verifica se há versão nova **só quando você clica** (é a única conexão que o app faz por conta própria, e só ao seu pedido). Se houver, ela vira **Atualizar para vX**: clicar baixa o pacote do seu sistema para a pasta Downloads, confere o hash SHA-256 com o da versão publicada e mostra o arquivo. A instalação é sua: o app não se substitui sozinho."}]}, {"id": "u-conn", "title": "Conectores de hospedagem e importação", "items": [{"t": "p", "x": "Em **Conectores** você escolhe quais plataformas o Ferrolho pode acessar: Render, Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io e GitHub Actions. Um conector **desligado nunca conecta**. Para ligar um, abra o card, crie o token na plataforma (o botão leva até lá) e cole no Ferrolho; o token fica **dentro do cofre**, criptografado."}, {"t": "img", "src": "conn", "alt": "Tela de conectores"}, {"t": "p", "x": "Com a conta adicionada, você **lista os serviços** e **importa tudo** (menos Fly.io e GitHub Actions, que só aceitam envio). Para ligar um ambiente a um serviço, use o menu **⋯** do ambiente. Depois é sempre o mesmo ciclo: **Ver diferenças** (só nomes de chaves), **Atualizar** (traz para o cofre) e **Enviar** (leva ao serviço; nos conectores novos só adiciona e altera, no Render substitui tudo)."}, {"t": "p", "x": "O botão **Importar** da tela inicial faz a importação de uma vez em todos os conectores ativos:"}, {"t": "img", "src": "import", "alt": "Importar dos conectores ativos"}, {"t": "p", "x": "Há também a importação de **outros gerenciadores** (Bitwarden, 1Password, Chrome/Edge/Brave, LastPass, KeePass) em **Configurações → Importar de outro gerenciador**: escolha o formato (ou deixe detectar), cole ou escolha o arquivo e informe o projeto para itens sem pasta. Duplicados são ignorados. Apague o arquivo exportado depois: ele tem senhas em texto puro."}]}, {"id": "u-share", "title": "Enviar e receber segredos com segurança", "items": [{"t": "p", "x": "Para trocar um segredo sem expô-lo no WhatsApp ou e-mail, abra **Troca segura** na barra superior. É uma página com o seu endereço no topo, **Enviar** à esquerda e **Receber** à direita. O segredo viaja **criptografado dentro de um arquivo** que só o destinatário consegue abrir."}, {"t": "img", "src": "share", "alt": "Enviar e receber segredos"}, {"t": "p", "x": "**Para receber:** copie o seu **endereço** (`ferrolho1…`, pode ir por WhatsApp) e mande a quem vai enviar. Quando chegar o arquivo, cole o conteúdo (ou escolha o arquivo), informe o projeto e clique em **Conferir e receber**: o Ferrolho mostra o nome e o destino antes de gravar."}, {"t": "p", "x": "**Para enviar:** cole o endereço do destinatário, dê um nome e o valor, e baixe ou copie o arquivo criptografado. Não precisa nem de cofre para enviar, e é possível acrescentar uma nota."}, {"t": "p", "x": "**Enviar uma senha nova:** marque **Gerar uma senha nova para enviar**, escolha o tamanho e os símbolos e clique em Criptografar. A senha é criada e cifrada no app: **não aparece na tela nem passa pela área de transferência**. Se quiser ficar com uma cópia, marque **Guardar também uma cópia no meu cofre** e escolha o projeto; sem essa escolha, nenhum item local é criado."}, {"t": "p", "x": "**Conferir a página de troca por conta própria:** a página hospedada traz a política de segurança e os hashes dos scripts no mesmo HTML que eles protegem. Para uma verificação independente, baixe na página de versões o pacote **`ferrolho-troca-segura.zip`** e confira a procedência dele com o GitHub CLI: `gh attestation verify ferrolho-troca-segura.zip --repo lvdamaceno/ferrolho --signer-workflow lvdamaceno/ferrolho/.github/workflows/share-bundle.yml`. Esse atestado (Sigstore) prova que o arquivo saiu do workflow do projeto, sem nenhuma chave privada guardada por alguém. Depois abra o `share.html` direto do disco, **sem rede**. Mudar qualquer byte do zip invalida a verificação. O passo a passo está no `LEIA-ME.txt` dentro do pacote."}, {"t": "p", "x": "**Sua chave privada na página de troca:** depois de **Gerar endereço**, a chave secreta fica oculta até você clicar em **Mostrar chave**. O caminho padrão para guardá-la é o **backup protegido por senha** (Argon2id com 64 MiB de memória, o que encarece o chute de senhas offline com GPU, mais XChaCha20-Poly1305; a senha não é guardada em lugar nenhum, então mantenha-a separada do arquivo). Use **Gerar senha forte** (24 caracteres aleatórios) e guarde no seu gerenciador de senhas antes de baixar; a senha digitada é classificada como fraca, razoável ou forte. Restaure no bloco **Receber**, em *Restaurar a chave de um backup protegido*, e confira a impressão digital que ele mostra. A **exportação em texto puro** continua disponível, atrás de um aviso: quem tiver essa chave abre todas as mensagens enviadas ao endereço, passadas e futuras. As chaves que você já tem continuam funcionando."}, {"t": "p", "x": "**Na página de troca, o segredo recebido fica oculto:** ao abrir, só aparecem o nome e a data; o valor e a observação do remetente só aparecem quando você clica em **Mostrar** (e somem com **Ocultar** ou **Limpar**). **Copiar** copia o valor sem exibi-lo."}]}, {"id": "u-health", "title": "Saúde do cofre e lembretes", "items": [{"t": "p", "x": "Em **Configurações → Saúde do cofre** o Ferrolho lista, **sem mostrar valores**, as senhas **fracas**, as **repetidas** em vários itens, as **antigas** (sem troca há muito tempo) e os itens **expirando**. Clicar num item leva até ele."}, {"t": "img", "src": "health", "alt": "Relatório de saúde do cofre"}, {"t": "p", "x": "**Verificar vazamentos** consulta o serviço Have I Been Pwned. Só os 5 primeiros caracteres do hash de cada senha saem do computador, e a verificação só roda quando você clica. Ela testa os itens do tipo **Login**."}]}, {"id": "u-trash", "title": "Lixeira e backups", "items": [{"t": "p", "x": "Tudo que você apaga vai para a **Lixeira** e fica 30 dias. Em **Configurações → Lixeira** dá para **restaurar**, apagar definitivamente ou esvaziar."}, {"t": "img", "src": "trash", "alt": "Lixeira"}, {"t": "p", "x": "Os **backups automáticos** são cópias criptografadas do cofre, em `~/.ferrolho/backups`, com rotação (por padrão a cada 24 h, mantendo as 10 últimas; ajustável). **Fazer backup agora** cria um na hora e **Ensaiar recuperação** abre uma cópia do backup só na memória, com as credenciais que ele exige (senha, arquivo-chave ou **chave de recuperação**), e mostra quantos projetos, ambientes, variáveis e itens ele tem. Você pode **procurar um item conhecido** para confirmar que os dados esperados estão lá, sem ver valores. Nada é gravado: o backup e o cofre ativo ficam intactos."}, {"t": "img", "src": "backups", "alt": "Backups"}]}, {"id": "u-settings", "title": "Configurações, segurança e vários cofres", "items": [{"t": "img", "src": "settings", "alt": "Tela de configurações"}, {"t": "p", "x": "**Aparência:** tema (automático, claro, escuro) e idioma (português/inglês). **Área de transferência:** após quantos segundos limpar o que você copiou (10, 30, 60 ou nunca)."}, {"t": "p", "x": "**Cofres:** alterne entre cofres (arquivos `.db` em `~/.ferrolho/`) ou crie um novo informando o nome."}, {"t": "p", "x": "**Segurança:** ative ou desative o **arquivo-chave** (segundo fator) e gerencie a **chave de recuperação**: uma chave longa (`FRK1-…`) mostrada **uma única vez** para você imprimir e guardar longe do computador. Se perder a senha ou o arquivo-chave, ela reabre o cofre (*Esqueci a senha* na tela de entrada). Ela também pode ser **dividida entre pessoas de confiança**: de N partes, quaisquer K recuperam o cofre."}, {"t": "p", "x": "**Entrar sem digitar a senha** (Configurações → Segurança): no **Windows**, ative o **Windows Hello** (digital, rosto ou PIN): você digita a senha mestra uma vez e o Ferrolho a guarda protegida pelo Windows. Em qualquer sistema, você pode usar uma **chave de segurança ou passkey FIDO2** (como a YubiKey 5) no Chrome, Edge ou Brave: a senha fica cifrada com um segredo que só a chave gera, e o navegador exige abrir o Ferrolho em `http://localhost`. No Mac existe o **Touch ID** (`ferrolho touchid on`). A senha mestra continua sempre funcionando, e se você trocar a senha é preciso ativar de novo."}, {"t": "p", "x": "**Entregar cofre** (menu ≡): cria uma cópia separada com uma senha nova, para entregar a outra pessoa (por exemplo, ao sair da empresa). Você pode entregar o **cofre inteiro**, **só um projeto** ou **só as senhas de uma categoria**; ao escolher uma parte, o resto do cofre, a lixeira, a auditoria e os conectores não saem."}, {"t": "img", "src": "handover", "alt": "Entregar cofre"}, {"t": "tip", "x": "Sem a senha, sem o arquivo-chave e sem a chave de recuperação, ninguém abre o cofre, nem nós. Guarde pelo menos uma das alternativas com cuidado."}]}, {"id": "u-tools", "title": "Busca global, gerador e auditoria", "items": [{"t": "p", "x": "**⌘K** (Mac) ou **Ctrl+K** abre a busca global: projetos, ambientes e nomes de variáveis. As setas navegam e Enter abre."}, {"t": "img", "src": "palette", "alt": "Busca global"}, {"t": "p", "x": "O **Gerador** cria senhas fortes (tamanho de 8 a 64, com ou sem símbolos) e copia com um clique."}, {"t": "img", "src": "generator", "alt": "Gerador de senhas"}, {"t": "p", "x": "A **Auditoria** mostra quem fez o quê e quando: leituras, alterações, importações e envios. **Nunca grava os valores.**"}, {"t": "img", "src": "audit", "alt": "Auditoria"}]}]}, "en": {"cli": [{"id": "install", "title": "Install from the terminal", "items": [{"t": "p", "x": "Pick **one** way, the one you already use. All of them install the `ferrolho` command line; then `ferrolho ui` opens the interface in your browser. The script installers and npm **verify the SHA-256** of the downloaded file before installing."}, {"t": "table", "rows": [["System", "Command"], ["macOS · Linux", "`curl -fsSL https://lvdamaceno.github.io/ferrolho/install.sh | sh`"], ["Windows (PowerShell)", "`irm https://lvdamaceno.github.io/ferrolho/install.ps1 | iex`"], ["Homebrew", "`brew tap lvdamaceno/ferrolho https://github.com/lvdamaceno/ferrolho && brew trust lvdamaceno/ferrolho && brew install ferrolho`"], ["Homebrew (Mac app)", "`brew install --cask lvdamaceno/ferrolho/ferrolho-app` (after the `brew tap` above): installs the app and also the `ferrolho` terminal command, in one command. The app is not signed yet, so macOS warns on first open"], ["npm", "`npx ferrolho ui` (or `npm install -g ferrolho`)"], ["Go", "`go install github.com/lvdamaceno/ferrolho/cmd/ferrolho@latest`"], ["Scoop (Windows)", "`scoop bucket add ferrolho https://github.com/lvdamaceno/ferrolho` + `scoop install ferrolho`"], ["Nix", "`nix run github:lvdamaceno/ferrolho -- ui`"]]}, {"t": "p", "x": "**Script (macOS · Linux):** installs to `~/.local/bin`. If the terminal says `ferrolho` was not found, add that folder to your PATH (the installer prints the right line). For a specific version or another folder, append `-s -- --version v0.8.1 --prefix ~/bin` after `sh`."}, {"t": "p", "x": "**Windows:** installs to `%LOCALAPPDATA%\\Ferrolho` and adds the `cli` folder to the user PATH; open a new terminal afterwards. It also installs the `Ferrolho.exe` app (double-click)."}, {"t": "p", "x": "**Homebrew:** `brew trust` is required by current Homebrew for third-party repositories (taps); it only authorizes this one. **Go:** needs Go 1.26+ and does not include Touch ID. **npm:** downloads the program on first run and caches it."}, {"t": "p", "x": "**Updating:** run the same command again (script, `go install`) or use your manager (`brew upgrade ferrolho` for the terminal and `brew upgrade --cask ferrolho-app` for the Mac app, `scoop update ferrolho`). To check the version:"}, {"t": "code", "x": "ferrolho version"}, {"t": "tip", "x": "Want the double-click app? Download it from the Download section of the home page. The command line and the app use the **same vault**."}]}, {"id": "start", "title": "Before you start", "items": [{"t": "p", "x": "Ferrolho has two ways to use the **same vault**: the interface (`ferrolho ui` or the app) and the command line (CLI). Whatever you save in one shows up in the other."}, {"t": "p", "x": "**Opening a terminal:** on a Mac, the *Terminal* app; on Windows, *PowerShell*; on Linux, your distribution's terminal. You type the commands below there and press Enter. If `ferrolho` is not found, run it from the folder where it lives (`./ferrolho` on Mac/Linux, `.\\ferrolho.exe` on Windows) or see *Use it from anywhere* under installation."}, {"t": "p", "x": "**A command always looks like:** `ferrolho COMMAND ARGUMENTS`. Many commands take a **TARGET**, which is `project/environment` (e.g. `myapp/production`). If you give only the project, the environment is `default`."}, {"t": "p", "x": "**Master password:** asked in the terminal on every command (or Touch ID, if enabled). What you type does not appear on screen, which is normal. For safety there is no environment variable holding the password."}, {"t": "p", "x": "**A different vault:** put `--vault PATH` before the command, or set `FERROLHO_VAULT`. The default vault is `~/.ferrolho/vault.db`."}, {"t": "code", "x": "ferrolho --vault ~/work.db ls"}]}, {"id": "first", "title": "First steps in 2 minutes", "items": [{"t": "p", "x": "1. Create the vault (first time only). It asks for and confirms the master password:"}, {"t": "code", "x": "ferrolho init"}, {"t": "p", "x": "2. Store your first variable. With no value in the command, Ferrolho asks for it without echoing:"}, {"t": "code", "x": "ferrolho set myapp/production DATABASE_URL"}, {"t": "p", "x": "3. Read it back and list things:"}, {"t": "code", "x": "ferrolho get myapp/production DATABASE_URL\nferrolho ls                      # projects\nferrolho ls myapp                # environments of the project\nferrolho ls myapp/production     # variables (values hidden)"}, {"t": "p", "x": "4. Prefer the interface? `ferrolho ui` opens it in the browser (or use the double-click app)."}]}, {"id": "vars", "title": "Everyday variables", "items": [{"t": "table", "rows": [["set TARGET KEY [VALUE]", "Create or update. Without VALUE it asks hidden; `-` reads from standard input"], ["get TARGET KEY", "Print the value"], ["ls [TARGET|PROJECT]", "List projects, environments or variables. `--show` reveals values; `--json` is for scripts"], ["rm TARGET KEY", "Remove a variable (goes to the trash)"], ["rmenv TARGET", "Remove an environment, or the whole project if only PROJECT; asks to confirm"]]}, {"t": "code", "x": "ferrolho set shop/staging API_KEY            # asks for the value, hidden\nferrolho ls shop/staging --show              # check the values\nferrolho rm shop/staging API_KEY"}, {"t": "tip", "x": "Avoid typing the value in the command (`ferrolho set TARGET KEY secret`): it is kept in your terminal history. Omit the value or use `-` with standard input."}]}, {"id": "run", "title": "Using the variables in your programs", "items": [{"t": "p", "x": "**`run`** starts a program already carrying the environment's variables, **without writing any `.env` file to disk**. It is the safest way to use them:"}, {"t": "code", "x": "ferrolho run myapp/production -- npm start\nferrolho run myapp/production -- python manage.py migrate"}, {"t": "p", "x": "Everything after `--` is the command to run. If you already have a `.env`, import it once and then delete the file:"}, {"t": "code", "x": "ferrolho import myapp/production .env\nferrolho export myapp/production > .env        # writes .env (careful: plain text)\nferrolho export myapp/production --json        # JSON, good for scripts"}, {"t": "p", "x": "In scripts, standard input avoids exposing the value:"}, {"t": "code", "x": "echo \"$TOKEN\" | ferrolho set myapp/production API_TOKEN -\nferrolho export myapp/production --json | jq 'keys'"}, {"t": "tip", "x": "Commands need the master password, so fully unattended scripts (nobody typing) are intentionally unsupported: that is what keeps the vault safe."}]}, {"id": "secrets", "title": "Free-form secrets: tokens, keys and notes", "items": [{"t": "p", "x": "For things that are not \"environment variables\" (SSH keys, certificates, tokens, multi-line notes) use `secret`, which is per **project**:"}, {"t": "code", "x": "ferrolho secret set myapp deploy-key - < ~/.ssh/id_ed25519   # read from a file\nferrolho secret get myapp deploy-key\nferrolho secret ls myapp\nferrolho secret rm myapp deploy-key"}, {"t": "p", "x": "For items with fields (login, card…), attachments and 2-step codes use the interface. On the CLI, the 2-step code comes from `ferrolho totp PROJECT NAME`."}]}, {"id": "gen", "title": "Generating passwords and changing the master password", "items": [{"t": "code", "x": "ferrolho gen                 # strong 24-character password\nferrolho gen 32 --no-symbols   # 32 characters, letters and digits only\nferrolho passwd                # change the master password"}, {"t": "p", "x": "The new master password must be strong (Ferrolho refuses weak ones)."}]}, {"id": "hosting", "title": "Render and hosting connectors", "items": [{"t": "p", "x": "Store the platform token once; it lives **inside the vault**, encrypted:"}, {"t": "code", "x": "ferrolho render key \"My Workspace\"       # paste the Render API key\nferrolho render import-all                 # bring in every service (does not change Render)\nferrolho render import-all --on-conflict update   # if a variable already exists with another value: keep (default) | update; in a terminal, it asks"}, {"t": "code", "x": "ferrolho connector list                  # Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io, GitHub Actions\nferrolho connector token vercel \"My account\"\nferrolho connector services vercel\nferrolho connector link myapp/production vercel my-site"}, {"t": "p", "x": "Once an environment is linked to a service the cycle is always the same: **compare**, **pull** or **push**:"}, {"t": "code", "x": "ferrolho render diff myapp/production     # key names only, never values\nferrolho render pull myapp/production     # Render → vault\nferrolho render push myapp/production     # vault → Render (REPLACES the service's variables)\nferrolho connector push myapp/production  # only adds and changes, never deletes"}, {"t": "tip", "x": "Always run `diff` before `push`. On Render `push` replaces everything there; other connectors only add and change."}]}, {"id": "share", "title": "Sending and receiving secrets safely", "items": [{"t": "p", "x": "To ask for or send a secret without exposing it on WhatsApp or email, it travels **encrypted inside a file** that only the recipient can open:"}, {"t": "p", "x": "**The recipient** shows their own address and sends it (the address is public and can go over WhatsApp):"}, {"t": "code", "x": "ferrolho share address        # prints something like ferrolho1abc…"}, {"t": "p", "x": "**The sender** creates the file for that address (no vault needed) and sends the file:"}, {"t": "code", "x": "ferrolho send --to ferrolho1abc… --name BANK_PASSWORD --note \"for Ana\" --out secret.ferrolho"}, {"t": "p", "x": "**The recipient** opens the file and stores it in the vault:"}, {"t": "code", "x": "ferrolho receive secret.ferrolho myapp --name BANK_PASSWORD"}, {"t": "p", "x": "Before saving, `receive` shows the **name and destination** and warns that the **author is not verified** (anyone with your public address may have created the message). In a terminal it asks before saving; if an item with the same name already exists, it asks whether to **rename**, **replace** (the old value goes to its history) or **cancel**. In scripts a collision is an error unless you pass `--name NEW` or `--overwrite`; `--yes` skips the question."}, {"t": "p", "x": "The sender's **note** is not printed by `receive` (it may be sensitive and the output goes to history and logs); use `--show-note` to see it."}]}, {"id": "security", "title": "Extra security", "items": [{"t": "table", "rows": [["keyfile new FILE | enable FILE | disable", "Key file: a second factor besides the password. Afterwards use `--keyfile FILE` (or `FERROLHO_KEYFILE`) on commands"], ["recovery create | remove", "Recovery key to print and keep away from the computer"], ["recovery split N K", "Split the key (asked without echo) into N shares; any K recover the vault"], ["recover | recovery-combine", "Regain access (with the key or K shares) and set a new password"], ["touchid on|off|status", "Unlock with Touch ID (macOS)"], ["trash list|restore ID|purge ID|empty", "Trash: deleted items stay 30 days"], ["health", "Weak, reused, old and expiring passwords (values never shown)"], ["audit", "Action history (never records values)"]]}, {"t": "tip", "x": "Keep the recovery key away from the computer. Without the password, the key file and the recovery key, nobody can open the vault, not even us."}]}, {"id": "backup", "title": "Backups and importing from other managers", "items": [{"t": "code", "x": "ferrolho backup ~/Dropbox/vault.bak          # copy (already encrypted) wherever you like\nferrolho backup now                         # backup into ~/.ferrolho/backups\nferrolho backup list\nferrolho backup verify ~/Dropbox/vault.bak  # proves it opens with the password\nferrolho backup rehearse ~/Dropbox/vault.bak bank  # rehearses recovery: counts and matching names, restores nothing"}, {"t": "code", "x": "ferrolho import-from bitwarden.json --project Imported\nferrolho import-from --format csv passwords.csv\nferrolho import-from passwords.csv --dry-run              # only shows new, identical and conflicting items\nferrolho import-from passwords.csv --on-duplicate update  # keep | skip | update; without it, in a terminal, it asks"}, {"t": "p", "x": "When the same account (site + user) already exists with a **different password**, Ferrolho asks whether to update, keep both or skip. Updating moves the old password to the item history."}, {"t": "tip", "x": "After importing, delete the exported file: it holds the passwords in plain text."}]}, {"id": "lan", "title": "Use it on your phone (local network)", "items": [{"t": "p", "x": "To open the vault in your phone browser, **with nothing to install on it**, turn on local-network access. It is optional and **off by default**; it only works with the phone on the same Wi-Fi and Ferrolho open on the computer."}, {"t": "code", "x": "ferrolho ui --lan                 # shows the addresses, the certificate fingerprint and an 8-digit code\nferrolho lan devices               # paired devices\nferrolho lan revoke ID             # remove a device (effective immediately)"}, {"t": "p", "x": "On the phone: open the address shown, install your computer's certificate (once) and type the code (or scan the QR in the app's **Use on your phone** screen). Paired devices stay paired across versions."}, {"t": "tip", "x": "On the phone access is **restricted**: no export, no backups or vault hand-over, no connectors, extension or security settings. The master password is still asked. Optional: `--remote-host NAME.ts.net` enables access through Tailscale (see the README)."}]}, {"id": "trouble", "title": "Common problems", "items": [{"t": "table", "rows": [["command not found: ferrolho", "The program is not on your PATH. Run it from its folder (`./ferrolho`) or copy it to a PATH folder"], ["wrong password", "Type slowly (nothing shows on screen). Many attempts in a row trigger a wait"], ["asks for a key file", "The vault requires the second factor: `ferrolho --keyfile FILE command`"], ["vault not found", "Run `ferrolho init`, or point to the right vault with `--vault`"], ["I deleted by mistake", "`ferrolho trash list` then `ferrolho trash restore ID` (30 days)"]]}, {"t": "p", "x": "To see every command at any time: `ferrolho help`."}]}], "ui": [{"id": "u-first", "title": "First access: creating and opening the vault", "items": [{"t": "p", "x": "The first time you open Ferrolho you create the vault. The **master password** protects everything and **cannot be recovered** if forgotten (unless you create a recovery key, see section 10). Prefer a **long phrase**: the meter shows its strength and Ferrolho **refuses weak passwords**."}, {"t": "img", "src": "setup", "alt": "Vault creation screen"}, {"t": "p", "x": "Tick **Require a key file** for a second factor: besides the password, the vault only opens with a file that Ferrolho generates and downloads for you. Keep that file somewhere else."}, {"t": "p", "x": "Next time you see the unlock screen. Type the password (and choose the key file, if any) or use **Touch ID** on a Mac. If you have more than one vault, pick which to open in the selector. **I forgot the password** leads to key recovery."}, {"t": "img", "src": "unlock", "alt": "Unlock screen with key file and Touch ID"}, {"t": "tip", "x": "The vault **locks itself** after 10 minutes idle, and also when the Mac screen locks or the computer sleeps."}]}, {"id": "u-home", "title": "Home: your projects as cards", "items": [{"t": "p", "x": "Each **project** is a card showing the number of environments, variables and secrets, with a green badge when there are environments **connected to a host**. Projects that come from Render or connectors are grouped by **workspace**."}, {"t": "img", "src": "home", "alt": "Home screen with project cards"}, {"t": "p", "x": "At the top: **New project** creates an empty project, and **Import** brings in the services of every active connector (see section 6). The always-visible top bar leads to **Connectors, Share, Audit, Generator, Guide, Settings** and **Lock**. Search filters the cards; to search inside everything use **⌘K**."}]}, {"id": "u-project", "title": "Inside a project", "items": [{"t": "p", "x": "Click a card. The **environments** (or services) and **Secrets & notes** are **tabs**; **New environment** sits to the right of the tabs. The breadcrumb at the top (*Projects › Workspace › Project*) goes back home."}, {"t": "img", "src": "project", "alt": "List of an environment's variables with the details panel"}, {"t": "p", "x": "Each row shows the **name**, the **hidden value** and when it changed. 👁 shows or hides the value, and the copy icon copies it (the clipboard is cleared after the time set in Settings). **Filter** searches by name. **New variable** opens the editor, with a *Generate* button for a strong value; multi-line values are accepted."}, {"t": "p", "x": "The environment's **⋯** menu has: link to a host, import `.env`, export `.env` and delete. When the environment is linked to a host, **View differences**, **Update from host** and **Push to host** appear."}]}, {"id": "u-detail", "title": "Details panel and history", "items": [{"t": "p", "x": "Clicking a row opens the panel on the right: the value (show/copy), the **type**, dates and number of versions. After showing the value the **History** appears, where each old version can be viewed, copied or **restored**. ✏️ edits and the bin deletes (the item goes to the Trash for 30 days)."}, {"t": "tip", "x": "Showing a sensitive value may ask for your password again, even with the vault open. It protects against someone sitting at an unlocked computer."}]}, {"id": "u-secrets", "title": "Secrets & notes: types, tags, 2-step codes and attachments", "items": [{"t": "p", "x": "**Secrets & notes** holds everything that is not an environment variable. Each item has a **type**: Login, Card, Identity, SSH key, License or Secure note. Each type comes with ready-made fields (username, URL, expiry…), and you can add your own, including **hidden fields**."}, {"t": "img", "src": "secrets", "alt": "Secrets with types, favorites, tags, fields and 2-step code"}, {"t": "p", "x": "⭐ **Favorites** stay at the top of the list. **Tags** (e.g. *finance*, *infra*) help filtering; the Filter box also searches tags and type. An orange **!** warns that the item is due for change or about to expire."}, {"t": "p", "x": "To edit all this, click **Details** in the panel:"}, {"t": "img", "src": "edit", "alt": "Item details editor"}, {"t": "p", "x": "Here you choose the **type** and **tags**, mark it as a **favorite**, edit the **fields**, paste the authenticator key in **TOTP** (the 6-digit code shows in the panel with a countdown), set **Remind to change every N days** and an **expiry** date. **Attachments** (up to 5 files of 1 MiB per item) are added in the details panel."}]}, {"id": "u-pass", "title": "Passwords: accounts, Wi-Fi, cards and notes", "items": [{"t": "p", "x": "The **Passwords** tab (next to *Projects* on the home screen) keeps your digital life apart from project variables. It has four sub-tabs: **Accounts**, **Wi-Fi**, **Cards** and **Notes & documents**."}, {"t": "img", "src": "passwords", "alt": "Passwords tab with categories and brand icons"}, {"t": "p", "x": "In **Accounts**, each login is a card inside a **category** (Email, Social, Internal tools, Banks, Other, or your own under **Categories**). The card shows the brand icon (built into the app: nothing is downloaded), the username and the site. Its buttons **copy the password**, **copy the 2FA code** (when there is one), **open the site** and mark it as a favorite. Clicking the card opens the details panel."}, {"t": "p", "x": "A notice at the top sums up **password health** (weak, reused and old) and opens the full report."}, {"t": "img", "src": "pwdetail", "alt": "Account details with a 2FA code"}, {"t": "p", "x": "**2FA recovery codes:** when you reveal an account, the **Recovery codes (2FA)** section keeps the list of single-use codes the site gives you when you turn on 2-step. Use **Import codes** (paste the list, one per line), see how many are left and click **Show next code** to see **one at a time**. Showing or copying does **not use up** the code: only after the site accepts it, click **Mark as used**. Used ones leave the next pick and you can **Undo** a mistake. The codes live only in the encrypted vault and never appear in the audit log; viewing one asks you to confirm your password again."}, {"t": "p", "x": "**New password** asks for a name, category, site, username and password (with a generator and a strength meter)."}, {"t": "p", "x": "In **Wi-Fi** you keep the **network name (SSID)**, the security type and the password. The **QR code** button shows a code your phone camera can scan to connect. It is made on your computer and is neither saved nor sent."}, {"t": "img", "src": "wifi", "alt": "Saved Wi-Fi networks"}, {"t": "p", "x": "**Cards** keep holder, expiry, number and CVV. **Notes & documents** keep secure notes, documents, SSH keys and software licenses. Everything is encrypted in the same vault."}, {"t": "img", "src": "cards", "alt": "Saved cards"}, {"t": "tip", "x": "**Import:** menu ≡ → *Import from another manager*. Pick the format (Chrome/Edge/Brave, Bitwarden, 1Password, LastPass, KeePass), paste or upload the file and use **Senhas** as the destination so everything lands in the Passwords tab, with the category you choose. Delete the exported file afterwards: it holds plain-text passwords."}]}, {"id": "u-ext", "title": "Browser extension (Chrome, Edge and Brave)", "items": [{"t": "p", "x": "The extension fills usernames and passwords on websites using the Ferrolho that is open on your computer. For now it is a **manual install** (it is not on an extension store)."}, {"t": "p", "x": "**Install:** download `ferrolho-extension.zip` from the Ferrolho releases page and unzip it. Open `chrome://extensions` (or `edge://extensions`, `brave://extensions`), turn on **Developer mode**, click **Load unpacked** and choose the unzipped folder."}, {"t": "p", "x": "**Pair (once):** in Ferrolho, menu ≡ → **Browser extension** → **Generate pairing code**. Click the Ferrolho icon in the browser and type the code (it lasts 2 minutes and works only once)."}, {"t": "img", "src": "extension", "alt": "Extension pairing in the app"}, {"t": "p", "x": "**Several browsers:** each one you pair shows in the list with the browser name (repeats get «(2)»), its type, the pairing date and its **last use** (or «not used yet»). Use **Rename** to tell them apart (for example, «Work Chrome») and **Remove** to revoke only that browser: it stops being accepted and the others keep working."}, {"t": "p", "x": "**Use:** open the login page, click the icon and **Fill**. The **2FA** button fills the 2-step code (or copies it). To **save a new login**, type it on the site, open the extension and click **Save the login on this page**; if the same username already exists with another password, it asks before updating. The app must be open and the vault unlocked."}, {"t": "p", "x": "**Changed the password on the site?** Before submitting the change form, open the extension and click **Update password after changing it on the site**. It reads the page password fields (current, new and confirmation); if it cannot be sure which one is the new password, it asks you to pick the field before saving. Then you **choose the account** of that site to update (the others stay as they are) and confirm. If the current password typed on the site is not the one stored for that account, the extension warns you and only updates if you insist."}, {"t": "tip", "x": "**How it protects you:** it only talks to the app on `127.0.0.1` (no internet, no servers); pairing uses a one-time code and the app keeps only a hash of the token; a password is only handed over if the tab address matches the one saved in the item (look-alikes are refused, `http` only on `localhost`, nothing in iframes); every use shows up in the Audit log. You remove paired extensions from the same menu."}]}, {"id": "u-phone", "title": "Use it on your phone", "items": [{"t": "p", "x": "Open Ferrolho in the **phone browser** (Safari or Chrome), with the phone on the same Wi-Fi as the computer. **There is nothing to install** on the phone: the vault stays on the computer, which must stay on with Ferrolho open."}, {"t": "p", "x": "**Turn on:** menu ≡ → **Use on your phone** → **Turn on phone access** (asks for your password again). The screen shows the address (with a QR to open it without typing), the certificate fingerprint and the **Generate pairing QR** button."}, {"t": "p", "x": "**On the phone, once:** scan the address QR, install the certificate (on iPhone the **Install certificate** button downloads a profile; then turn trust on in *Settings → General → About → Certificate Trust Settings*) and scan the **pairing QR** (or type the code). Name the device and sign in with the master password."}, {"t": "p", "x": "**Afterwards:** use *Add to Home Screen* to get the Ferrolho icon (with a phone badge) on the phone. Paired devices and the certificate are kept next to the vault and stay valid in later versions; remove a device on the same screen."}, {"t": "tip", "x": "On the phone access is **restricted**: no export, no backups, no connectors, extension or security. Use it only on Wi-Fi you control. If you change Wi-Fi, access rebuilds itself; the name address (`.local`) keeps working, and the IP one may need a new certificate if no devices are paired yet."}]}, {"id": "u-egress", "title": "What can leave this computer", "items": [{"t": "p", "x": "Menu ≡ → **What can leave this computer?** shows, **offline**, where Ferrolho can talk to and what each destination receives: the **extension**, the **phone** and **remote access** stay on your machine or network; the enabled **connectors** (Render, Vercel and others), the **breached-password check** and the **update check** contact external services, and only when you click."}, {"t": "p", "x": "The screen also lists the **external operations already made**: service, action, time, who started it and whether it worked. This log lives **inside the encrypted vault** (the 500 most recent) and keeps only those fields: never passwords, tokens, values or full addresses. Requests refused before leaving are not logged. This screen does not exist on the phone."}]}, {"id": "u-updates", "title": "What's new, history and updating", "items": [{"t": "p", "x": "On the **first open of each version** Ferrolho shows a summary of what changed. **Version history** (menu ≡) lists the changes of every version, newest first, with the release date."}, {"t": "p", "x": "The version tag in the top bar (`v0.6.0`) checks for a newer version **only when you click it** (it is the only connection the app makes on its own, and only on request). If there is one, it becomes **Update to vX**: clicking downloads the package for your system to the Downloads folder, checks its SHA-256 hash against the published one and shows the file. Installing is up to you: the app does not replace itself."}]}, {"id": "u-conn", "title": "Hosting connectors and importing", "items": [{"t": "p", "x": "In **Connectors** you choose which platforms Ferrolho may access: Render, Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io and GitHub Actions. A **disabled connector never connects**. To enable one, open its card, create the token on the platform (the button takes you there) and paste it into Ferrolho; the token stays **inside the vault**, encrypted."}, {"t": "img", "src": "conn", "alt": "Connectors screen"}, {"t": "p", "x": "With the account added you can **list services** and **import everything** (except Fly.io and GitHub Actions, which only accept sending). To link an environment to a service, use the environment's **⋯** menu. Then the cycle is always the same: **View differences** (key names only), **Update** (bring into the vault) and **Push** (send to the service; on the newer connectors it only adds and changes, on Render it replaces everything)."}, {"t": "p", "x": "The **Import** button on the home screen imports from every active connector at once:"}, {"t": "img", "src": "import", "alt": "Import from active connectors"}, {"t": "p", "x": "There is also importing from **other managers** (Bitwarden, 1Password, Chrome/Edge/Brave, LastPass, KeePass) under **Settings → Import from another manager**: pick the format (or let it detect), paste or choose the file and name the project for items without a folder. Duplicates are skipped. Delete the exported file afterwards: it holds plain-text passwords."}]}, {"id": "u-share", "title": "Sending and receiving secrets safely", "items": [{"t": "p", "x": "To exchange a secret without exposing it on WhatsApp or email, open **Secure swap** in the top bar. It is a page with your address on top, **Send** on the left and **Receive** on the right. The secret travels **encrypted inside a file** that only the recipient can open."}, {"t": "img", "src": "share", "alt": "Send and receive secrets"}, {"t": "p", "x": "**To receive:** copy your **address** (`ferrolho1…`, can go over WhatsApp) and send it to the sender. When the file arrives, paste its content (or choose the file), name the project and click **Check and receive**: Ferrolho shows the name and destination before saving."}, {"t": "p", "x": "**To send:** paste the recipient's address, give a name and the value, and download or copy the encrypted file. You do not even need a vault to send, and you can add a note."}, {"t": "p", "x": "**Sending a new password:** tick **Generate a new password to send**, choose the length and symbols and click Encrypt. The password is created and encrypted in the app: it **never shows on screen or goes through the clipboard**. To keep a copy, tick **Also keep a copy in my vault** and choose the project; without that choice, no local item is created."}, {"t": "p", "x": "**Checking the swap page yourself:** the hosted page ships its security policy and the scripts' hashes in the same HTML they protect. For an independent check, download the **`ferrolho-troca-segura.zip`** package from the releases page and verify its provenance with the GitHub CLI: `gh attestation verify ferrolho-troca-segura.zip --repo lvdamaceno/ferrolho --signer-workflow lvdamaceno/ferrolho/.github/workflows/share-bundle.yml`. That (Sigstore) attestation proves the file came out of the project's workflow, with no private key kept by anyone. Then open `share.html` straight from disk, **with no network**. Changing any byte of the zip breaks the verification. The steps are in the `LEIA-ME.txt` inside the package."}, {"t": "p", "x": "**Your private key on the swap page:** after **Generate address**, the secret key stays hidden until you click **Show key**. The default way to keep it is the **password-protected backup** (Argon2id with 64 MiB of memory, which makes offline guessing with GPUs expensive, plus XChaCha20-Poly1305; the password is stored nowhere, so keep it apart from the file). Use **Generate strong password** (24 random characters) and save it in your password manager before downloading; a typed password is rated weak, fair or strong. Restore it in the **Receive** block, under *Restore the key from a protected backup*, and compare the fingerprint it shows. **Plain-text export** is still there, behind a notice: anyone with that key opens every message ever sent to the address, past and future. Keys you already have keep working."}, {"t": "p", "x": "**On the swap page, the received secret stays hidden:** after opening, only the name and date show; the value and the sender's note appear only when you click **Show** (and go away with **Hide** or **Clear**). **Copy** copies the value without displaying it."}]}, {"id": "u-health", "title": "Vault health and reminders", "items": [{"t": "p", "x": "Under **Settings → Vault health** Ferrolho lists, **without showing values**, the **weak** passwords, those **reused** across items, the **old** ones (not changed for a long time) and items **expiring**. Clicking an item takes you to it."}, {"t": "img", "src": "health", "alt": "Vault health report"}, {"t": "p", "x": "**Check for breaches** queries Have I Been Pwned. Only the first 5 characters of each password hash leave the computer, and the check runs only when you click. It tests **Login** items."}]}, {"id": "u-trash", "title": "Trash and backups", "items": [{"t": "p", "x": "Everything you delete goes to the **Trash** for 30 days. Under **Settings → Trash** you can **restore**, delete permanently or empty it."}, {"t": "img", "src": "trash", "alt": "Trash"}, {"t": "p", "x": "**Automatic backups** are encrypted copies of the vault in `~/.ferrolho/backups` with rotation (by default every 24 h, keeping the last 10; adjustable). **Back up now** makes one immediately and **Rehearse recovery** opens a copy of the backup in memory only, with the credentials it requires (password, key file or **recovery key**), and shows how many projects, environments, variables and items it holds. You can **look for a known item** to confirm the expected data is there, without seeing values. Nothing is written: the backup and the active vault stay intact."}, {"t": "img", "src": "backups", "alt": "Backups"}]}, {"id": "u-settings", "title": "Settings, security and multiple vaults", "items": [{"t": "img", "src": "settings", "alt": "Settings screen"}, {"t": "p", "x": "**Appearance:** theme (auto, light, dark) and language (Portuguese/English). **Clipboard:** after how many seconds to clear what you copied (10, 30, 60 or never)."}, {"t": "p", "x": "**Vaults:** switch between vaults (`.db` files in `~/.ferrolho/`) or create a new one by giving it a name."}, {"t": "p", "x": "**Security:** enable or disable the **key file** (second factor) and manage the **recovery key**: a long key (`FRK1-…`) shown **only once** for you to print and keep away from the computer. If you lose the password or key file, it reopens the vault (*I forgot the password* on the unlock screen). It can also be **split among trusted people**: out of N shares, any K recover the vault."}, {"t": "p", "x": "**Sign in without typing the password** (Settings → Security): on **Windows**, turn on **Windows Hello** (fingerprint, face or PIN): you type the master password once and Ferrolho keeps it protected by Windows. On any system you can use a **FIDO2 security key or passkey** (such as a YubiKey 5) in Chrome, Edge or Brave: the password is encrypted with a secret only the key can produce, and the browser requires opening Ferrolho at `http://localhost`. On the Mac there is **Touch ID** (`ferrolho touchid on`). The master password always keeps working, and if you change it you must turn these on again."}, {"t": "p", "x": "**Hand over vault** (menu ≡): creates a separate copy with a new password, to give to someone else (for example when you leave a company). You can hand over the **whole vault**, **just one project** or **just the passwords of one category**; when you pick a part, the rest of the vault, trash, audit log and connectors stay out."}, {"t": "img", "src": "handover", "alt": "Hand over vault"}, {"t": "tip", "x": "Without the password, the key file and the recovery key, nobody can open the vault, not even us. Keep at least one of the alternatives safe."}]}, {"id": "u-tools", "title": "Global search, generator and audit", "items": [{"t": "p", "x": "**⌘K** (Mac) or **Ctrl+K** opens global search: projects, environments and variable names. Arrows navigate and Enter opens."}, {"t": "img", "src": "palette", "alt": "Global search"}, {"t": "p", "x": "The **Generator** creates strong passwords (length 8 to 64, with or without symbols) and copies with one click."}, {"t": "img", "src": "generator", "alt": "Password generator"}, {"t": "p", "x": "The **Audit** shows who did what and when: reads, changes, imports and sends. **It never records values.**"}, {"t": "img", "src": "audit", "alt": "Audit log"}]}]}};

// Inline mini-markdown: **bold** and `code`, built with DOM nodes only.
function mdInline(text) {
  const out = [];
  const re = /(\*\*[^*]+\*\*|\*[^*\s][^*]*\*|`[^`]+`)/g;
  let last = 0, m;
  while ((m = re.exec(text))) {
    if (m.index > last) out.push(text.slice(last, m.index));
    const tok = m[0];
    out.push(tok.startsWith('**') ? h('b', {}, mdInline(tok.slice(2, -2))) : tok.startsWith('*') ? h('em', {}, tok.slice(1, -1)) : h('code', { class: 'ic' }, tok.slice(1, -1)));
    last = m.index + tok.length;
  }
  if (last < text.length) out.push(text.slice(last));
  return out;
}

function openCliGuide() {
  S.page = 'guide'; if (!S.guideTab) S.guideTab = 'ui'; S.sel = null; S.detail = null; S.vals.clear();
  renderDetail(); renderContent();
  if (els.content) els.content.scrollTop = 0;
}

function guideView() {
  const tab = S.guideTab === 'ui' ? 'ui' : 'cli';
  const secs = (CLI_GUIDE[lang] || CLI_GUIDE.pt)[tab];
  const q = h('input', { class: 'input', placeholder: t('cliSearch'), 'aria-label': t('cliSearch') });
  const toc = h('nav', { class: 'guide-toc' });
  const main = h('div', { class: 'guide-main' });
  const textOf = (sc) => (sc.title + ' ' + sc.items.map((i) => i.x || i.alt || (i.rows || []).map((r) => r.join(' ')).join(' ')).join(' ')).toLowerCase();
  const block = (it) => {
    if (it.t === 'p') return h('p', { class: 'g-p' }, mdInline(it.x));
    if (it.t === 'tip') return h('div', { class: 'callout info g-tip' }, mdInline(it.x));
    if (it.t === 'img') { const src = 'guide/' + lang + '-' + it.src + '.jpg'; return h('figure', { class: 'g-fig' }, h('a', { href: src, target: '_blank', rel: 'noopener', title: t('guideZoom') }, h('img', { src, alt: it.alt, loading: 'lazy' })), h('figcaption', {}, it.alt)); }
    if (it.t === 'code') return h('div', { class: 'g-code' }, h('pre', {}, h('code', {}, it.x)), iconBtn('copy', t('copy'), () => copyText(it.x)));
    return h('div', { class: 'g-table' }, it.rows.map(([a, b]) => h('div', { class: 'g-row' }, h('code', { class: 'g-cmd' }, a), h('span', {}, mdInline(b)))));
  };
  const draw = () => {
    const f = q.value.trim().toLowerCase();
    const list = secs.filter((sc) => !f || textOf(sc).includes(f));
    toc.replaceChildren(...list.map((sc) => h('button', { class: 'g-toc-item', onclick: () => { const el = main.querySelector('#g-' + sc.id); if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' }); } }, (secs.indexOf(sc) + 1) + '. ' + sc.title)));
    main.replaceChildren(...(list.length ? list.map((sc) => h('section', { class: 'g-sec', id: 'g-' + sc.id }, h('h3', {}, (secs.indexOf(sc) + 1) + '. ' + sc.title), sc.items.map(block))) : [h('p', { class: 'help' }, t('noMatch'))]));
  };
  q.addEventListener('input', draw);
  draw();
  return h('div', { class: 'page guide-page' },
    h('div', { class: 'crumbs' }, h('a', { href: '#', class: 'crumb', onclick: (ev) => { ev.preventDefault(); select(null); } }, icon('layers', 13), t('projects')), h('span', { class: 'sep' }, '›'), h('b', {}, t('cliGuide'))),
    h('div', { class: 'page-head' }, h('div', { class: 'title' }, h('h1', {}, t('cliGuide')), h('div', { class: 'meta' }, h('span', { class: 'muted' }, tab === 'cli' ? t('cliGuideFoot') : t('uiGuideFoot'))))),
    h('div', { class: 'tabs', role: 'tablist' },
      h('button', { class: 'tab' + (tab === 'ui' ? ' on' : ''), role: 'tab', onclick: () => { S.guideTab = 'ui'; renderContent(); } }, icon('layers', 14), t('guideUi')),
      h('button', { class: 'tab' + (tab === 'cli' ? ' on' : ''), role: 'tab', onclick: () => { S.guideTab = 'cli'; renderContent(); } }, icon('terminal', 14), t('guideCli'))),
    h('div', { class: 'guide' }, h('aside', { class: 'guide-side' }, h('div', { class: 'search guide-search' }, icon('search'), q), toc), main));
}

// When the app comes back to the foreground (phone PWA resumed, tab shown again, bfcache restore) the screen may be stale:
// the vault could have been locked meanwhile (idle, sleep, locked on another device). Ask the server; the 401 shows the login.
const recheckLock = () => { if (S.unlocked && !document.hidden) api('state').then((st) => { if (!st.unlocked && S.unlocked) showAuth({ msg: t('locked'), state: st }); }).catch(() => {}); };
document.addEventListener('visibilitychange', recheckLock);
window.addEventListener('pageshow', recheckLock);
window.addEventListener('focus', recheckLock);
// The Mac menu bar can lock while this tab is on screen without focus: no event fires, so ask now and then.
setInterval(recheckLock, 2000);
boot().catch((e) => $app.replaceChildren(h('p', { class: 'err', style: 'padding:24px' }, e.message)));
