# ferrolho

A local, encrypted, open-source vault for environment variables, keys and passwords. No account, no server, no telemetry.
*Cofre local, criptografado e open source para variáveis de ambiente, chaves e senhas. Sem conta, sem servidor, sem telemetria.*

```sh
npx ferrolho ui          # opens the web interface / abre a interface no navegador
npm install -g ferrolho  # or install globally / ou instale
ferrolho help
```

- No `postinstall`: on first run the package downloads the binary from the GitHub release, checks its SHA-256 against the `checksums.json` shipped in the package and caches it (`~/.cache/ferrolho-npm`). Works with `--ignore-scripts`.
- macOS, Linux and Windows (x64 and arm64).

*Português: sem `postinstall`; na primeira execução o pacote baixa o binário da release do GitHub, confere o SHA-256 contra o `checksums.json` que vem dentro do pacote e guarda em cache. Funciona com `--ignore-scripts`. Roda em macOS, Linux e Windows (x64 e arm64).*

Website: https://lvdamaceno.github.io/ferrolho/ · Source: https://github.com/lvdamaceno/ferrolho · License: Apache-2.0
