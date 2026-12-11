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
	Set(cleanDevice Cleaner) error

	// preconds:
	// postconds:
	Start() error

	// preconds:
	// postconds:
	Stop() error

	// preconds:
	// postconds:
	GetPosition() Point

	// preconds:
	// postconds:
	GetRotation() int

	// preconds:
	// postconds:
	GetCleanDeviceState() CleanDeviceState

	// preconds:
	// postconds:
	GetCleanDevice() Cleaner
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
