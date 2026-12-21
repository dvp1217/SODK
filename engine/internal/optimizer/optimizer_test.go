package optimizer

import (
	"math"
	"testing"
)

func baseRequest(length float64) Request {
	return Request{
		SchemaVersion: 1,
		MaxZoneM:      250,
		MinGapM:       20,
		StepM:         1,
		SnapRadiusM:   0,
		Runs:          []Run{{ID: "R1", Handle: "A12", LengthM: length}},
	}
}

func variantByID(t *testing.T, response Response, id string) VariantResult {
	t.Helper()
	for _, variant := range response.Variants {
		if variant.Strategy.ID == id {
			return variant
		}
	}
	t.Fatalf("variant %q missing", id)
	return VariantResult{}
}

func TestGenerateDeterministicHardZoneBound(t *testing.T) {
	req := baseRequest(600)
	first, err := Generate(req)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate(req)
	if err != nil {
		t.Fatal(err)
	}
	for i, variant := range first.Variants {
		if !variant.Feasible {
			t.Fatalf("%s unexpectedly infeasible: %s", variant.Strategy.ID, variant.Error)
		}
		if variant.MaxZoneM > req.MaxZoneM+epsilon {
			t.Errorf("%s exceeds hard max zone: %.3f", variant.Strategy.ID, variant.MaxZoneM)
		}
		if len(variant.Runs) != 1 || !variant.Runs[0].Feasible {
			t.Fatalf("bad run result: %+v", variant.Runs)
		}
		if len(variant.Runs[0].Points) != len(second.Variants[i].Runs[0].Points) {
			t.Fatal("same request did not produce deterministic results")
		}
		for j, point := range variant.Runs[0].Points {
			if point != second.Variants[i].Runs[0].Points[j] {
				t.Fatalf("same request changed point position: %+v vs %+v", point, second.Variants[i].Runs[0].Points[j])
			}
		}
	}
}

func TestPrecisionCreatesShorterZonesThanEconomy(t *testing.T) {
	response, err := Generate(baseRequest(600))
	if err != nil {
		t.Fatal(err)
	}
	economy := variantByID(t, response, "economy")
	precision := variantByID(t, response, "precision")
	if precision.MaxZoneM >= economy.MaxZoneM {
		t.Fatalf("precision max zone %.2f should be shorter than economy %.2f", precision.MaxZoneM, economy.MaxZoneM)
	}
	if precision.IntermediateCount <= economy.IntermediateCount {
		t.Fatalf("precision should add points for this fixture: economy=%d precision=%d", economy.IntermediateCount, precision.IntermediateCount)
	}
}

func TestAccessPointsUsedAndPreserved(t *testing.T) {
	req := baseRequest(600)
	req.Runs[0].AccessPoints = []AccessPoint{{StationM: 200, Kind: "chamber"}, {StationM: 400, Kind: "bend"}}
	response, err := Generate(req)
	if err != nil {
		t.Fatal(err)
	}
	variant := variantByID(t, response, "access")
	if !variant.Feasible {
		t.Fatalf("access variant infeasible: %s", variant.Error)
	}
	if variant.FieldPointCount != 0 {
		t.Fatalf("expected access points to satisfy route, field points=%d", variant.FieldPointCount)
	}
	found := map[float64]bool{}
	for _, point := range variant.Runs[0].Points {
		if point.AccessPoint {
			found[point.StationM] = true
		}
	}
	if !found[200] || !found[400] {
		t.Fatalf("explicit access points were not selected: %+v", variant.Runs[0].Points)
	}
}

func TestInfeasibleMinGapIsReportedInsteadOfViolatingZone(t *testing.T) {
	req := baseRequest(100)
	req.MaxZoneM = 30
	req.MinGapM = 40
	response, err := Generate(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range response.Variants {
		if variant.Feasible != variant.Runs[0].Feasible {
			t.Errorf("variant/run feasibility mismatch in %s", variant.Strategy.ID)
		}
		if variant.Runs[0].Error == "" {
			t.Errorf("missing route-level infeasibility reason: %+v", variant.Runs)
		}
		if variant.Runs[0].Feasible && variant.Runs[0].MaxZoneM > variant.TargetZoneM+epsilon {
			t.Errorf("%s exceeded target zone despite constraints: %.2f > %.2f", variant.Strategy.ID, variant.Runs[0].MaxZoneM, variant.TargetZoneM)
		}
	}
}

func TestValidationRejectsUnsafeOrInvalidInputs(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Request)
	}{
		{"nan max zone", func(r *Request) { r.MaxZoneM = math.NaN() }},
		{"bad handle", func(r *Request) { r.Runs[0].Handle = "../out" }},
		{"negative station", func(r *Request) { r.Runs[0].AccessPoints = []AccessPoint{{StationM: -1, Kind: "chamber"}} }},
		{"bad access kind", func(r *Request) { r.Runs[0].AccessPoints = []AccessPoint{{StationM: 1, Kind: "outside"}} }},
		{"duplicate handles", func(r *Request) { r.Runs = append(r.Runs, Run{ID: "R2", Handle: "A12", LengthM: 10}) }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			req := baseRequest(100)
			test.edit(&req)
			if err := ValidateRequest(req); err == nil {
				t.Fatal("expected validation error")
			}
		})
		}
}
