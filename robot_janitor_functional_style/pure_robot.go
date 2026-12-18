package main

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrorMoveAfterStartClean = errors.New("")
	ErrorAnotherStart        = errors.New("")
	ErrorAnotherStop         = errors.New("")
	ErrorSetCleanDevice      = errors.New("")
)

type CleanDevice int

const (
	WATER CleanDevice = iota
	SOAP
	BRUSH
)

type CleanState int

const (
	START CleanState = iota
	STOP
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

func (r Robot) Move(viewer func(string), value int64) Robot {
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

	viewer("POS" + " x: " + fmt.Sprintf("%f", robot.position.x) + " y: " + fmt.Sprintf("%f", robot.position.y))

	return robot
}

func (r Robot) Turn(viewer func(string), rotation int64) Robot {
	new_rotation := r.rotation + rotation
	robot := NewRobot(
		r.position,
		new_rotation,
		r.cleanDevice,
		r.cleanDeviceState,
	)

	viewer("ANGEL" + fmt.Sprintf(" %d", robot.rotation))

	return robot
}

func (r Robot) Set(viewer func(string), cleanDevice string) (Robot, error) {
	if r.cleanDeviceState == STOP {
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

	viewer("STATE " + cleanDevice)

	return robot, nil
}

func (r Robot) Start(viewer func(string)) (Robot, error) {
	if r.cleanDeviceState == START {
		return Robot{}, ErrorAnotherStart
	}

	robot := NewRobot(
		r.position,
		r.rotation,
		r.cleanDevice,
		START,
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

	viewer("START WITH " + strCleanDevice)

	return robot, nil
}

func (r Robot) Stop(viewer func(string)) (Robot, error) {
	if r.cleanDeviceState == STOP {
		return Robot{}, ErrorAnotherStop
	}

	robot := NewRobot(
		r.position,
		r.rotation,
		r.cleanDevice,
		STOP,
	)

	viewer("STOP")

	return robot, nil
}
