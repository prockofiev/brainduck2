package program

import (
	"errors"
	"strings"
)

const SupportedCharacters = "+-><[].,"

var ErrCode = errors.New("передан неверный символ")
var ErrIndex = errors.New("индекс выходит за пределы программы")

type Program struct {
	code string
}

func New() *Program {
	return &Program{}
}

func (p *Program) AddCode(code string) error {
	for i := 0; i < len(code); i++ {
		if !strings.ContainsRune(SupportedCharacters, rune(code[i])) {
			return ErrCode
		}
	}
	p.code += code
	return nil
}

func (p *Program) GetCode(index int) (byte, error) {
	if 0 <= index && index < len(p.code) {
		return p.code[index], nil
	}
	return 0, ErrIndex
}

func (p *Program) GetLength() int {
	return len(p.code)
}
