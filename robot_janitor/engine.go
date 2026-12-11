package main

import "fmt"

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
)

var functionalMap = map[CommandHeader]func(ge *GameEngine){
	POS: func(ge *GameEngine) {
		fmt.Println(ge.manager.GetPosition())
	},
	ANGLE: func(ge *GameEngine) {
		fmt.Println(ge.manager.GetRotation())
	},
	STATE: func(ge *GameEngine) {
		fmt.Println(ge.manager.GetCleanDevice())
	},
	START: func(ge *GameEngine) {
		fmt.Println(ge.manager.GetCleanDevice())
	},
	STOP: func(ge *GameEngine) {},
}

type GameEngine struct {
	manager *Manager

	currentCommand CommandHeader
	targetFunc     func()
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
	ge.currentCommand = cmdToHeader[cmd.cmd]

	return ge
}

func (ge *GameEngine) Monitoring() {
	fmt.Print(ge.currentCommand, " ")

	functionalMap[ge.currentCommand](ge)
}
