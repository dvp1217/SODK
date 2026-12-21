package docpack

import (
	"fmt"
	"math"
	"strings"

	"github.com/dvp1217/SODK/engine/internal/optimizer"
)

// ProjectData contains user-confirmed title block and engineering inputs used to
// fill the document pack. Empty values remain visibly unfilled in the report.
type ProjectData struct {
	SchemaVersion int                 `json:"schemaVersion"`
	ProjectTitle  string              `json:"projectTitle"`
	Object        string              `json:"object"`
	Customer      string              `json:"customer"`
	Site          string              `json:"site"`
	DocumentCode  string              `json:"documentCode"`
	Stage         string              `json:"stage"`
	Revision      string              `json:"revision"`
	IssueDate     string              `json:"issueDate"`
	Organization  string              `json:"organization"`
	Designer      string              `json:"designer"`
	Checker       string              `json:"checker"`
	Approver      string              `json:"approver"`
	DesignBasis   []string            `json:"designBasis,omitempty"`
	RouteDetails  []RouteDetail       `json:"routeDetails,omitempty"`
	Equipment     []EquipmentItem     `json:"equipment,omitempty"`
	Cables        []CableItem         `json:"cables,omitempty"`
	Connections   []Connection        `json:"connections,omitempty"`
	Installations []InstallationItem  `json:"installations,omitempty"`
	Commissioning []CommissioningItem `json:"commissioning,omitempty"`
}

type RouteDetail struct {
	RouteID       string `json:"routeId"`
	StartNode     string `json:"startNode"`
	EndNode       string `json:"endNode"`
	Network       string `json:"network"`
	SignalCircuit string `json:"signalCircuit"`
	SensorType    string `json:"sensorType"`
	Notes         string `json:"notes,omitempty"`
}

type EquipmentItem struct {
	Mark         string  `json:"mark"`
	Name         string  `json:"name"`
	Manufacturer string  `json:"manufacturer"`
	Model        string  `json:"model"`
	Unit         string  `json:"unit"`
	Quantity     float64 `json:"quantity"`
	Notes        string  `json:"notes,omitempty"`
}

type CableItem struct {
	Mark            string  `json:"mark"`
	Designation     string  `json:"designation"`
	Cores           string  `json:"cores"`
	CrossSectionMM2 float64 `json:"crossSectionMm2"`
	LengthM         float64 `json:"lengthM"`
	From            string  `json:"from"`
	To              string  `json:"to"`
	Notes           string  `json:"notes,omitempty"`
}

type Connection struct {
	Circuit   string `json:"circuit"`
	Sequence  int    `json:"sequence"`
	From      string `json:"from"`
	To        string `json:"to"`
	CableMark string `json:"cableMark"`
	Core      string `json:"core"`
	Notes     string `json:"notes,omitempty"`
}

type InstallationItem struct {
	Mark         string  `json:"mark"`
	Type         string  `json:"type"`
	Manufacturer string  `json:"manufacturer"`
	Model        string  `json:"model"`
	RouteID      string  `json:"routeId"`
	StationM     float64 `json:"stationM"`
	Dimensions   string  `json:"dimensions"`
	Foundation   string  `json:"foundation"`
	Unit         string  `json:"unit"`
	Quantity     float64 `json:"quantity"`
	Notes        string  `json:"notes,omitempty"`
}

type CommissioningItem struct {
	Number             string `json:"number"`
	Operation          string `json:"operation"`
	AcceptanceCriteria string `json:"acceptanceCriteria"`
	Reference          string `json:"reference"`
	Responsible        string `json:"responsible"`
}

// ValidateProjectData checks referential consistency without asserting that a
// document is engineering-complete or compliant with any particular standard.
func ValidateProjectData(data ProjectData, req optimizer.Request) error {
	if data.SchemaVersion != 0 && data.SchemaVersion != 1 {
		return fmt.Errorf("версия файла исходных данных должна быть 1")
	}
	routes := make(map[string]optimizer.Run, len(req.Runs))
	for _, route := range req.Runs {
		routes[route.ID] = route
	}
	for i, detail := range data.RouteDetails {
		if _, ok := routes[detail.RouteID]; !ok {
			return fmt.Errorf("routeDetails[%d]: неизвестный код трассы %q", i, detail.RouteID)
		}
	}
	equipmentMarks := make(map[string]bool, len(data.Equipment))
	for i, item := range data.Equipment {
		if strings.TrimSpace(item.Mark) == "" {
			return fmt.Errorf("equipment[%d]: не задана марка позиции", i)
		}
		if equipmentMarks[item.Mark] {
			return fmt.Errorf("equipment[%d]: марка %q повторяется", i, item.Mark)
		}
		if !finiteNonNegative(item.Quantity) {
			return fmt.Errorf("equipment[%d]: количество должно быть конечным числом не меньше нуля", i)
		}
		equipmentMarks[item.Mark] = true
	}
	cableMarks := make(map[string]bool, len(data.Cables))
	for i, item := range data.Cables {
		if strings.TrimSpace(item.Mark) == "" {
			return fmt.Errorf("cables[%d]: не задана марка кабеля", i)
		}
		if cableMarks[item.Mark] {
			return fmt.Errorf("cables[%d]: марка %q повторяется", i, item.Mark)
		}
		if !finiteNonNegative(item.CrossSectionMM2) || !finiteNonNegative(item.LengthM) {
			return fmt.Errorf("cables[%d]: сечение и длина должны быть конечными числами не меньше нуля", i)
		}
		cableMarks[item.Mark] = true
	}
	for i, link := range data.Connections {
		if link.Sequence < 0 {
			return fmt.Errorf("connections[%d]: номер последовательности не может быть отрицательным", i)
		}
		if link.CableMark != "" && !cableMarks[link.CableMark] {
			return fmt.Errorf("connections[%d]: кабель %q отсутствует в перечне кабелей", i, link.CableMark)
		}
	}
	for i, item := range data.Installations {
		route, ok := routes[item.RouteID]
		if item.RouteID != "" && !ok {
			return fmt.Errorf("installations[%d]: неизвестный код трассы %q", i, item.RouteID)
		}
		if !finiteNonNegative(item.StationM) || (ok && item.StationM > route.LengthM) {
			return fmt.Errorf("installations[%d]: пикетаж должен находиться в пределах трассы", i)
		}
		if !finiteNonNegative(item.Quantity) {
			return fmt.Errorf("installations[%d]: количество должно быть конечным числом не меньше нуля", i)
		}
	}
	for i, item := range data.Commissioning {
		if strings.TrimSpace(item.Operation) == "" {
			return fmt.Errorf("commissioning[%d]: не задано контрольное действие", i)
		}
	}
	return nil
}

func finiteNonNegative(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) && n >= 0 }
