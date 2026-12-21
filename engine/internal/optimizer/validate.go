package optimizer

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

var safeID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,31}$`)
var safeHandle = regexp.MustCompile(`^[A-Fa-f0-9]{1,16}$`)

func ValidateRequest(req Request) error {
	if req.SchemaVersion != 1 {
		return fmt.Errorf("schemaVersion must be 1")
	}
	if !positiveFinite(req.MaxZoneM) {
		return fmt.Errorf("maxZoneM must be a finite number greater than zero")
	}
	if !finite(req.MinGapM) || req.MinGapM < 0 {
		return fmt.Errorf("minGapM must be a finite number greater than or equal to zero")
	}
	if !positiveFinite(req.StepM) {
		return fmt.Errorf("stepM must be a finite number greater than zero")
	}
	if !finite(req.SnapRadiusM) || req.SnapRadiusM < 0 {
		return fmt.Errorf("snapRadiusM must be a finite number greater than or equal to zero")
	}
	if len(req.Runs) == 0 {
		return fmt.Errorf("at least one independent route is required")
	}
	if len(req.Runs) > 1000 {
		return fmt.Errorf("at most 1000 routes can be processed in one request")
	}
	ids, handles := map[string]bool{}, map[string]bool{}
	for i, run := range req.Runs {
		if !safeID.MatchString(run.ID) {
			return fmt.Errorf("runs[%d].id must use 1-32 ASCII letters, digits, underscore or hyphen and start with a letter", i)
		}
		if !safeHandle.MatchString(run.Handle) {
			return fmt.Errorf("runs[%d].handle must be a hexadecimal AutoCAD entity handle", i)
		}
		if ids[run.ID] {
			return fmt.Errorf("duplicate route id %q", run.ID)
		}
		if handles[strings.ToUpper(run.Handle)] {
			return fmt.Errorf("duplicate AutoCAD handle %q", run.Handle)
		}
		ids[run.ID], handles[strings.ToUpper(run.Handle)] = true, true
		if !positiveFinite(run.LengthM) {
			return fmt.Errorf("runs[%d].lengthM must be a finite number greater than zero", i)
		}
		if run.LengthM > 100000 {
			return fmt.Errorf("runs[%d].lengthM exceeds the 100 km pilot limit", i)
		}
		if len(run.AccessPoints) > 10000 {
			return fmt.Errorf("runs[%d] has too many access points", i)
		}
		for j, point := range run.AccessPoints {
			if !finite(point.StationM) || point.StationM < 0 || point.StationM > run.LengthM {
				return fmt.Errorf("runs[%d].accessPoints[%d].stationM is outside the route", i, j)
			}
			if point.Kind != "chamber" && point.Kind != "bend" {
				return fmt.Errorf("runs[%d].accessPoints[%d].kind must be chamber or bend", i, j)
			}
		}
	}
	return nil
}

func finite(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }
func positiveFinite(n float64) bool { return finite(n) && n > 0 }
