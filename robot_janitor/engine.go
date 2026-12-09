package main

type GameEngine struct {
	manager *Manager
}

func NewEngine(m *Manager) *GameEngine { return &GameEngine{} }

func (ge *GameEngine) Process(cmd Command) *GameEngine {
	return ge
}

func (ge *GameEngine) Monitoring() {

}
