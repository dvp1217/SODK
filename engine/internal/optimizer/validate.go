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
		return fmt.Errorf("поле schemaVersion должно быть равно 1")
	}
	if !positiveFinite(req.MaxZoneM) {
		return fmt.Errorf("maxZoneM должно быть конечным числом больше нуля")
	}
	if !finite(req.MinGapM) || req.MinGapM < 0 {
		return fmt.Errorf("minGapM должно быть конечным числом не меньше нуля")
	}
	if !positiveFinite(req.StepM) {
		return fmt.Errorf("stepM должно быть конечным числом больше нуля")
	}
	if !finite(req.SnapRadiusM) || req.SnapRadiusM < 0 {
		return fmt.Errorf("snapRadiusM должно быть конечным числом не меньше нуля")
	}
	if len(req.Runs) == 0 {
		return fmt.Errorf("необходимо задать хотя бы одну независимую трассу")
	}
	if len(req.Runs) > 1000 {
		return fmt.Errorf("в одном запросе допускается не более 1000 трасс")
	}
	ids, handles := map[string]bool{}, map[string]bool{}
	for i, run := range req.Runs {
		if !safeID.MatchString(run.ID) {
			return fmt.Errorf("runs[%d].id: используйте 1–32 латинских букв, цифр, дефисов или подчёркиваний; первый символ — буква", i)
		}
		if !safeHandle.MatchString(run.Handle) {
			return fmt.Errorf("runs[%d].handle должен быть шестнадцатеричным handle-идентификатором объекта AutoCAD", i)
		}
		if ids[run.ID] {
			return fmt.Errorf("код трассы %q повторяется", run.ID)
		}
		if handles[strings.ToUpper(run.Handle)] {
			return fmt.Errorf("handle-идентификатор AutoCAD %q повторяется", run.Handle)
		}
		ids[run.ID], handles[strings.ToUpper(run.Handle)] = true, true
		if !positiveFinite(run.LengthM) {
			return fmt.Errorf("runs[%d].lengthM должно быть конечным числом больше нуля", i)
		}
		if run.LengthM > 100000 {
			return fmt.Errorf("runs[%d].lengthM превышает пилотное ограничение 100 км", i)
		}
		if len(run.AccessPoints) > 10000 {
			return fmt.Errorf("runs[%d]: слишком много доступных точек", i)
		}
		for j, point := range run.AccessPoints {
			if !finite(point.StationM) || point.StationM < 0 || point.StationM > run.LengthM {
				return fmt.Errorf("runs[%d].accessPoints[%d].stationM выходит за пределы трассы", i, j)
			}
			if point.Kind != "chamber" && point.Kind != "bend" {
				return fmt.Errorf("runs[%d].accessPoints[%d].kind должен быть chamber (камера) или bend (угол)", i, j)
			}
		}
	}
	return nil
}

func finite(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }
func positiveFinite(n float64) bool { return finite(n) && n > 0 }
