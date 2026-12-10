# Segurança do Ferrolho

## Modelo de ameaças
**Protege contra:** roubo do arquivo do cofre (backup vazado, disco roubado, malware que só copia arquivos), leitura casual por outros usuários da máquina, ataques de sites maliciosos contra a interface local (CSRF, DNS rebinding, XSS).

**Não protege contra:** malware com acesso à sua sessão enquanto o cofre está destravado (keylogger, leitura de memória), senha mestra fraca ou reutilizada, máquina comprometida como root.

## Criptografia
- Senha mestra → **Argon2id** (3 passes, 256 MiB, 4 threads; salt de 32 bytes) → chave KEK.
- Uma chave de dados (DEK) aleatória de 256 bits cifra todo o conteúdo com **XChaCha20-Poly1305** (nonce novo a cada gravação). A DEK fica cifrada pela KEK; trocar a senha só reembrulha a DEK.
- Nomes de projetos, ambientes e variáveis também ficam cifrados. Parâmetros do cabeçalho são autenticados (AAD).
- Arquivo gravado de forma atômica com permissão `0600`. Adulteração é detectada.
- **Não há recuperação de senha.** Faça backup (`ferrolho backup`) e guarde a senha com cuidado.

## Interface web
- Escuta somente em `127.0.0.1`; valida `Host` (anti DNS-rebinding), `Origin` e cabeçalho CSRF.
- Cookie de sessão aleatório `HttpOnly` + `SameSite=Strict`; trava sozinho por inatividade (padrão 10 min).
- CSP estrita (`default-src 'none'`, sem scripts/estilos inline, sem recursos externos); DOM sempre montado com `textContent`.
- Atraso crescente após senhas erradas. Valores só saem do servidor sob demanda e a cópia limpa a área de transferência em 30s.
- Sem telemetria e sem conexões automáticas. As únicas conexões externas são às APIs dos conectores que você ativar (com token configurado) e a verificação de versão no GitHub, feita somente quando você clica na tag de versão do app.

## Touch ID (opcional, macOS)
- Guarda a senha mestra no Keychain (`ThisDeviceOnly`) e só a libera após Touch ID/senha do Mac. Troca conveniência por segurança: quem usar seu Mac desbloqueado e passar na biometria abre o cofre. O arquivo vazado continua protegido pela senha mestra. Desative com `ferrolho touchid off`.
- O binário não é assinado: após recompilar, o macOS pode pedir "Permitir" de novo ao acessar o Keychain.

## CLI
- `ferrolho run` injeta variáveis só no processo filho; nada vai para disco. A chave é apagada da memória antes de iniciar o filho.
- Evite passar valores como argumentos (ficam no histórico do shell): omita o valor para digitar oculto, ou use `-` para stdin.

## Reportar vulnerabilidades
Abra um *security advisory* privado no repositório.
