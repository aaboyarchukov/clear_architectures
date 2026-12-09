package main

type ErrorCleanDeviceState error

type CleanDeviceState int

const (
	CleanDeviceON CleanDeviceState = iota
	CleanDeviceOFF
)

type Cleaner string

func (c Cleaner) toString() string {
	return string(c)
}

const (
	WATER Cleaner = "water"
	SOAP  Cleaner = "soap"
	BRUSH Cleaner = "brush"
)

type Mover interface {

	// commands:
	Move(value int) error
	Turn(rotation int) error
	Set(cleanDevice Cleaner)
	Start() error
	Stop() error
}

type Robot struct {
	position         int
	rotation         int
	cleanDevice      Cleaner
	cleanDeviceState CleanDeviceState
}

type Command struct {
	cmd   string
	value string
}

func (c *Command) Serialize() {

}

func readCommands([]string) {

}

func main() {
	commands := make([]string, 0)

	readCommands(commands)

}
