package optimizer

import (
	"math"
	"testing"
)

func TestCandidateCapWithLargeMinGapDoesNotPanic(t *testing.T) {
	req := baseRequest(600)
	req.MinGapM = 300
	response, err := Generate(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range response.Variants {
		if variant.Feasible {
			t.Fatalf("expected infeasible route, got %+v", variant)
		}
	}
}

func TestOverflowingDistanceRatioIsReported(t *testing.T) {
	req := baseRequest(100000)
	req.MaxZoneM = math.SmallestNonzeroFloat64
	response, err := Generate(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range response.Variants {
		if variant.Feasible {
			t.Fatalf("expected all strategies to be infeasible")
		}
	}
}

func TestSnapRemovalFallsBackWhenItBlocksFeasiblePlacement(t *testing.T) {
	req := baseRequest(100)
	req.MaxZoneM = 20
	req.MinGapM = 12
	req.StepM = 25
	req.SnapRadiusM = 10
	req.Runs[0].AccessPoints = []AccessPoint{{StationM: 45, Kind: "chamber"}}

	response, err := Generate(req)
	if err != nil {
		t.Fatal(err)
	}
	economy := variantByID(t, response, "economy")
	if !economy.Feasible {
		t.Fatalf("expected fallback to find a feasible unsnapped placement: %s", economy.Error)
	}
	if !economy.SnapFallback || !economy.Runs[0].SnapFallback {
		t.Fatal("fallback use must be reported at both variant and route level")
	}
	if economy.MaxZoneM > economy.TargetZoneM+0.001 {
		t.Fatalf("fallback placement violates max zone: %.3f > %.3f", economy.MaxZoneM, economy.TargetZoneM)
	}
	points := economy.Runs[0].Points
	for i := 1; i < len(points); i++ {
		if points[i].StationM-points[i-1].StationM < req.MinGapM-0.001 {
			t.Fatalf("fallback violates minimum new-point spacing: %+v", points)
		}
	}
}
