// Package ferrolho carrega arquivos do repositório que o aplicativo embute.
package ferrolho

import _ "embed"

// Changelog é o CHANGELOG.md: a única fonte das notas de lançamento, usadas na
// janela de novidades e no histórico de versões.
//
//go:embed CHANGELOG.md
var Changelog string

// ChangelogEN é a tradução para o inglês (CHANGELOG.en.md), com as mesmas versões e datas.
//
//go:embed CHANGELOG.en.md
var ChangelogEN string
