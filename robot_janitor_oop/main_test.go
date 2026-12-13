package main

import "testing"

func TestSerializeToCommands(t *testing.T) {
	type fixtureStructure struct {
		commands  []string
		isCorrect bool
	}

	fixtures := []fixtureStructure{
		fixtureStructure{
			commands: []string{
				"move 100",
				"turn -90",
				"set soap",
				"start",
				"move 50",
				"stop",
			},
			isCorrect: true,
		},
		fixtureStructure{
			commands: []string{
				"move 100 ad",
				"turn -90",
				"set 90 soap",
				"start",
				"move",
				"stosdsdp",
			},
			isCorrect: false,
		},
	}
	serializator := NewSerializer()

	for _, fixture := range fixtures {
		_, err := serializator.SerializeToCommands(fixture.commands)

		if err != nil && fixture.isCorrect || err == nil && !fixture.isCorrect {
			t.Error(err)
		}
	}
}
