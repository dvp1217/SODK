package optimizer

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

type expectedSummary struct {
	Feasible          bool    `json:"feasible"`
	IntermediateCount  int     `json:"intermediateCount"`
	ZoneCount          int     `json:"zoneCount"`
	MaxZoneM           float64 `json:"maxZoneM"`
	FieldPointCount    int     `json:"fieldPointCount"`
}

func TestSampleProjectFixtureMatchesExpectedSummary(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "testproject", "fixtures")
	requestData, err := os.ReadFile(filepath.Join(fixtureDir, "demo-request.json"))
	if err != nil {
		t.Fatal(err)
	}
	expectedData, err := os.ReadFile(filepath.Join(fixtureDir, "expected-summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	var request Request
	if err := json.Unmarshal(requestData, &request); err != nil {
		t.Fatalf("decode demo request: %v", err)
	}
	var expected map[string]expectedSummary
	if err := json.Unmarshal(expectedData, &expected); err != nil {
		t.Fatalf("decode expected summary: %v", err)
	}

	response, err := Generate(request)
	if err != nil {
		t.Fatalf("generate demo project: %v", err)
	}
	if len(response.Variants) != len(expected) {
		t.Fatalf("got %d strategies, expected %d", len(response.Variants), len(expected))
	}
	for _, variant := range response.Variants {
		want, ok := expected[variant.Strategy.ID]
		if !ok {
			t.Fatalf("unexpected strategy %q", variant.Strategy.ID)
		}
		if variant.Feasible != want.Feasible || variant.IntermediateCount != want.IntermediateCount ||
			variant.ZoneCount != want.ZoneCount || variant.FieldPointCount != want.FieldPointCount ||
			math.Abs(variant.MaxZoneM-want.MaxZoneM) > 0.001 {
			t.Errorf("%s summary mismatch: got feasible=%t points=%d zones=%d max=%.3f field=%d; want %+v",
				variant.Strategy.ID, variant.Feasible, variant.IntermediateCount, variant.ZoneCount,
				variant.MaxZoneM, variant.FieldPointCount, want)
		}
		if len(variant.Runs) != len(request.Runs) {
			t.Fatalf("%s returned %d routes, want %d", variant.Strategy.ID, len(variant.Runs), len(request.Runs))
		}
		for _, run := range variant.Runs {
			if !run.Feasible {
				t.Errorf("%s/%s unexpectedly infeasible: %s", variant.Strategy.ID, run.ID, run.Error)
				continue
			}
			if run.MaxZoneM > variant.TargetZoneM+0.001 {
				t.Errorf("%s/%s exceeds target zone: %.3f > %.3f", variant.Strategy.ID, run.ID, run.MaxZoneM, variant.TargetZoneM)
			}
			zoneLength := 0.0
			for _, zone := range run.Zones {
				zoneLength += zone.LengthM
			}
			if math.Abs(zoneLength-run.LengthM) > 0.003 {
				t.Errorf("%s/%s zones total %.3f m, route is %.3f m", variant.Strategy.ID, run.ID, zoneLength, run.LengthM)
			}
			if len(run.Points) != run.IntermediateCount {
				t.Errorf("%s/%s returned %d point records, count says %d", variant.Strategy.ID, run.ID, len(run.Points), run.IntermediateCount)
			}
		}
	}
}

func TestSampleProjectInfeasibleFixtureNeverReturnsPlacement(t *testing.T) {
	fixture := filepath.Join("..", "..", "testproject", "fixtures", "infeasible-request.json")
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var request Request
	if err := json.Unmarshal(data, &request); err != nil {
		t.Fatalf("decode infeasible request: %v", err)
	}
	response, err := Generate(request)
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range response.Variants {
		if variant.Feasible || len(variant.Runs) != 1 {
			t.Errorf("%s should report an infeasible single run", variant.Strategy.ID)
			continue
		}
		if variant.Runs[0].Feasible || variant.Runs[0].Error == "" {
			t.Errorf("%s is missing route-level infeasibility details", variant.Strategy.ID)
		}
		if len(variant.Runs[0].Points) != 0 || len(variant.Runs[0].Zones) != 0 {
			t.Errorf("%s returned partial geometry for an infeasible route", variant.Strategy.ID)
		}
	}
}
