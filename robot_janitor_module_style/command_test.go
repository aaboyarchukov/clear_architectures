package main

import (
	"testing"
)

func TestMappedCmd(t *testing.T) {
	type fixtureStructure struct {
		cmd       string
		isCorrect bool
	}
	fixtures := []fixtureStructure{
		fixtureStructure{
			"move", true,
		},
		fixtureStructure{
			"set", true,
		},
		fixtureStructure{
			"turn", true,
		},
		fixtureStructure{
			"start", true,
		},
		fixtureStructure{
			"stop", true,
		},
		fixtureStructure{
			"brsdsdfush", false,
		},
		fixtureStructure{
			"brsdsdfsdfssdfush", false,
		},
		fixtureStructure{
			"asddsd", false,
		},
		fixtureStructure{
			"brssdsdsdfush", false,
		},
	}

	for _, fixture := range fixtures {
		_, exist := StrToCmd[fixture.cmd]

		if fixture.isCorrect != exist {
			t.Error("mapped with error, invalid values are processing")
		}
	}
}
