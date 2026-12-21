package optimizer

import (
	"fmt"
	"math"
	"sort"
)

const (
	maxCandidatesPerRun = 100000
	maxTransitionsRun   = 15000000
	epsilon             = 1e-8
)

type candidate struct {
	position float64
	access   string
}

type pathState struct {
	valid     bool
	count     int
	field     int
	shape     float64
	previous  int
}

// Generate returns four deterministic alternatives. The selected max-zone is a hard
// constraint; the variants use only preference ratios, not asserted engineering norms.
func Generate(req Request) (Response, error) {
	if err := ValidateRequest(req); err != nil {
		return Response{}, err
	}
	response := Response{SchemaVersion: 1, Variants: make([]VariantResult, 0, len(Strategies))}
	for _, strategy := range Strategies {
		variant := VariantResult{Strategy: strategy, TargetZoneM: req.MaxZoneM * strategy.TargetRatio, Feasible: true}
		for _, run := range req.Runs {
			runResult, err := optimizeRun(req, strategy, run)
			if err != nil {
				runResult = RunResult{
					ID: run.ID, Handle: run.Handle, LengthM: run.LengthM,
					Feasible: false, Error: err.Error(), Points: []Point{}, Zones: []Zone{},
				}
				variant.Feasible = false
				if variant.Error == "" {
					variant.Error = fmt.Sprintf("route %s: %s", run.ID, err.Error())
				}
			}
			variant.Runs = append(variant.Runs, runResult)
			variant.SnapFallback = variant.SnapFallback || runResult.SnapFallback
			variant.TotalLengthM += run.LengthM
			variant.IntermediateCount += runResult.IntermediateCount
			variant.ZoneCount += len(runResult.Zones)
			variant.FieldPointCount += runResult.FieldPointCount
			if runResult.MaxZoneM > variant.MaxZoneM {
				variant.MaxZoneM = runResult.MaxZoneM
			}
		}
		response.Variants = append(response.Variants, variant)
	}
	return response, nil
}

func optimizeRun(req Request, strategy Strategy, run Run) (RunResult, error) {
	target := req.MaxZoneM * strategy.TargetRatio
	if !isFinite(target) || target <= 0 {
		return RunResult{}, fmt.Errorf("недопустимая целевая длина зоны")
	}
	points, err := makeCandidates(req, run, target)
	if err != nil {
		return RunResult{}, err
	}
	if len(points) < 2 {
		return RunResult{}, fmt.Errorf("на трассе нет пригодных позиций для размещения точек")
	}
	states := make([]pathState, len(points))
	states[0] = pathState{valid: true, previous: -1}
	transitions := 0

	for j := 1; j < len(points); j++ {
		for i := j - 1; i >= 0; i-- {
			gap := points[j].position - points[i].position
			if gap > target+epsilon {
				break
			}
			transitions++
			if transitions > maxTransitionsRun {
				return RunResult{}, fmt.Errorf("слишком мелкий шаг поиска на трассе %s; увеличьте stepM", run.ID)
			}
			if !states[i].valid || gap <= epsilon {
				continue
			}
			isIntermediate := j < len(points)-1
			if isIntermediate && i > 0 && gap+epsilon < req.MinGapM {
				continue
			}

			candidateState := states[i]
			candidateState.previous = i
			if isIntermediate {
				candidateState.count++
				if points[j].access == "" {
					candidateState.field++
				}
			}
			ideal := idealGap(run.LengthM, target)
			deviation := (gap - ideal) / ideal
			candidateState.shape += deviation * deviation
			if better(candidateState, states[j], strategy.ID) {
				states[j] = candidateState
			}
		}
	}

	last := len(points) - 1
	if !states[last].valid {
		if req.SnapRadiusM > 0 {
			fallbackRequest := req
			fallbackRequest.SnapRadiusM = 0
			fallbackResult, fallbackErr := optimizeRun(fallbackRequest, strategy, run)
			if fallbackErr == nil {
				fallbackResult.SnapFallback = true
			}
			return fallbackResult, fallbackErr
		}
		return RunResult{}, fmt.Errorf("нет допустимого размещения при целевой зоне %.3f м, минимальном интервале %.3f м и шаге %.3f м", target, req.MinGapM, req.StepM)
	}
	path := []int{last}
	for current := last; current != 0; {
		current = states[current].previous
		if current < 0 {
			return RunResult{}, fmt.Errorf("внутренняя ошибка восстановления плана оптимизатора")
		}
		path = append(path, current)
	}
	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}

	result := RunResult{
		ID: run.ID, Handle: run.Handle, LengthM: run.LengthM, Feasible: true,
		IntermediateCount: states[last].count, Points: []Point{}, Zones: []Zone{},
	}
	station := 0.0
	for index := 1; index < len(path); index++ {
		candidateIndex := path[index]
		to := points[candidateIndex].position
		zoneLength := round3(to - station)
		result.Zones = append(result.Zones, Zone{Index: len(result.Zones) + 1, FromM: round3(station), ToM: round3(to), LengthM: zoneLength})
		if zoneLength > result.MaxZoneM {
			result.MaxZoneM = zoneLength
		}
		if candidateIndex < last {
			p := points[candidateIndex]
			label := fmt.Sprintf("%s-T%02d", run.ID, len(result.Points)+1)
			result.Points = append(result.Points, Point{
				Label: label, StationM: round3(to), PreviousZoneM: zoneLength,
				AccessKind: accessLabel(p.access), AccessPoint: p.access != "",
			})
			if p.access == "" {
				result.FieldPointCount++
			}
		}
		station = to
	}
	if result.MaxZoneM > target+0.001 {
		return RunResult{}, fmt.Errorf("внутренняя проверка: длина зоны превышает целевое ограничение варианта")
	}
	return result, nil
}

