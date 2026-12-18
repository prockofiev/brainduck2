package main

import (
	"fmt"
	"os"

	"github.com/prockofiev/brainduck2/internal/bf"
	"github.com/prockofiev/brainduck2/internal/memory"
	"github.com/prockofiev/brainduck2/internal/program"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	prog := program.New()
	mem := memory.New(20, 256)
	bf := bf.New(mem, prog)

	if err := prog.AddCode("-+++[->+<]"); err != nil {
		return err
	}
	if err := bf.RunProgram(); err != nil {
		return err
	}

	return nil
}
