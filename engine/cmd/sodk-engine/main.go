package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dvp1217/SODK/engine/internal/optimizer"
)

func main() {
	inputPath := flag.String("in", "", "input request JSON")
	jsonPath := flag.String("out", "", "output result JSON")
	csvPath := flag.String("csv", "", "output schedule CSV (semicolon-delimited)")
	strategyID := flag.String("strategy", "all", "economy, balanced, precision, access, or all")
	showVersion := flag.Bool("version", false, "print engine version")
	flag.Parse()

	if *showVersion {
		fmt.Println("SODK Go Engine 1.0.3")
		return
	}
	if *inputPath == "" || (*jsonPath == "" && *csvPath == "") {
		fail("usage: sodk-engine -in request.json -out result.json [-csv schedule.csv] [-strategy balanced]")
	}

	requestFile, err := os.Open(*inputPath)
	if err != nil {
		fail("open input: " + err.Error())
	}
	defer requestFile.Close()
	decoder := json.NewDecoder(io.LimitReader(requestFile, 16<<20))
	decoder.DisallowUnknownFields()
	var req optimizer.Request
	if err := decoder.Decode(&req); err != nil {
		fail("decode input JSON: " + err.Error())
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		fail("input must contain exactly one JSON document")
	}

	response, err := optimizer.Generate(req)
	if err != nil {
		fail("invalid input: " + err.Error())
	}
	if !validStrategy(*strategyID) {
		fail("unknown strategy; use economy, balanced, precision, access, or all")
	}

	if *jsonPath != "" {
		if err := writeJSON(*jsonPath, response); err != nil {
			fail("write result JSON: " + err.Error())
		}
	}
	if *csvPath != "" {
		if err := writeCSV(*csvPath, response, *strategyID); err != nil {
			fail("write result CSV: " + err.Error())
		}
	}
	for _, variant := range response.Variants {
		if *strategyID != "all" && variant.Strategy.ID != *strategyID {
			continue
		}
		status := "OK"
		if !variant.Feasible {
			status = "INFEASIBLE"
		}
		fmt.Printf("%s %s: terminals=%d max-zone=%.3fm total=%.3fm\n", status, variant.Strategy.ID, variant.IntermediateCount, variant.MaxZoneM, variant.TotalLengthM)
	}
}

func validStrategy(id string) bool {
	if id == "all" {
		return true
	}
	for _, s := range optimizer.Strategies {
		if s.ID == id {
			return true
		}
	}
	return false
}

func writeJSON(path string, response optimizer.Response) error {
	data, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(path, append(data, '\n'))
}

func writeCSV(path string, response optimizer.Response, strategyID string) error {
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Comma = ';'
	if err := w.Write([]string{"TYPE", "VARIANT", "TARGET_ZONE_M", "TOTAL_LENGTH_M", "COUNT", "MAX_ZONE_M", "FIELD_POINTS", "FEASIBLE", "RUN_ID", "HANDLE", "LABEL", "STATION_M", "PREVIOUS_ZONE_M", "ACCESS", "MESSAGE", "ZONE_TO_M", "ZONE_LENGTH_M", "SNAP_FALLBACK"}); err != nil {
		return err
	}
	for _, v := range response.Variants {
		if strategyID != "all" && v.Strategy.ID != strategyID {
			continue
		}
		feasible := strconv.FormatBool(v.Feasible)
		if err := w.Write([]string{"META", v.Strategy.ID, f(v.TargetZoneM), f(v.TotalLengthM), strconv.Itoa(v.IntermediateCount), f(v.MaxZoneM), strconv.Itoa(v.FieldPointCount), feasible, "", "", "", "", "", "", v.Error, "", "", strconv.FormatBool(v.SnapFallback)}); err != nil {
			return err
		}
		for _, run := range v.Runs {
			if !run.Feasible {
				if err := w.Write([]string{"RUN_ERROR", v.Strategy.ID, "", f(run.LengthM), "", "", "", "false", run.ID, run.Handle, "", "", "", "", run.Error, "", "", ""}); err != nil {
					return err
				}
				continue
			}
			for _, point := range run.Points {
				if err := w.Write([]string{"POINT", v.Strategy.ID, f(v.TargetZoneM), f(run.LengthM), "", "", "", "true", run.ID, run.Handle, point.Label, f(point.StationM), f(point.PreviousZoneM), point.AccessKind, "", "", "", ""}); err != nil {
					return err
				}
			}
			for _, zone := range run.Zones {
				if err := w.Write([]string{"ZONE", v.Strategy.ID, f(v.TargetZoneM), f(run.LengthM), strconv.Itoa(zone.Index), "", "", "true", run.ID, run.Handle, "", f(zone.FromM), "", "", "", f(zone.ToM), f(zone.LengthM), ""}); err != nil {
					return err
				}
			}
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}
	return atomicWrite(path, []byte(b.String()))
}

func f(n float64) string { return strconv.FormatFloat(n, 'f', 3, 64) }

func atomicWrite(path string, data []byte) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("empty output path")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".sodk-*"+filepath.Ext(path))
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, "SODK Engine:", message)
	os.Exit(2)
}
