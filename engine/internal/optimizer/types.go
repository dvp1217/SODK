package optimizer

// Request is the JSON contract shared by the Go engine and the AutoCAD bridge.
// Distances are explicit metres; drawing units are converted by the AutoLISP adapter.
type Request struct {
	SchemaVersion int      `json:"schemaVersion"`
	MaxZoneM      float64  `json:"maxZoneM"`
	MinGapM       float64  `json:"minGapM"`
	StepM         float64  `json:"stepM"`
	SnapRadiusM   float64  `json:"snapRadiusM"`
	Runs          []Run    `json:"runs"`
}

type Run struct {
	ID           string        `json:"id"`
	Handle       string        `json:"handle"`
	LengthM      float64       `json:"lengthM"`
	AccessPoints []AccessPoint `json:"accessPoints,omitempty"`
}

type AccessPoint struct {
	StationM float64 `json:"stationM"`
	Kind     string  `json:"kind"` // chamber or bend; manually identified in the drawing
}

type Strategy struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	TargetRatio float64 `json:"targetRatio"`
	Preference  string  `json:"preference"`
}

type Point struct {
	Label       string  `json:"label"`
	StationM    float64 `json:"stationM"`
	PreviousZoneM float64 `json:"previousZoneM"`
	AccessKind  string  `json:"accessKind"`
	AccessPoint bool    `json:"accessPoint"`
}

type Zone struct {
	Index   int     `json:"index"`
	FromM   float64 `json:"fromM"`
	ToM     float64 `json:"toM"`
	LengthM float64 `json:"lengthM"`
}

type RunResult struct {
	ID                string  `json:"id"`
	Handle            string  `json:"handle"`
	LengthM           float64 `json:"lengthM"`
	Feasible          bool    `json:"feasible"`
	SnapFallback      bool    `json:"snapFallback"`
	Error             string  `json:"error,omitempty"`
	IntermediateCount int     `json:"intermediateCount"`
	MaxZoneM          float64 `json:"maxZoneM"`
	FieldPointCount   int     `json:"fieldPointCount"`
	Points            []Point `json:"points"`
	Zones             []Zone  `json:"zones"`
}

type VariantResult struct {
	Strategy          Strategy     `json:"strategy"`
	TargetZoneM       float64      `json:"targetZoneM"`
	Feasible          bool         `json:"feasible"`
	SnapFallback      bool         `json:"snapFallback"`
	Error             string       `json:"error,omitempty"`
	TotalLengthM      float64      `json:"totalLengthM"`
	IntermediateCount int          `json:"intermediateCount"`
	ZoneCount         int          `json:"zoneCount"`
	MaxZoneM          float64      `json:"maxZoneM"`
	FieldPointCount   int          `json:"fieldPointCount"`
	Runs              []RunResult  `json:"runs"`
}

type Response struct {
	SchemaVersion int             `json:"schemaVersion"`
	Variants      []VariantResult `json:"variants"`
}

var Strategies = []Strategy{
	{ID: "economy", Name: "Экономичный", TargetRatio: 1.0, Preference: "минимум промежуточных точек, затем доступные места"},
	{ID: "balanced", Name: "Сбалансированный", TargetRatio: 0.8, Preference: "зоны не длиннее 80% заданного предела"},
	{ID: "precision", Name: "Короткие зоны", TargetRatio: 0.6, Preference: "зоны не длиннее 60% заданного предела"},
	{ID: "access", Name: "Доступные места", TargetRatio: 1.0, Preference: "минимум точек, при равном числе — камеры/углы прежде грунтовых точек"},
}
