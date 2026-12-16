package web

import (
	"os"
	"time"
)

// Aviso de «programa atualizado»: quando o arquivo do próprio Ferrolho é trocado em disco enquanto o
// processo continua rodando (brew upgrade, npm, atualização pelo app), o processo segue na versão antiga
// até ser reaberto. Guardamos o tamanho e a data do arquivo na partida e comparamos depois.

type exeStamp struct {
	path string
	size int64
	mod  time.Time
}

// stampExe lê o arquivo do executável em execução. Falhas (caminho desconhecido) desligam o aviso.
func stampExe(path string) *exeStamp {
	if path == "" {
		return nil
	}
	fi, err := os.Stat(path)
	if err != nil {
		return nil
	}
	return &exeStamp{path, fi.Size(), fi.ModTime()}
}

// binaryReplaced diz se o arquivo do executável mudou desde a partida. Se o arquivo sumiu (a atualização
// troca o arquivo), também conta como substituído.
func (s *Server) binaryReplaced() bool {
	st := s.exe // escrito só em New, antes de servir: leitura sem lock
	if st == nil {
		return false
	}
	fi, err := os.Stat(st.path)
	if err != nil {
		return true
	}
	return fi.Size() != st.size || !fi.ModTime().Equal(st.mod)
}
