package main

import (
	"testing"
)

func TestMappedCleanerDevice(t *testing.T) {
	type fixtureStructure struct {
		cleanerDevice string
		isCorrect     bool
	}
	fixtures := []fixtureStructure{
		fixtureStructure{
			"water", true,
		},
		fixtureStructure{
			"soap", true,
		},
		fixtureStructure{
			"brush", true,
		},
		fixtureStructure{
			"asd", false,
		},
		fixtureStructure{
			"sofdsfsfap", false,
		},
		fixtureStructure{
			"brsdsdfush", false,
		},
	}

	for _, fixture := range fixtures {
		_, exist := StrToCleaner[fixture.cleanerDevice]

		if fixture.isCorrect != exist {
			t.Error("mapped with error, invalid values are processing")
		}
	}

}
