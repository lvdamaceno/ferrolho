# ferrolho

Cofre local, criptografado e open source para variáveis de ambiente, chaves e senhas. Sem conta, sem servidor, sem telemetria.
*A local, encrypted, open-source vault for environment variables, keys and passwords. No account, no server, no telemetry.*

```sh
npx ferrolho ui          # abre a interface no navegador / opens the web interface
npm install -g ferrolho  # ou instale / or install globally
ferrolho help
```

- Sem `postinstall`: na primeira execução o pacote baixa o binário da release do GitHub, confere o SHA-256 contra o `checksums.json` que vem dentro do pacote e guarda em cache (`~/.cache/ferrolho-npm`). Funciona com `--ignore-scripts`.
- *No `postinstall`: on first run the package downloads the binary from the GitHub release, checks its SHA-256 against the `checksums.json` shipped in the package and caches it. Works with `--ignore-scripts`.*
- macOS, Linux e Windows (x64 e arm64) / macOS, Linux and Windows (x64 and arm64).

Site: https://lvdamaceno.github.io/ferrolho/ · Código / Source: https://github.com/lvdamaceno/ferrolho · Licença / License: Apache-2.0
