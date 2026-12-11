package main

import (
	"errors"
	"math"
)

type ErrorMover error

var (
	ErrorMoveAfterStartClean      ErrorMover = errors.New("move robot before stop cleaning")
	ErrorSetDeviceAfterStartClean ErrorMover = errors.New("set clean device before stop cleaning")
)

type Handler func(args Command) error

var handlers = map[Command]Handler{}

type Point struct {
	x float64
	y float64
}

type Robot struct {
	position         Point
	rotation         int
	cleanDevice      Cleaner
	cleanDeviceState CleanDeviceState
}

func NewRobot() *Robot {
	robot := &Robot{
		position: Point{
			x: 0,
			y: 0,
		},
		rotation: 0,
	}

	// for default
	robot.Set(WATER)

	return robot
}

func (r *Robot) RunCmd(cmd Command) error {
	return handlers[cmd](cmd)
}

func (r *Robot) Move(value int) error {
	const halfTurnDegrees = 180

	if r.isCleaningStart() {
		return ErrorMoveAfterStartClean
	}

	angleRad := float64(r.rotation) * math.Pi / halfTurnDegrees

	r.position = Point{
		x: r.position.x + float64(value)*math.Cos(angleRad),
		y: r.position.y + float64(value)*math.Sin(angleRad),
	}

	return nil
}

func (r *Robot) Turn(rotation int) error {
	if r.isCleaningStart() {
		return ErrorMoveAfterStartClean
	}

	r.rotation += rotation

	return nil
}

func (r *Robot) Set(cleanDevice Cleaner) error {
	if r.isCleaningStart() {
		return ErrorMoveAfterStartClean
	}

	r.cleanDevice = cleanDevice

	return nil
}

func (r *Robot) Start() error {
	if r.isCleaningStart() {
		return ErrorAnotherStart
	}

	r.setStartDeviceState()

	return nil
}

func (r *Robot) Stop() error {
	if !r.isCleaningStart() {
		return ErrorAnotherStop
	}

	r.setStopDeviceState()

	return nil
}

func (r *Robot) GetPosition() Point {
	return r.position
}

func (r *Robot) GetRotation() int {
	return r.rotation
}

func (r *Robot) GetCleanDeviceState() CleanDeviceState {
	return r.cleanDeviceState
}

func (r *Robot) GetCleanDevice() Cleaner {
	return r.cleanDevice
}

func (r *Robot) isCleaningStart() bool {
	return r.cleanDeviceState == CleanDeviceON
}

func (r *Robot) setStartDeviceState() {
	r.cleanDeviceState = CleanDeviceON
}

func (r *Robot) setStopDeviceState() {
	r.cleanDeviceState = CleanDeviceOFF
}
