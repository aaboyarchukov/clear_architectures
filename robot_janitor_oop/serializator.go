package main

import (
	"errors"
	"strings"
)

type Serializer struct{}

func NewSerializer() *Serializer {
	return &Serializer{}
}

func (s *Serializer) SerializeToCommands(cmds []string) ([]Command, error) {
	cmdsAmount := len(cmds)

	resultCmds := make([]Command, 0, cmdsAmount)
	for _, cmd := range cmds {
		values := strings.Fields(cmd)

		amountValues := len(values)

		var (
			cmd, value string
		)

		switch amountValues {
		case 1:
			cmd = values[0]
		case 2:
			cmd, value = values[0], values[1]
		}

		if amountValues > 2 {
			return nil, errors.New("invalid sequence of commands")
		}

		resultCmds = append(resultCmds, Command{
			cmd:   cmd,
			value: value,
		})
	}

	return resultCmds, nil
}
