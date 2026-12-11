package main

import (
	"errors"
	"strings"
)

type Mover interface {
	Move(value int64) error

	Turn(rotation int64) error

	Set(cleanDevice Cleaner) error

	Start() error

	Stop() error

	GetPosition() Point

	GetRotation() int64

	GetCleanDeviceState() CleanDeviceState

	GetCleanDevice() Cleaner
}

func SerializeToCommands(cmds []string) ([]Command, error) {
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

func main() {
	commands := []string{
		"move 100",
		"turn -90",
		"set soap",
		"start",
		"move 50",
		"stop",
	}

	robot := NewRobot()
	manager := NewManager(robot)

	gameEngine := NewEngine(manager)

	domainCommands, err := SerializeToCommands(commands)

	if err != nil {
		panic(err.Error())
	}

	for _, cmd := range domainCommands {
		gameEngine.Process(cmd).Monitoring()
	}

}
