package main

type CleanerAPI interface {
	Move(viewer func(string), r Robot, value int64) Robot

	Turn(viewer func(string), r Robot, rotation int64) Robot

	Set(viewer func(string), r Robot, cleanDevice string) (Robot, error)

	Start(viewer func(string), r Robot) (Robot, error)

	Stop(viewer func(string), r Robot) (Robot, error)
}
