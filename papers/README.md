# Análise técnica do Ferrolho / Ferrolho technical analysis

Artigo único sobre as decisões técnicas e de segurança do sistema (versão 0.8.1), em português e inglês.
Single article on the system's technical and security decisions (version 0.8.1), in Portuguese and English.

| | PDF | HTML (fonte para impressão / print source) |
|---|---|---|
| Português | [ferrolho-analise-tecnica.pt.pdf](ferrolho-analise-tecnica.pt.pdf) | [html](ferrolho-analise-tecnica.pt.html) |
| English | [ferrolho-technical-analysis.en.pdf](ferrolho-technical-analysis.en.pdf) | [html](ferrolho-technical-analysis.en.html) |

O mesmo texto está na aba **Análise técnica** do [guia](https://lvdamaceno.github.io/ferrolho/guide.html).
The same text is in the **Technical analysis** tab of the [guide](https://lvdamaceno.github.io/ferrolho/guide.html).

## Regenerar / Regenerate

```sh
python3 scripts/build_paper.py        # HTML + PDF (precisa de Chrome/Chromium; defina CHROME=… se necessário)
python3 scripts/build_paper.py --no-pdf
python3 scripts/build_site.py         # atualiza a aba do guia (docs/guide.html)
```

O texto-fonte é `scripts/analysis_content.py` (pares português/inglês); as figuras, `scripts/analysis_figs.py`.
Ao mudar o sistema, atualize o texto e a versão analisada e regenere os dois.
The source text is `scripts/analysis_content.py` (Portuguese/English pairs); the figures, `scripts/analysis_figs.py`.
