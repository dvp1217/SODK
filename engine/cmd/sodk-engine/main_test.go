package main

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"

	"github.com/dvp1217/SODK/engine/internal/optimizer"
)

func TestCSVRowsShareSchemaAndReportRealTargetZone(t *testing.T) {
	req := optimizer.Request{
		SchemaVersion: 1,
		MaxZoneM:      250,
		MinGapM:       20,
		StepM:         1,
		Runs:          []optimizer.Run{{ID: "R1", Handle: "A12", LengthM: 600}},
	}
	response, err := optimizer.Generate(req)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "schedule.csv")
	if err := writeCSV(path, response, "balanced"); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = ';'
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 3 {
		t.Fatalf("expected header, metadata, and schedule rows; got %d", len(rows))
	}
	columns := len(rows[0])
	if columns != 18 {
		t.Fatalf("schema has %d columns, want 18", columns)
	}
	for i, row := range rows {
		if len(row) != columns {
			t.Errorf("row %d has %d columns, want %d: %#v", i+1, len(row), columns, row)
		}
	}
	if rows[1][0] != "META" || rows[1][1] != "balanced" || rows[1][2] != "200.000" {
		t.Fatalf("metadata reports wrong strategy or target: %#v", rows[1])
	}
	foundPoint, foundZone := false, false
	for _, row := range rows[2:] {
		switch row[0] {
		case "POINT":
			foundPoint = true
			if row[11] == "" || row[10] == "" {
				t.Errorf("point row misses station/label: %#v", row)
			}
		case "ZONE":
			foundZone = true
			if row[11] == "" || row[15] == "" || row[16] == "" {
				t.Errorf("zone row misses from/to/length values: %#v", row)
			}
		}
	}
	if !foundPoint || !foundZone {
		t.Fatalf("schedule rows missing point or zone details")
	}
}
