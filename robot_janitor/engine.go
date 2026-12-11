package main

import (
	"fmt"
	"strconv"
)

type CommandHeader string

func (ch CommandHeader) toString() string {
	return string(ch)
}

const (
	POS   CommandHeader = "POS"
	ANGLE CommandHeader = "ANGLE"
	STATE CommandHeader = "STATE"
	START CommandHeader = "START WITH"
	STOP  CommandHeader = "STOP"
	ERR   CommandHeader = "ERR"
)

var functionalMap = map[CommandHeader]func(ge *GameEngine){
	POS: func(ge *GameEngine) {
		fmt.Println(POS.toString(), "x:", ge.manager.GetPosition().x, "y:", ge.manager.GetPosition().y)
	},
	ANGLE: func(ge *GameEngine) {
		fmt.Println(ANGLE.toString(), ge.manager.GetRotation())
	},
	STATE: func(ge *GameEngine) {
		fmt.Println(STATE.toString(), ge.manager.GetCleanDevice())
	},
	START: func(ge *GameEngine) {
		fmt.Println(START.toString(), ge.manager.GetCleanDevice())
	},
	STOP: func(ge *GameEngine) {
		fmt.Println(STOP.toString())
	},
	ERR: func(ge *GameEngine) {
		fmt.Println(ERR.toString(), ge.currentErr.Error())
	},
}

type GameEngine struct {
	manager *Manager

	currentCommand CommandHeader
	currentErr     error
}

func NewEngine(m *Manager) *GameEngine {
	return &GameEngine{
		manager: m,
	}
}

func (ge *GameEngine) Process(cmd Command) *GameEngine {
	cmdToHeader := map[string]CommandHeader{
		"move":  POS,
		"turn":  ANGLE,
		"set":   STATE,
		"start": START,
		"stop":  STOP,
	}

	err := handlers[StrToCmd[cmd.cmd]](cmd, ge.manager.mover)
	if err != nil {
		ge.currentErr = err

		return ge
	}

	ge.currentCommand = cmdToHeader[cmd.cmd]

	return ge
}

func (ge *GameEngine) Monitoring() {
	functionalMap[ge.currentCommand](ge)
}

func StrToInt(value string) int64 {
	result, err := strconv.ParseInt(value, 10, 64)
	if err != nil {

	}

	return result
}
