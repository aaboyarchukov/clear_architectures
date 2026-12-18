package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Command struct {
	cmd   string
	value string
}

func printMessage(message string) {
	fmt.Println(message)
}

func StrToInt(value string) int64 {
	result, err := strconv.Atoi(value)
	if err != nil {

	}

	return int64(result)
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

	cmds, err := SerializeToCommands(commands)
	if err != nil {
		panic(err.Error())
	}

	robot := NewRobot(
		Point{
			x: 0.0,
			y: 0.0,
		},
		0,
		WATER,
		STOP,
	)

	client := NewClient(robot)

	var cmdError error

	for _, cmd := range cmds {
		switch cmd.cmd {
		case "move":
			robot = client.Move(printMessage, StrToInt(cmd.value))
		case "turn":
			robot = client.Turn(printMessage, StrToInt(cmd.value))
		case "set":
			robot, cmdError = client.Set(printMessage, cmd.value)
		case "start":
			robot, cmdError = client.Start(printMessage)
		case "stop":
			robot, cmdError = client.Stop(printMessage)
		}

		if cmdError != nil {
			fmt.Println(cmdError.Error())
		}
	}
}
