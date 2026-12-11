package main

type CommandDef string

const (
	MOVE_CMD  CommandDef = "move"
	SET_CMD   CommandDef = "set"
	TURN_CMD  CommandDef = "turn"
	START_CMD CommandDef = "start"
	STOP_CMD  CommandDef = "stop"
)

var StrToCmd = map[string]CommandDef{
	"move":  MOVE_CMD,
	"set":   SET_CMD,
	"turn":  TURN_CMD,
	"start": START_CMD,
	"stop":  STOP_CMD,
}

type Command struct {
	cmd   string
	value string
}
