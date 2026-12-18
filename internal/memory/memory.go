package memory

import (
	"errors"
)

var IndexError = errors.New("указан неверный индекс в памяти")
var ValueError = errors.New("указано неверное значение для ячейки памяти")

type MemPoint int

type Memory struct {
	mem      []MemPoint
	length   int
	maxValue int
	cursor   int
}

func New(length, maxValue int) *Memory {
	return &Memory{
		mem:      make([]MemPoint, length),
		length:   length,
		maxValue: maxValue,
		cursor:   0,
	}
}

func (m *Memory) SetCursor(index int) error {
	if 0 < index && index < m.maxValue {
		m.cursor = index
		return nil
	}
	return IndexError
}

func (m *Memory) SetValue(value int) error {
	if 0 < value && value < m.maxValue {
		m.mem[m.cursor] = MemPoint(value)
		return nil
	}
	return ValueError
}
