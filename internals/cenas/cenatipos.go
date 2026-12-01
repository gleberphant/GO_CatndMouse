package cenas

type CenaTipo uint8

func (s *CenaTipo) ToString() string {
	return [...]string{"INTRO", "MENU", "JOGO", "GAMEOVER", "SAIR"}[*s]
}

const (
	INTRO    CenaTipo = iota // 0
	MENU                     // 1
	JOGO                     // 2
	GAMEOVER                 // 3
	SAIR                     // 4
)
