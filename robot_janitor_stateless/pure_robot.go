package main

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrorMoveAfterStartClean = errors.New("move after start")
	ErrorAnotherStart        = errors.New("start with start")
	ErrorAnotherStop         = errors.New("stop with stop")
	ErrorSetCleanDevice      = errors.New("another clean device set")
)

type CleanDevice int

const (
	WATER CleanDevice = iota
	SOAP
	BRUSH
)

type CleanState int

const (
	START_CLEAN CleanState = iota
	STOP_CLEAN
)

type Point struct {
	x float64
	y float64
}

type Robot struct {
	position         Point
	rotation         int64
	cleanDevice      CleanDevice
	cleanDeviceState CleanState
}

func NewRobot(
	position Point,
	rotation int64,
	cleanDevice CleanDevice,
	cleanState CleanState,
) Robot {
	robot := Robot{
		position:         position,
		rotation:         rotation,
		cleanDevice:      cleanDevice,
		cleanDeviceState: cleanState,
	}

	return robot
}

func (r Robot) InvokeCmds(printMessage printFunc, cmds []Command) (cleaner CleanerAPI) {
	var cmdError error

	for _, cmd := range cmds {
		switch cmd.cmd {
		case MOVE:
			cleaner = r.Move(printMessage, StrToInt(cmd.value))
		case TURN:
			cleaner = r.Turn(printMessage, StrToInt(cmd.value))
		case SET:
			cleaner, cmdError = r.Set(printMessage, cmd.value)
		case START:
			cleaner, cmdError = r.Start(printMessage)
		case STOP:
			cleaner, cmdError = r.Stop(printMessage)
		case ERR:
			fmt.Println(ErrorWrongCMD.Error())
		}

		if cmdError != nil {
			fmt.Println(cmdError.Error())
		}
	}

	return cleaner
}

func (r Robot) Move(viewer printFunc, value int64) Robot {
	const halfTurnDegrees = 180

	angleRad := float64(r.rotation) * math.Pi / halfTurnDegrees
	position := Point{
		x: r.position.x + float64(value)*math.Cos(angleRad),
		y: r.position.y + float64(value)*math.Sin(angleRad),
	}
	robot := NewRobot(
		position,
		r.rotation,
		r.cleanDevice,
		r.cleanDeviceState,
	)

	viewer("POS", " x: ", robot.position.x, " y: ", robot.position.y)

	return robot
}

func (r Robot) Turn(viewer printFunc, rotation int64) Robot {
	new_rotation := r.rotation + rotation
	robot := NewRobot(
		r.position,
		new_rotation,
		r.cleanDevice,
		r.cleanDeviceState,
	)

	viewer("ANGEL", robot.rotation)

	return robot
}

func (r Robot) Set(viewer printFunc, cleanDevice string) (Robot, error) {
	if r.cleanDeviceState == STOP_CLEAN {
		return Robot{}, ErrorMoveAfterStartClean
	}

	var device CleanDevice

	switch cleanDevice {
	case "water":
		device = WATER
	case "soap":
		device = SOAP
	case "brush":
		device = BRUSH
	}

	robot := NewRobot(
		r.position,
		r.rotation,
		device,
		r.cleanDeviceState,
	)

	viewer("STATE ", cleanDevice)

	return robot, nil
}

func (r Robot) Start(viewer printFunc) (Robot, error) {
	if r.cleanDeviceState == START_CLEAN {
		return Robot{}, ErrorAnotherStart
	}

	robot := NewRobot(
		r.position,
		r.rotation,
		r.cleanDevice,
		START_CLEAN,
	)

	var strCleanDevice string

	switch r.cleanDevice {
	case WATER:
		strCleanDevice = "water"
	case BRUSH:
		strCleanDevice = "brush"
	case SOAP:
		strCleanDevice = "soap"
	}

	viewer("START WITH ", strCleanDevice)

	return robot, nil
}

func (r Robot) Stop(viewer printFunc) (Robot, error) {
	if r.cleanDeviceState == STOP_CLEAN {
		return Robot{}, ErrorAnotherStop
	}

	robot := NewRobot(
		r.position,
		r.rotation,
		r.cleanDevice,
		STOP_CLEAN,
	)

	viewer("STOP")

	return robot, nil
}
