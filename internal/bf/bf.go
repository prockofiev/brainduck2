package bf

import (
	"errors"
	"fmt"
)

var ErrInput = errors.New("ошибка ввода символа")
var ErrMaxIterationsExceeded = errors.New("превышено количество итераций в цикле")

type Memory interface {
	GetCursor() int
	SetCursor(index int) error
	GetValue() int
	SetValue(value int) error
	Print()
	GetMaxValue() int
}

type Program interface {
	AddCode(code string) error
	GetCode(index int) (byte, error)
	GetLength() int
}

type BF struct {
	mem  Memory
	prog Program
}

func New(mem Memory, prog Program) *BF {
	return &BF{
		mem:  mem,
		prog: prog,
	}
}

func (bf *BF) RunProgram() error {
	i := 0
	iterationCount := 0
	for i < bf.prog.GetLength() {
		code, err := bf.prog.GetCode(i)
		if err != nil {
			return fmt.Errorf("шаг %d (pos %d): ошибка чтения кода: %w", iterationCount, i, err)
		}

		if err := bf.execCommand(code, &i); err != nil {
			return fmt.Errorf(
				"ошибка на шаге %d [pos=%d, cmd='%c', cursor=%d, val=%d]: %w",
				iterationCount, i, code, bf.mem.GetCursor(), bf.mem.GetValue(), err,
			)
		}

		i++
		iterationCount++
		if iterationCount > 1_000_000 {
			return fmt.Errorf("превышен лимит итераций (%d) на pos=%d", iterationCount, i)
		}
	}
	bf.mem.Print()
	fmt.Printf("Выполнено за %d итераций.", iterationCount)
	return nil
}

func (bf *BF) execCommand(code byte, index *int) error {
	switch code {
	case '+':
		if err := bf.mem.SetValue((bf.mem.GetValue() + 1 + bf.mem.GetMaxValue()) % bf.mem.GetMaxValue()); err != nil {
			return fmt.Errorf("Не удалось прибавить 1 к значению в ячейке памяти: %w", err)
		}
	case '-':
		if err := bf.mem.SetValue((bf.mem.GetValue() - 1 + bf.mem.GetMaxValue()) % bf.mem.GetMaxValue()); err != nil {
			return fmt.Errorf("Не удалось убавить на 1 значения в ячейке памяти: %w", err)
		}
	case '>':
		if err := bf.mem.SetCursor(bf.mem.GetCursor() + 1); err != nil {
			return fmt.Errorf("Не удалось сдвинуть курсор памяти вправо: %w", err)
		}
	case '<':
		if err := bf.mem.SetCursor(bf.mem.GetCursor() - 1); err != nil {
			return fmt.Errorf("Не удалось сдвинуть курсор памяти влево: %w", err)
		}
	case '[':
		if bf.mem.GetValue() == 0 {
			openBrackets := 0
			for j := (*index) + 1; j < bf.prog.GetLength(); j++ {
				code, err := bf.prog.GetCode(j)
				if err != nil {
					return fmt.Errorf("Не удалось получить символ из кода программы: %w", err)
				}
				if openBrackets == 0 && code == ']' {
					(*index) = j
					break
				} else if code == ']' {
					openBrackets -= 1
				}
				if code == '[' {
					openBrackets += 1
				}
			}
		}
	case ']':
		if bf.mem.GetValue() != 0 {
			closeBrackets := 0
			for j := (*index) - 1; j >= 0; j-- {
				code, err := bf.prog.GetCode(j)
				if err != nil {
					return fmt.Errorf("Не удалось получить символ из кода программы: %w", err)
				}
				if closeBrackets == 0 && code == '[' {
					(*index) = j
					break
				} else if code == '[' {
					closeBrackets -= 1
				}
				if code == ']' {
					closeBrackets += 1
				}
			}
		}
	case '.':
		val := bf.mem.GetValue()
		fmt.Printf("%c", val)
	case ',':
		var b byte
		_, err := fmt.Scanf("%c", &b)
		if err != nil {
			return ErrInput
		}
		if err := bf.mem.SetValue(int(b)); err != nil {
			return fmt.Errorf("Ошибка ввода значения из консоли в ячейку памяти: %w", err)
		}
	}
	return nil
}
