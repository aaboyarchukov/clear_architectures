package main

type Client struct {
	CleanerAPI
}

type CleanerAPI interface {
	Move(viewer func(string), value int64) Robot

	Turn(viewer func(string), rotation int64) Robot

	Set(viewer func(string), cleanDevice string) (Robot, error)

	Start(viewer func(string)) (Robot, error)

	Stop(viewer func(string)) (Robot, error)
}

func NewClient(implementation CleanerAPI) *Client {
	return &Client{
		implementation,
	}
}
