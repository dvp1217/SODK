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

	"github.com/dvp1217/SODK/engine/internal/docpack"
	"github.com/dvp1217/SODK/engine/internal/optimizer"
)

func main() {
	inputPath := flag.String("in", "", "файл трасс и параметров оптимизации JSON")
	jsonPath := flag.String("out", "", "файл результата оптимизации JSON")
	csvPath := flag.String("csv", "", "файл ведомости CSV с разделителем-точкой с запятой")
	htmlPath := flag.String("html", "", "файл печатного чернового комплекта HTML")
	projectPath := flag.String("project", "", "файл исходных проектных данных JSON для комплекта")
	strategyArg := flag.String("strategy", "все", "вариант: все, экономичный, сбалансированный, короткие зоны или доступные места")
	showVersion := flag.Bool("version", false, "показать версию программы")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Использование: sodk-engine -in трассы.json [-out результат.json] [-csv ведомость.csv] [-html комплект.html [-project проект.json]] [-strategy все|экономичный|сбалансированный|короткие зоны|доступные места]")
		fmt.Fprintln(flag.CommandLine.Output(), "Параметры:")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println("Движок СОДК 1.0.6")
		return
	}
	if *inputPath == "" || (*jsonPath == "" && *csvPath == "" && *htmlPath == "") {
		fail("Пример: sodk-engine -in трассы.json [-out результат.json] [-csv ведомость.csv] [-html комплект.html] [-project проект.json] [-strategy сбалансированный]. Укажите хотя бы один файл результата.")
	}
	strategyID, ok := normalizeStrategy(*strategyArg)
	if !ok {
		fail("Неизвестный вариант. Допустимо: все, экономичный, сбалансированный, короткие зоны, доступные места.")
	}
	if *projectPath != "" && *htmlPath == "" {
		fail("Файл -project используется только вместе с -html.")
	}

	requestFile, err := os.Open(*inputPath)
	if err != nil {
		fail("Не удалось открыть файл трасс: " + err.Error())
	}
	defer requestFile.Close()
	decoder := json.NewDecoder(io.LimitReader(requestFile, 16<<20))
	decoder.DisallowUnknownFields()
	var req optimizer.Request
	if err := decoder.Decode(&req); err != nil {
		fail("Ошибка чтения файла трасс JSON: " + localizedJSONError(err).Error())
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		fail("Файл трасс должен содержать ровно один документ JSON.")
	}

	response, err := optimizer.Generate(req)
	if err != nil {
		fail("Некорректные параметры трасс: " + err.Error())
	}
	var project docpack.ProjectData
	if *projectPath != "" {
		project, err = readProjectData(*projectPath)
		if err != nil {
			fail("Ошибка исходных проектных данных: " + err.Error())
		}
	}

	if *jsonPath != "" {
		if err := writeJSON(*jsonPath, response); err != nil {
			fail("Не удалось записать результат JSON: " + err.Error())
		}
	}
	if *csvPath != "" {
		if err := writeCSV(*csvPath, response, strategyID); err != nil {
			fail("Не удалось записать ведомость CSV: " + err.Error())
		}
	}
	if *htmlPath != "" {
		if err := writeHTML(*htmlPath, req, response, strategyID, project); err != nil {
			fail("Не удалось сформировать HTML-комплект: " + err.Error())
		}
	}
	for _, variant := range response.Variants {
		if strategyID != "all" && variant.Strategy.ID != strategyID {
			continue
		}
		status := "ВЫПОЛНИМО"
		if !variant.Feasible {
			status = "НЕТ РЕШЕНИЯ"
		}
		fmt.Printf("%s · %s: промежуточных точек=%d, наибольшая зона=%.3f м, длина трасс=%.3f м\n", status, variant.Strategy.Name, variant.IntermediateCount, variant.MaxZoneM, variant.TotalLengthM)
	}
}

func normalizeStrategy(value string) (string, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	aliases := map[string]string{
		"все": "all", "экономичный": "economy", "сбалансированный": "balanced",
		"короткие зоны": "precision", "доступные места": "access",
		"all": "all", "economy": "economy", "balanced": "balanced",
		"precision": "precision", "access": "access",
	}
	id, ok := aliases[value]
	if !ok {
		return "", false
	}
	if id == "all" {
		return id, true
	}
	for _, strategy := range optimizer.Strategies {
		if strategy.ID == id {
			return id, true
		}
	}
	return "", false
}

func localizedJSONError(err error) error {
	message := err.Error()
	const unknownFieldPrefix = "json: unknown field "
	if strings.HasPrefix(message, unknownFieldPrefix) {
		return fmt.Errorf("неизвестное поле JSON: %s", strings.TrimPrefix(message, unknownFieldPrefix))
	}
	return err
}

func readProjectData(path string) (docpack.ProjectData, error) {
	file, err := os.Open(path)
	if err != nil {
		return docpack.ProjectData{}, err
	}
	defer file.Close()
	decoder := json.NewDecoder(io.LimitReader(file, 4<<20))
	decoder.DisallowUnknownFields()
	var data docpack.ProjectData
	if err := decoder.Decode(&data); err != nil {
		return docpack.ProjectData{}, localizedJSONError(err)
	}
	if data.SchemaVersion != 1 {
		return docpack.ProjectData{}, fmt.Errorf("поле schemaVersion должно быть равно 1")
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return docpack.ProjectData{}, fmt.Errorf("файл должен содержать ровно один документ JSON")
	}
	return data, nil
}

func writeJSON(path string, response optimizer.Response) error {
	data, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(path, append(data, '\n'))
}

func writeHTML(path string, request optimizer.Request, response optimizer.Response, strategyID string, project docpack.ProjectData) error {
	data, err := docpack.GenerateHTML(request, response, strategyID, project)
	if err != nil {
		return err
	}
	return atomicWrite(path, data)
}

func writeCSV(path string, response optimizer.Response, strategyID string) error {
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Comma = ';'
	if err := w.Write([]string{"ТИП_ЗАПИСИ", "ВАРИАНТ_ID", "ЦЕЛЕВАЯ_ЗОНА_М", "ОБЩАЯ_ДЛИНА_М", "КОЛИЧЕСТВО", "МАКС_ЗОНА_М", "ПОЛЕВЫЕ_ТОЧКИ", "ВЫПОЛНИМО", "КОД_ТРАССЫ", "HANDLE_DWG", "МАРКА_ТОЧКИ", "ПИКЕТАЖ_М", "ПРЕДЫДУЩАЯ_ЗОНА_М", "ТИП_МЕСТА", "СООБЩЕНИЕ", "ДО_М", "ДЛИНА_ЗОНЫ_М", "ПОВТОРНЫЙ_ПОИСК"}); err != nil {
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
	data := append([]byte{0xEF, 0xBB, 0xBF}, []byte(b.String())...)
	return atomicWrite(path, data)
}

func f(n float64) string { return strconv.FormatFloat(n, 'f', 3, 64) }

func atomicWrite(path string, data []byte) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("не задан путь выходного файла")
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
	fmt.Fprintln(os.Stderr, "Движок СОДК:", message)
	os.Exit(2)
}
