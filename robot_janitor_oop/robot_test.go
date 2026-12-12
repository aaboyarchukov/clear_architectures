package main

import (
	"math"
	"testing"
)

func TestMove(t *testing.T) {
	type fixtureStructure struct {
		values []int64
	}

	fixtures := []fixtureStructure{
		fixtureStructure{
			values: []int64{1, 2, 3, 4, 5, 6},
		},
	}

	robot := NewRobot()

	for _, fixture := range fixtures {
		for _, val := range fixture.values {
			lastPosition := robot.GetPosition()
			err := robot.Move(val)

			if err != nil {
				t.Error(err)
			}

			targetPosition := robot.GetPosition()

			dx := targetPosition.x - lastPosition.x
			dy := targetPosition.y - lastPosition.y
			distance := math.Hypot(dx, dy)
			want := math.Abs(float64(val))

			diff := math.Abs(distance - want)
			if diff > 1e-9 {
				t.Error(
					"move work incorrect",
					diff,
					"last position:",
					lastPosition,
					"target position:",
					targetPosition,
				)
			}
		}
	}
}

func TestSet(t *testing.T) {

}

func TestTurn(t *testing.T) {

}

func TestStartAndStop(t *testing.T) {
	type fixtureStructure struct {
		action bool
		result CleanDeviceState
	}

	fixtures := []fixtureStructure{
		fixtureStructure{
			action: true,
			result: CleanDeviceON,
		},

		fixtureStructure{
			action: false,
			result: CleanDeviceOFF,
		},
		fixtureStructure{
			action: true,
			result: CleanDeviceON,
		},

		fixtureStructure{
			action: false,
			result: CleanDeviceOFF,
		},
	}

	robot := NewRobot()

	for _, fixture := range fixtures {
		if fixture.action {
			robot.Start()
		}

		if !fixture.action {
			robot.Stop()
		}

		if robot.GetCleanDeviceState() != fixture.result {
			t.Error("start or stop work incorrect")
		}
	}
}
