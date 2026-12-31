package main

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrorWrongCMD = errors.New("wrong cmd")
)

type Client struct {
	CleanerAPI
}

type CMD int

const (
	MOVE CMD = iota
	SET
	TURN
	START
	STOP
	ERR
)

type printFunc func(string, ...any)

type engine interface {
	Move(viewer printFunc, value int64) Robot

	Turn(viewer printFunc, rotation int64) Robot

	Set(viewer printFunc, cleanDevice string) (Robot, error)

	Start(viewer printFunc) (Robot, error)

	Stop(viewer printFunc) (Robot, error)
}

type CleanerAPI interface {
	InvokeCmds(printFunc, []Command) (cleaner CleanerAPI)
}

func NewClient(implementation CleanerAPI) *Client {
	return &Client{
		implementation,
	}
}

func cmdToDomain(cmd string) CMD {
	switch cmd {
	case "move":
		return MOVE
	case "turn":
		return TURN
	case "set":
		return SET
	case "start":
		return START
	case "stop":
		return STOP
	}

	return ERR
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
			cmd:   cmdToDomain(cmd),
			value: value,
		})
	}

	return resultCmds, nil
}

func Print[T any](keyword string, values ...T) {
	fmt.Print(keyword)

	for _, value := range values {
		fmt.Print(value)
	}

	fmt.Println()
}
