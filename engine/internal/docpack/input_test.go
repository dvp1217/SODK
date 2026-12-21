package docpack

import (
	"strings"
	"testing"

	"github.com/dvp1217/SODK/engine/internal/optimizer"
)

func completeProjectData() ProjectData {
	return ProjectData{
		SchemaVersion: 1,
		ProjectTitle:  "Проект СОДК",
		Object:        "Объект 1",
		Customer:      "Заказчик",
		Site:          "Казань",
		DocumentCode:  "СОДК-01",
		Stage:         "Р",
		Revision:      "0",
		IssueDate:     "2026-12-21",
		Organization:  "Проектная организация",
		Designer:      "Иванов И.И.",
		Checker:       "Петров П.П.",
		Approver:      "Сидоров С.С.",
		DesignBasis:   []string{"Задание заказчика №1"},
		RouteDetails: []RouteDetail{{
			RouteID: "R1", StartNode: "Колодец К1", EndNode: "Колодец К2",
			Network: "Трасса 1", SignalCircuit: "Шлейф 1", SensorType: "Трубный датчик",
		}},
		Equipment: []EquipmentItem{{
			Mark: "У1", Name: "Устройство контроля", Manufacturer: "Изготовитель",
			Model: "Модель 1", Unit: "шт.", Quantity: 1,
		}},
		Cables: []CableItem{{
			Mark: "КЛ1", Designation: "Кабель сигнальный", Cores: "2×0,5",
			CrossSectionMM2: 0.5, LengthM: 75, From: "У1", To: "К2",
		}},
		Connections: []Connection{{
			Circuit: "Шлейф 1", Sequence: 1, From: "У1", To: "К2", CableMark: "КЛ1", Core: "1",
		}},
		Installations: []InstallationItem{{
			Mark: "К1", Type: "Ковер", Manufacturer: "Изготовитель", Model: "Модель К",
			RouteID: "R1", StationM: 30, Dimensions: "400×400 мм", Foundation: "Основание по проекту",
			Unit: "шт.", Quantity: 1,
		}},
		Commissioning: []CommissioningItem{{
			Number: "1", Operation: "Проверить шлейф", AcceptanceCriteria: "По паспорту изделия",
			Reference: "Руководство изготовителя", Responsible: "ПНР",
		}},
	}
}

func TestCompletedProjectDataFillsDossierSections(t *testing.T) {
	request := optimizer.Request{
		SchemaVersion: 1, MaxZoneM: 30, MinGapM: 1, StepM: 1,
		Runs: []optimizer.Run{{ID: "R1", Handle: "A1", LengthM: 60}},
	}
	response, err := optimizer.Generate(request)
	if err != nil {
		t.Fatal(err)
	}
	project := completeProjectData()
	project.ProjectTitle = `<проект>`
	data, err := GenerateHTML(request, response, "balanced", project)
	if err != nil {
		t.Fatal(err)
	}
	report := string(data)
	for _, expected := range []string{
		"&lt;проект&gt;", "Заказчик", "Иванов И.И.", "Задание заказчика №1",
		"Колодец К1", "Модель 1", "2×0,5", "Шлейф 1", "КЛ1 · жила 1",
		"Основание по проекту", "Проверить шлейф", "class=\"wire\"",
	} {
		if !strings.Contains(report, expected) {
			t.Errorf("filled dossier does not contain %q", expected)
		}
	}
	if strings.Contains(report, "<script>") {
		t.Fatal("project strings must be HTML escaped")
	}
}

func TestProjectDataRejectsUnknownRouteAndCableReference(t *testing.T) {
	request := optimizer.Request{
		SchemaVersion: 1, MaxZoneM: 50, StepM: 1,
		Runs: []optimizer.Run{{ID: "R1", Handle: "A1", LengthM: 60}},
	}
	project := completeProjectData()
	project.RouteDetails[0].RouteID = "R404"
	if err := ValidateProjectData(project, request); err == nil {
		t.Fatal("unknown route reference must be rejected")
	}
	project = completeProjectData()
	project.Connections[0].CableMark = "КЛ404"
	if err := ValidateProjectData(project, request); err == nil {
		t.Fatal("unknown cable reference must be rejected")
	}
}
