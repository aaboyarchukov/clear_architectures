package main

import "fmt"

type GameEngine struct {
	manager *Manager
}

func NewEngine(m *Manager) *GameEngine { return &GameEngine{} }

func (ge *GameEngine) Process(cmd Command) *GameEngine {
	return ge
}

func (ge *GameEngine) Monitoring() {
	fmt.Println("POS")
	fmt.Println("ANGLE")
	fmt.Println("STATE")
	fmt.Println("START WITH")
	fmt.Println("STOP")
}
