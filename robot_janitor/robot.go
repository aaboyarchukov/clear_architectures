package main

type Handler func(args Command) error

var handlers = map[Command]Handler{}

type Robot struct {
	position         int
	rotation         int
	cleanDevice      Cleaner
	cleanDeviceState CleanDeviceState
}

func NewRobot() *Robot {
	robot := &Robot{}

	// for default
	robot.Set(WATER)

	return robot
}

func (r *Robot) RunCmd(cmd Command) error {
	return handlers[cmd](cmd)
}

func (r *Robot) Move(value int) error {
	r.position += value

	return nil
}

func (r *Robot) Turn(rotation int) error {
	r.rotation += rotation

	return nil
}

func (r *Robot) Set(cleanDevice Cleaner) {
	r.cleanDevice = cleanDevice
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

func (r *Robot) isCleaningStart() bool {
	return r.cleanDeviceState == CleanDeviceON
}

func (r *Robot) setStartDeviceState() {
	r.cleanDeviceState = CleanDeviceON
}

func (r *Robot) setStopDeviceState() {
	r.cleanDeviceState = CleanDeviceOFF
}
