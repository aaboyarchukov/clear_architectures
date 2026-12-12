package main

import "errors"

type ErrorCleanDeviceState error

var (
	ErrorAnotherStop  ErrorCleanDeviceState = errors.New("stop is caused another one")
	ErrorAnotherStart ErrorCleanDeviceState = errors.New("start is caused another one")
)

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

var StrToCleaner = map[string]Cleaner{
	"water": WATER,
	"soap":  SOAP,
	"brush": BRUSH,
}
