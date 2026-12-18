package memory

import (
	"errors"
	"fmt"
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

func (m *Memory) GetCursor() int {
	return m.cursor
}

func (m *Memory) SetCursor(index int) error {
	if 0 <= index && index < m.length {
		m.cursor = index
		return nil
	}
	return IndexError
}

func (m *Memory) GetValue() int {
	return int(m.mem[m.cursor])
}

func (m *Memory) SetValue(value int) error {
	if 0 <= value && value < m.maxValue {
		m.mem[m.cursor] = MemPoint(value)
		return nil
	}
	return ValueError
}

func (m *Memory) Print() {
	for i, p := range m.mem {
		if i != m.cursor {
			fmt.Printf("[%d]", p)
		} else {
			fmt.Printf("<%d>", p)
		}
	}
	fmt.Println()
}

func (m *Memory) GetMaxValue() int {
	return m.maxValue
}
