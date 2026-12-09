package main

type Mover interface {
	// commands:

	// preconds:
	// postconds:
	Move(value int) error

	// preconds:
	// postconds:
	Turn(rotation int) error

	// preconds:
	// postconds:
	Set(cleanDevice Cleaner)

	// preconds:
	// postconds:
	Start() error

	// preconds:
	// postconds:
	Stop() error
}

func SerializeToCommands([]string) []Command {
	return nil
}

func main() {
	commands := make([]string, 0)

	robot := NewRobot()
	manager := NewManager(robot)

	gameEngine := NewEngine(manager)

	domainCommands := SerializeToCommands(commands)

	for _, cmd := range domainCommands {
		gameEngine.Process(cmd).Monitoring()
	}

}
