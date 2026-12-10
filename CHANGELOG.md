# Changelog

Segue [Versionamento Semântico](https://semver.org/lang/pt-BR/): **MAJOR.MINOR.PATCH**.
A versão fica no arquivo `VERSION`; `scripts/package.sh` usa esse número (ou o argumento) e o grava no app, no
pacote da extensão e nos nomes dos arquivos. Novas funções = MINOR; correções = PATCH; mudança que quebra
compatibilidade com cofres ou comandos existentes = MAJOR (antes da 1.0, avisada aqui).
Um cofre criado em uma versão abre nas seguintes: o formato só cresce, nunca remove campos.

## 0.5.0
- **Entrar sem digitar a senha**: **Windows Hello** (digital, rosto ou PIN) no Windows e **chave de segurança/passkey FIDO2** (WebAuthn + PRF) no Chrome, Edge e Brave. Ativação em Configurações → Segurança; a senha mestra continua funcionando e trocas de senha desativam os atalhos.
- Windows Hello é novo e ainda não foi testado em PCs Windows reais.

## 0.4.0
- **Extensão para navegador** (Chrome, Edge, Brave; instalação manual): preenche usuário e senha, copia/preenche o código 2FA e salva logins novos ou atualiza senhas. Pareamento por código de uso único; a senha só sai se o endereço do site for o mesmo salvo.
- **Senhas**: sub-abas Contas, Wi-Fi, Cartões e Notas e documentos; QR Code de Wi-Fi gerado localmente; botão de copiar o código 2FA nos cartões; aviso de saúde das senhas (fracas, repetidas, antigas).
- **Importar** de Chrome/Edge/Brave, Bitwarden, 1Password, LastPass e KeePass direto para a aba Senhas, escolhendo a categoria.
- **Entrega parcial**: entregar só um projeto ou só as senhas de uma categoria, sem levar o resto do cofre.
- Versão de desenvolvimento passa a aparecer como `dev` (antes mostrava 0.1.0).

## 0.3.12
- Aba Senhas com categorias e ícones de marcas offline; lixeira corrigida.

## 0.3.11
- Workspaces: renomear, desfazer, excluir e mover projeto; etiqueta do conector.

## 0.3.10
- Workspace ao criar projeto, recolher/expandir, menu sanduíche na landing (celular).

## 0.3.9
- Ícone na bandeja do Windows; ícones Lucide na landing; Gerador de senhas.

## 0.3.8
- App do Mac com ciclo de execução real (corrige «não está respondendo»); ícone no Dock com Sair.

## 0.3.7
- Backups por cofre; entrega do cofre; menu do canto; nome do cofre na barra.
