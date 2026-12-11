package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Move(value int64) {
	const halfTurnDegrees = 180

	angleRad := float64(Rotation) * math.Pi / halfTurnDegrees

	PositionX = PositionX + float64(value)*math.Cos(angleRad)
	PositionY = PositionY + float64(value)*math.Sin(angleRad)

}

func Turn(value int64) {
	Rotation = value
}

func Start() {
	CleanDeviceState = START
}

func Stop() {
	CleanDeviceState = STOP
}

func Set(cleaner string) {
	switch cleaner {
	case "water":
		CleanDevice = WATER
	case "soap":
		CleanDevice = SOAP
	case "brush":
		CleanDevice = BRUSH
	}
}

func StrToInt(value string) int64 {
	result, _ := strconv.Atoi(value)

	return int64(result)
}

const (
	WATER = iota
	SOAP
	BRUSH
)

const (
	START = iota
	STOP
)

var CleanDevice = WATER
var CleanDeviceState = STOP

var PositionX, PositionY float64 = 0, 0
var Rotation int64 = 0

func ProcessCommands(cmds []string) {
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
			fmt.Println("invalid values in command")
			continue
		}

		switch cmd {
		case "move":
			Move(StrToInt(value))
			fmt.Println("POS", "x:", PositionX, "y:", PositionY)
		case "turn":
			Turn(StrToInt(value))
			fmt.Println("ANGEL", Rotation)
		case "set":
			Set(value)
			fmt.Println("STATE", CleanDeviceToString(CleanDevice))
		case "start":
			Start()
			fmt.Println("START WITH", CleanDeviceToString(CleanDevice))
		case "stop":
			Stop()
			fmt.Println("STOP")
		}

	}
}

func CleanDeviceToString(cleanDevice int) string {
	switch cleanDevice {
	case 0:
		return "water"
	case 1:
		return "soap"
	case 2:
		return "brush"
	}

	return ""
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

	ProcessCommands(commands)
}
