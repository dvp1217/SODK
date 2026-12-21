package docpack

import (
	"strings"
	"testing"

	"github.com/dvp1217/SODK/engine/internal/optimizer"
)

func TestDraftDossierIncludesPlansSchedulesAndMissingInputWarnings(t *testing.T) {
	request := optimizer.Request{
		SchemaVersion: 1,
		MaxZoneM:      250,
		MinGapM:       30,
		StepM:         1,
		SnapRadiusM:   5,
		Runs: []optimizer.Run{{
			ID: "R1", Handle: "A101", LengthM: 600,
			AccessPoints: []optimizer.AccessPoint{
				{StationM: 200, Kind: "chamber"},
				{StationM: 400, Kind: "chamber"},
			},
		}},
	}
	response, err := optimizer.Generate(request)
	if err != nil {
		t.Fatal(err)
	}
	data, err := GenerateHTML(request, response, "balanced", ProjectData{})
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, expected := range []string{
		"ЧЕРНОВИК — НЕ ДЛЯ СТРОИТЕЛЬСТВА",
		"Состав комплекта и общие данные",
		"Сравнение вариантов размещения",
		"Схема контрольных точек",
		"Ведомость контрольных точек и зон",
		"Схема электрических соединений",
		"Нет исходных назначений",
		"R1-T01",
		"200.000",
		"400.000",
		"не подтверждает соответствие нормам",
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("draft dossier missing expected text %q", expected)
		}
	}
	if strings.Contains(html, "Энергопрогресс") || strings.Contains(html, "Татэнерго") {
		t.Fatal("report must not copy client-specific information from the reference PDF")
	}
}

func TestDossierCanExplainInfeasibleSelectedVariant(t *testing.T) {
	request := optimizer.Request{
		SchemaVersion: 1, MaxZoneM: 20, MinGapM: 30, StepM: 10,
		Runs: []optimizer.Run{{ID: "R1", Handle: "A1", LengthM: 100}},
	}
	response, err := optimizer.Generate(request)
	if err != nil {
		t.Fatal(err)
	}
	data, err := GenerateHTML(request, response, "balanced", ProjectData{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Нет выполнимых трасс") {
		t.Fatal("infeasible plan should still produce an explanatory dossier")
	}
}

func TestDossierRejectsUnknownSelectedVariant(t *testing.T) {
	request := optimizer.Request{
		SchemaVersion: 1, MaxZoneM: 250, StepM: 1,
		Runs: []optimizer.Run{{ID: "R1", Handle: "A1", LengthM: 50}},
	}
	response, err := optimizer.Generate(request)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := GenerateHTML(request, response, "not-a-strategy", ProjectData{}); err == nil {
		t.Fatal("expected unknown strategy to be rejected")
	}
}
