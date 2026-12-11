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

		if amountValues != 2 {
			return nil, errors.New("invalid sequence of commands")
		}

		cmd, value := values[0], values[1]

		resultCmds = append(resultCmds, Command{
			cmd:   cmd,
			value: value,
		})
	}

	return resultCmds, nil
}

func main() {
	commands := make([]string, 0)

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
