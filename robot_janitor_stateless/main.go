package main

import (
	"strconv"
)

type Command struct {
	cmd   CMD
	value string
}

func StrToInt(value string) int64 {
	result, err := strconv.Atoi(value)
	if err != nil {
		panic(err.Error())
	}

	return int64(result)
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
		STOP_CLEAN,
	)

	client := NewClient(robot)

	_ = client.InvokeCmds(Print, cmds)
}