func makeCandidates(req Request, run Run, target float64) ([]candidate, error) {
	if run.LengthM/req.StepM > maxCandidatesPerRun {
		return nil, fmt.Errorf("трассе %s требуется более %d точек сетки; увеличьте stepM", run.ID, maxCandidatesPerRun)
	}
	items := []candidate{{position: 0}, {position: run.LengthM}}
	access := append([]AccessPoint(nil), run.AccessPoints...)
	sort.Slice(access, func(i, j int) bool { return access[i].StationM < access[j].StationM })
	for _, point := range access {
		if point.StationM > epsilon && point.StationM < run.LengthM-epsilon {
			items = append(items, candidate{position: point.StationM, access: point.Kind})
		}
	}

	gridCount := int(math.Floor((run.LengthM - epsilon) / req.StepM))
	if gridCount > maxCandidatesPerRun {
		return nil, fmt.Errorf("на трассе %s слишком много точек сетки; увеличьте stepM", run.ID)
	}
	for i := 1; i <= gridCount; i++ {
		position := float64(i) * req.StepM
		if position >= run.LengthM-epsilon {
			break
		}
		nearest := -1
		nearestDistance := req.SnapRadiusM + epsilon
		for k, point := range access {
			distance := math.Abs(position - point.StationM)
			if distance <= nearestDistance {
				nearest, nearestDistance = k, distance
			}
		}
		if nearest >= 0 {
			// An explicitly marked camera/bend replaces nearby free-grid positions.
			continue
		}
		items = append(items, candidate{position: position})
	}

	// Add evenly spaced seed locations for the target limit. This makes a feasible
	// discretized solution available whenever the user constraints permit one.
	zonesNeeded := run.LengthM / target
	if !isFinite(zonesNeeded) || zonesNeeded > maxCandidatesPerRun {
		return nil, fmt.Errorf("для трассы %s требуется слишком много зон; увеличьте maxZoneM", run.ID)
	}
	zoneCount := int(math.Ceil(zonesNeeded - epsilon))
	if zoneCount < 1 {
		zoneCount = 1
	}
	if zoneCount > maxCandidatesPerRun {
		return nil, fmt.Errorf("для трассы %s требуется слишком много зон; увеличьте maxZoneM", run.ID)
	}
	for i := 1; i < zoneCount; i++ {
		position := run.LengthM * float64(i) / float64(zoneCount)
		if position <= epsilon || position >= run.LengthM-epsilon {
			continue
		}
		nearest := -1
		nearestDistance := req.SnapRadiusM + epsilon
		for k, point := range access {
			distance := math.Abs(position - point.StationM)
			if distance <= nearestDistance {
				nearest, nearestDistance = k, distance
			}
		}
		if nearest >= 0 {
			continue
		}
		items = append(items, candidate{position: position})
	}
	if len(items) > 2*maxCandidatesPerRun+len(access)+2 {
		return nil, fmt.Errorf("на трассе %s слишком много кандидатов; увеличьте stepM", run.ID)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].position != items[j].position {
			return items[i].position < items[j].position
		}
		if items[i].access != items[j].access {
			return items[i].access == "chamber"
		}
		return false
	})
	merged := make([]candidate, 0, len(items))
	for _, item := range items {
		if len(merged) == 0 || item.position-merged[len(merged)-1].position > epsilon {
			merged = append(merged, item)
		} else if merged[len(merged)-1].access == "" && item.access != "" {
			merged[len(merged)-1].access = item.access
		}
	}
	if len(merged) > maxCandidatesPerRun {
		return nil, fmt.Errorf("на трассе %s слишком много кандидатов; увеличьте stepM", run.ID)
	}
	return merged, nil
}

func better(a, b pathState, strategy string) bool {
	if !b.valid {
		return true
	}
	if a.count != b.count {
		return a.count < b.count
	}
	if strategy == "access" {
		if a.field != b.field {
			return a.field < b.field
		}
		if math.Abs(a.shape-b.shape) > epsilon {
			return a.shape < b.shape
		}
	} else {
		if math.Abs(a.shape-b.shape) > epsilon {
			return a.shape < b.shape
		}
		if a.field != b.field {
			return a.field < b.field
		}
	}
	return a.previous < b.previous
}

func idealGap(length, limit float64) float64 {
	zones := math.Max(1, math.Ceil(length/limit-epsilon))
	return length / zones
}

func accessLabel(kind string) string {
	switch kind {
	case "chamber":
		return "камера"
	case "bend":
		return "угол"
	default:
		return "грунт — уточнить тип установки"
	}
}

func round3(value float64) float64 { return math.Round(value*1000) / 1000 }
func isFinite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }
