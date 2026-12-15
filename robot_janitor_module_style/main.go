package main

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

func main() {
	commands := []string{
		"move 100",
		"turn -90",
		"set soap",
		"start",
		"move 50",
		"stop",
	}

	robot := NewRobot()
	manager := NewManager(robot)

	gameEngine := NewEngine(manager)

	serializer := NewSerializer()
	domainCommands, err := serializer.SerializeToCommands(commands)

	if err != nil {
		panic(err.Error())
	}

	for _, cmd := range domainCommands {
		gameEngine.Process(cmd).Monitoring()
	}

}
