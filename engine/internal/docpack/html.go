// Package docpack renders a printable draft dossier from the optimizer output.
// It intentionally reports missing engineering inputs instead of fabricating them.
package docpack

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"math"
	"sort"
	"strings"

	"github.com/dvp1217/SODK/engine/internal/optimizer"
)

const maxSheetRuns = 1000

type variantRow struct {
	ID          string
	Name        string
	Feasible    bool
	Target      string
	MaxZone     string
	Points      int
	Zones       int
	FieldPoints int
	Fallback    bool
	Error       string
}

type routeRow struct {
	Variant string
	ID      string
	Handle  string
	Length  string
	SVG     template.HTML
}

type pointRow struct {
	Variant string
	Route   string
	Label   string
	Station string
	Type    string
	Kind    string
}

type zoneRow struct {
	Variant string
	Route   string
	Index   int
	From    string
	To      string
	Length  string
}

type reportData struct {
	Title       string
	Version     int
	Selected           string
	Project            ProjectData
	TitleBlockComplete bool
	MaxZoneLimit       string
	MinGap             string
	SearchStep         string
	SnapRadius         string
	Variants    []variantRow
	Routes      []routeRow
	Points      []pointRow
	Zones       []zoneRow
	Missing     []string
	Infeasible  int
	HasFallback bool
}

// GenerateHTML builds a self-contained, printer-friendly A4 draft dossier.
// selected is an optimizer strategy ID or "all". Project metadata and
// engineering schedules are accepted only as explicit user-supplied inputs.
func GenerateHTML(req optimizer.Request, response optimizer.Response, selected string, project ProjectData) ([]byte, error) {
	if len(req.Runs) > maxSheetRuns {
		return nil, fmt.Errorf("в одном комплекте допускается не более %d трасс", maxSheetRuns)
	}
	if selected != "all" {
		found := false
		for _, variant := range response.Variants {
			if variant.Strategy.ID == selected {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("неизвестный вариант размещения %q", selected)
		}
	}

	if err := ValidateProjectData(project, req); err != nil {
		return nil, err
	}
	project.Connections = append([]Connection(nil), project.Connections...)
	sort.SliceStable(project.Connections, func(i, j int) bool {
		if project.Connections[i].Circuit != project.Connections[j].Circuit {
			return project.Connections[i].Circuit < project.Connections[j].Circuit
		}
		return project.Connections[i].Sequence < project.Connections[j].Sequence
	})
	data := reportData{
		Title: "Проектный комплект СОДК — предварительный",
		Version: response.SchemaVersion,
		Selected: strategyName(response, selected),
		Project: project,
		TitleBlockComplete: titleBlockComplete(project),
		MaxZoneLimit: n(req.MaxZoneM), MinGap: n(req.MinGapM), SearchStep: n(req.StepM), SnapRadius: n(req.SnapRadiusM),
		Missing: missingInputsFor(project, req),
	}
	for _, variant := range response.Variants {
		if selected != "all" && variant.Strategy.ID != selected {
			// Keep all summary rows for comparison, but render detailed routes only
			// for the requested strategy.
		}
		row := variantRow{
			ID: variant.Strategy.ID, Name: variant.Strategy.Name,
			Feasible: variant.Feasible, Target: n(variant.TargetZoneM),
			MaxZone: n(variant.MaxZoneM), Points: variant.IntermediateCount,
			Zones: variant.ZoneCount, FieldPoints: variant.FieldPointCount,
			Fallback: variant.SnapFallback, Error: variant.Error,
		}
		data.Variants = append(data.Variants, row)
		if !variant.Feasible {
			data.Infeasible++
		}
		data.HasFallback = data.HasFallback || variant.SnapFallback
		if selected != "all" && variant.Strategy.ID != selected {
			continue
		}
		for _, run := range variant.Runs {
			if !run.Feasible {
				continue
			}
			data.Routes = append(data.Routes, routeRow{
				Variant: variant.Strategy.Name, ID: run.ID, Handle: run.Handle,
				Length: n(run.LengthM), SVG: routeSVG(run),
			})
			for _, point := range run.Points {
				data.Points = append(data.Points, pointRow{
					Variant: variant.Strategy.Name, Route: run.ID,
					Label: point.Label, Station: n(point.StationM),
					Type: point.AccessKind,
					Kind: map[bool]string{true: "Отмеченное место", false: "Новая точка — уточнить тип установки"}[point.AccessPoint],
				})
			}
			for _, zone := range run.Zones {
				data.Zones = append(data.Zones, zoneRow{
					Variant: variant.Strategy.Name, Route: run.ID,
					Index: zone.Index, From: n(zone.FromM), To: n(zone.ToM), Length: n(zone.LengthM),
				})
			}
		}
	}
	if len(data.Variants) == 0 {
		return nil, fmt.Errorf("расчёт не содержит вариантов размещения")
	}
	var output bytes.Buffer
	if err := dossierTemplate.Execute(&output, data); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func strategyName(response optimizer.Response, selected string) string {
	if selected == "all" {
		return "Все варианты"
	}
	for _, variant := range response.Variants {
		if variant.Strategy.ID == selected {
			return variant.Strategy.Name
		}
	}
	return selected
}

func titleBlockComplete(data ProjectData) bool {
	return nonblank(data.ProjectTitle, data.Object, data.Customer, data.Site, data.DocumentCode, data.Stage,
		data.Revision, data.IssueDate, data.Organization, data.Designer, data.Checker, data.Approver)
}

func missingInputsFor(data ProjectData, req optimizer.Request) []string {
	missing := make([]string, 0)
	check := func(label, value string) {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, label)
		}
	}
	check("Наименование проекта", data.ProjectTitle)
	check("Наименование объекта", data.Object)
	check("Заказчик", data.Customer)
	check("Адрес или площадка строительства", data.Site)
	check("Шифр документа", data.DocumentCode)
	check("Стадия проектирования", data.Stage)
	check("Редакция", data.Revision)
	check("Дата выпуска", data.IssueDate)
	check("Проектная организация", data.Organization)
	check("Разработчик", data.Designer)
	check("Проверяющий", data.Checker)
	check("Утверждающий", data.Approver)
	if len(data.DesignBasis) == 0 {
		missing = append(missing, "Утверждённые исходные требования и нормативные ссылки")
	}
	routeDetails := make(map[string]bool, len(data.RouteDetails))
	for _, detail := range data.RouteDetails {
		routeDetails[detail.RouteID] = routeDetails[detail.RouteID] || nonblank(detail.StartNode, detail.EndNode, detail.Network, detail.SignalCircuit, detail.SensorType)
	}
	for _, route := range req.Runs {
		if !routeDetails[route.ID] {
			missing = append(missing, "Схема сети и назначение контура для трассы "+route.ID)
		}
	}
	if len(data.Equipment) == 0 {
		missing = append(missing, "Каталог и ведомость оборудования с количеством")
	} else {
		for _, item := range data.Equipment {
			if !nonblank(item.Mark, item.Name, item.Manufacturer, item.Model, item.Unit) || item.Quantity <= 0 {
				missing = append(missing, "Заполнить марку, изготовителя, модель, единицу и количество оборудования "+item.Mark)
			}
		}
	}
	if len(data.Cables) == 0 {
		missing = append(missing, "Марки, типы, жилы и подтверждённые длины кабелей")
	} else {
		for _, item := range data.Cables {
			if !nonblank(item.Mark, item.Designation, item.Cores, item.From, item.To) || item.CrossSectionMM2 <= 0 || item.LengthM <= 0 {
				missing = append(missing, "Заполнить марку, тип, жилы, сечение, длину и концы кабеля "+item.Mark)
			}
		}
	}
	if len(data.Connections) == 0 {
		missing = append(missing, "Таблица электрических соединений: цепь, источник, приёмник, кабель и жила")
	} else {
		for _, link := range data.Connections {
			if !nonblank(link.Circuit, link.From, link.To, link.CableMark, link.Core) {
				missing = append(missing, "Дополнить электрическое соединение №"+fmt.Sprint(link.Sequence))
			}
		}
	}
	if len(data.Installations) == 0 {
		missing = append(missing, "Типы, модели и основания монтажных узлов с привязками")
	} else {
		for _, item := range data.Installations {
			if !nonblank(item.Mark, item.Type, item.Manufacturer, item.Model, item.RouteID, item.Dimensions, item.Foundation, item.Unit) || item.Quantity <= 0 {
				missing = append(missing, "Дополнить тип, модель, габариты, трассу, основание и количество монтажного узла "+item.Mark)
			}
		}
	}
	if len(data.Commissioning) == 0 {
		missing = append(missing, "Утверждённая программа ПНР с критериями и ответственными")
	} else {
		for _, item := range data.Commissioning {
			if !nonblank(item.Operation, item.AcceptanceCriteria, item.Reference, item.Responsible) {
				missing = append(missing, "Дополнить критерии, ссылку и ответственного для ПНР "+item.Number)
			}
		}
	}
	return missing
}

func nonblank(values ...string) bool {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}
	return true
}

func n(value float64) string { return fmt.Sprintf("%.3f", value) }

func routeSVG(run optimizer.RunResult) template.HTML {
	const left, right, y, width = 48.0, 752.0, 42.0, 800.0
	length := math.Max(run.LengthM, 1)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="route" viewBox="0 0 %.0f 82" role="img" aria-label="Трасса %s, длина %s м">`, width, html.EscapeString(run.ID), n(run.LengthM))
	fmt.Fprintf(&b, `<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" class="route-line"/>`, left, y, right, y)
	fmt.Fprintf(&b, `<text x="%.0f" y="72">0.000 м</text><text x="%.0f" y="72" text-anchor="end">%s м</text>`, left, right, n(run.LengthM))
	for _, point := range run.Points {
		x := left + (right-left)*point.StationM/length
		fmt.Fprintf(&b, `<line x1="%.2f" y1="25" x2="%.2f" y2="58" class="station-tick"/>`, x, x)
		fmt.Fprintf(&b, `<circle cx="%.2f" cy="%.0f" r="5" class="station-point"/>`, x, y)
		fmt.Fprintf(&b, `<text x="%.2f" y="15" text-anchor="middle">%s</text>`, x, html.EscapeString(point.Label))
	}
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}

func connectionSVG(connection Connection) template.HTML {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="wire" viewBox="0 0 800 58" role="img" aria-label="Соединение %s: %s — %s">`, html.EscapeString(connection.Circuit), html.EscapeString(connection.From), html.EscapeString(connection.To))
	b.WriteString(`<defs><marker id="arrow" markerWidth="8" markerHeight="8" refX="7" refY="3" orient="auto"><path d="M0,0 L0,6 L8,3 z" fill="#365b77"/></marker></defs>`)
	b.WriteString(`<rect x="4" y="10" width="190" height="36" rx="3" class="wire-node"/><rect x="606" y="10" width="190" height="36" rx="3" class="wire-node"/>`)
	b.WriteString(`<line x1="196" y1="28" x2="600" y2="28" class="wire-line" marker-end="url(#arrow)"/>`)
	fmt.Fprintf(&b, `<text x="99" y="33" text-anchor="middle">%s</text><text x="701" y="33" text-anchor="middle">%s</text>`, html.EscapeString(connection.From), html.EscapeString(connection.To))
	fmt.Fprintf(&b, `<text x="398" y="20" text-anchor="middle">%s · жила %s</text>`, html.EscapeString(connection.CableMark), html.EscapeString(connection.Core))
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}

var dossierTemplate = template.Must(template.New("dossier").Funcs(template.FuncMap{
	"val": func(value string) string {
		if strings.TrimSpace(value) == "" {
			return "НЕ ЗАДАНО"
		}
		return value
	},
	"num": func(value float64) string { return fmt.Sprintf("%.3f", value) },
	"wire": connectionSVG,
}).Parse(`<!doctype html>
<html lang="ru"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}}</title>
<style>
@page{size:A4;margin:16mm 15mm 18mm}*{box-sizing:border-box}body{font:10.5pt Arial,sans-serif;color:#202a35;line-height:1.35;margin:0}
.sheet{page-break-after:always;min-height:255mm;position:relative;padding-bottom:18mm}.sheet:last-child{page-break-after:auto}
h1{font-size:23pt;margin:0 0 8mm;color:#173b5e}h2{font-size:16pt;margin:0 0 7mm;color:#173b5e;border-bottom:1px solid #7b91a3;padding-bottom:2mm}
h3{font-size:12pt;margin:6mm 0 3mm;color:#244d70}.cover{display:flex;flex-direction:column;justify-content:space-between;text-align:center;padding:28mm 8mm 15mm}.cover h1{font-size:26pt}.cover .sub{font-size:16pt}.badge{display:inline-block;background:#fff1cc;border:1px solid #dfad45;padding:2mm 4mm;font-weight:bold}.warn{background:#fff5dc;border-left:4px solid #d79d21;padding:4mm;margin:4mm 0}.ok{color:#216642}.bad{color:#a12626}.muted{color:#586674}.data{border-collapse:collapse;width:100%;margin:3mm 0 6mm}.data th,.data td{border:1px solid #9ba8b3;padding:2.1mm;text-align:left;vertical-align:top}.data th{background:#e8eef3}.small{font-size:8.5pt}.route{width:100%;height:27mm;margin:2mm 0 5mm}.route-line{stroke:#34495e;stroke-width:2}.station-tick{stroke:#71859a;stroke-width:1}.station-point{fill:#e29035;stroke:#783f00;stroke-width:1.4}.wire{width:100%;height:20mm}.wire-node{fill:#edf3f7;stroke:#365b77;stroke-width:1.5}.wire-line{stroke:#365b77;stroke-width:2}.empty{border:1px dashed #aab4bd;padding:5mm;color:#485865}.footer{position:absolute;bottom:0;left:0;right:0;border-top:1px solid #b9c2ca;padding-top:2mm;font-size:8pt;color:#5d6872}.todo li{margin:2.5mm 0}.stamp{margin-top:18mm;border:1px solid #8c989f;padding:5mm}.nowrap{white-space:nowrap}
</style></head><body>
<section class="sheet cover"><div><p>СОДК · AUTOCAD 2024</p><h1>{{.Title}}</h1><p class="sub">{{val .Project.ProjectTitle}}</p></div><div><p class="badge">ЧЕРНОВИК — НЕ ДЛЯ СТРОИТЕЛЬСТВА</p><p class="muted">Вариант расчёта: {{.Selected}} · Версия формата: {{.Version}}</p></div><div class="stamp">Объект: <b>{{val .Project.Object}}</b><br>Заказчик: <b>{{val .Project.Customer}}</b><br>Шифр: <b>{{val .Project.DocumentCode}}</b><br>Стадия / редакция: <b>{{val .Project.Stage}} / {{val .Project.Revision}}</b><br>Дата: <b>{{val .Project.IssueDate}}</b><br>Разработчик / проверил / утвердил: <b>{{val .Project.Designer}} / {{val .Project.Checker}} / {{val .Project.Approver}}</b></div><div class="footer">Сводка по переданным исходным данным. Не заменяет проверку проектировщиком и не подтверждает соответствие нормам.</div></section>
<section class="sheet"><h2>Состав комплекта и общие данные</h2><p>Структура ориентирована на предоставленный образец рабочего комплекта СОДК; проектные реквизиты и технические решения не копируются и должны быть заполнены ответственными специалистами.</p><table class="data"><tr><th>Лист</th><th>Раздел</th><th>Состояние</th></tr><tr><td>1</td><td>Титульные данные</td><td>{{if .TitleBlockComplete}}Заполнено по исходным данным{{else}}Не заполнено полностью{{end}}</td></tr><tr><td>2</td><td>Общие данные и ведомость листов</td><td>Черновик</td></tr><tr><td>3</td><td>Схема трасс и точки контроля</td><td>По геометрии и станциям из AutoCAD</td></tr><tr><td>4</td><td>Электрические соединения</td><td>{{if .Project.Connections}}По введённой таблице{{else}}Не заполнено{{end}}</td></tr><tr><td>5</td><td>Монтажные узлы</td><td>{{if .Project.Installations}}По введённым позициям{{else}}Не заполнено{{end}}</td></tr><tr><td>6</td><td>Спецификация оборудования и кабелей</td><td>{{if and .Project.Equipment .Project.Cables}}По введённым позициям{{else}}Не заполнено{{end}}</td></tr><tr><td>7</td><td>Ведомость пусконаладочных работ</td><td>{{if .Project.Commissioning}}По введённой программе — требует утверждения{{else}}Не заполнено{{end}}</td></tr></table><h3>Реквизиты документа</h3><table class="data"><tr><th>Площадка</th><td>{{val .Project.Site}}</td><th>Организация</th><td>{{val .Project.Organization}}</td></tr><tr><th>Разработчик</th><td>{{val .Project.Designer}}</td><th>Проверил / утвердил</th><td>{{val .Project.Checker}} / {{val .Project.Approver}}</td></tr></table><h3>Основания проектирования</h3><ul>{{range .Project.DesignBasis}}<li>{{.}}</li>{{else}}<li>Не заданы</li>{{end}}</ul><h3>Исходные назначения трасс</h3><table class="data"><tr><th>Код трассы</th><th>Начало → конец</th><th>Сеть</th><th>Контур</th><th>Тип датчика</th></tr>{{range .Project.RouteDetails}}<tr><td>{{val .RouteID}}</td><td>{{val .StartNode}} → {{val .EndNode}}</td><td>{{val .Network}}</td><td>{{val .SignalCircuit}}</td><td>{{val .SensorType}}</td></tr>{{else}}<tr><td colspan="5">Назначения не заданы.</td></tr>{{end}}</table><div class="warn"><b>Незаполненные или неполные исходные данные:</b><ul class="todo">{{range .Missing}}<li>{{.}}</li>{{else}}<li>Обязательные поля комплекта заполнены; инженерная проверка всё равно необходима.</li>{{end}}</ul></div><div class="footer">Лист 2 · Состав и замечания</div></section>
<section class="sheet"><h2>Сравнение вариантов размещения</h2><p>Предельные длины — параметры, введённые пользователем. Проценты и варианты не являются нормативными категориями.</p><p>Исходные параметры: предельная зона — {{.MaxZoneLimit}} м; минимальный интервал — {{.MinGap}} м; шаг поиска — {{.SearchStep}} м; радиус привязки — {{.SnapRadius}} м.</p><table class="data"><tr><th>Вариант</th><th>Целевая зона, м</th><th>Статус</th><th>Точек</th><th>Новых точек</th><th>Зон</th><th>Макс. зона, м</th><th>Примечание</th></tr>{{range .Variants}}<tr><td>{{.Name}}</td><td>{{.Target}}</td><td class="{{if .Feasible}}ok{{else}}bad{{end}}">{{if .Feasible}}Выполним{{else}}Невыполним{{end}}</td><td>{{.Points}}</td><td>{{.FieldPoints}}</td><td>{{.Zones}}</td><td>{{.MaxZone}}</td><td>{{if .Fallback}}Повторный поиск без исключения точек в радиусе привязки{{end}}{{if .Error}}{{.Error}}{{end}}</td></tr>{{end}}</table><p class="small">Выбранный вариант: <b>{{.Selected}}</b>. Перед применением проверьте типы точек, исходные длины и требования эксплуатирующей организации.</p><div class="footer">Лист 3 · Сравнение вариантов</div></section>
<section class="sheet"><h2>Схема контрольных точек</h2><p class="muted">Линейная схема по пикетажу; не в масштабе и не заменяет план трассы из DWG.</p>{{range .Routes}}<h3>{{.Variant}} · {{.ID}} · {{.Length}} м</h3>{{.SVG}}{{else}}<div class="empty">Нет выполнимых трасс для выбранной стратегии. Смотрите причины невыполнимости в таблице вариантов.</div>{{end}}<div class="warn">Существующие узлы, ответвления, кольца, положение коверов и связь с соседними участками автоматически не определяются.</div><div class="footer">Лист 4 · Схема пикетажа</div></section>
<section class="sheet"><h2>Ведомость контрольных точек и зон</h2><table class="data"><tr><th>Вариант</th><th>Трасса</th><th>Марка</th><th>Станция, м</th><th>Классификация</th><th>Примечание</th></tr>{{range .Points}}<tr><td>{{.Variant}}</td><td>{{.Route}}</td><td>{{.Label}}</td><td>{{.Station}}</td><td>{{.Kind}}</td><td>{{.Type}}</td></tr>{{else}}<tr><td colspan="6">Нет выбранных точек для отображения.</td></tr>{{end}}</table><h3>Зоны контроля</h3><table class="data"><tr><th>Вариант</th><th>Трасса</th><th>№</th><th>От, м</th><th>До, м</th><th>Длина, м</th></tr>{{range .Zones}}<tr><td>{{.Variant}}</td><td>{{.Route}}</td><td>{{.Index}}</td><td>{{.From}}</td><td>{{.To}}</td><td>{{.Length}}</td></tr>{{else}}<tr><td colspan="6">Зоны отсутствуют.</td></tr>{{end}}</table><div class="footer">Лист 5 · Ведомости трасс и контрольных точек</div></section>
<section class="sheet"><h2>Схема электрических соединений</h2>{{if .Project.Connections}}<p>Таблица построена строго по введённым соединениям. Сверьте цепи, жилы, маркировку и направление по утверждённой принципиальной схеме.</p><table class="data"><tr><th>Цепь</th><th>№</th><th>Откуда</th><th>Куда</th><th>Кабель</th><th>Жила</th><th>Линейная схема</th><th>Примечание</th></tr>{{range .Project.Connections}}<tr><td>{{val .Circuit}}</td><td>{{.Sequence}}</td><td>{{val .From}}</td><td>{{val .To}}</td><td>{{val .CableMark}}</td><td>{{val .Core}}</td><td>{{wire .}}</td><td>{{val .Notes}}</td></tr>{{end}}</table>{{else}}<div class="empty"><b>Нет исходных назначений — таблица соединений не сформирована.</b><p>Для заполнения укажите цепь, источник/приёмник, марку кабеля и жилу для каждого соединения. Не заполняйте эти поля по догадке из геометрии.</p></div>{{end}}<div class="footer">Лист 6 · Соединения по исходным данным пользователя</div></section>
<section class="sheet"><h2>Монтажные узлы и спецификация</h2><p>Размеры и основания выводятся только из исходных данных. Индивидуальная конструктивная деталировка не синтезируется без утверждённого типового узла, чертежа производителя и условий установки.</p><h3>Позиции монтажа</h3><table class="data"><tr><th>Марка</th><th>Тип</th><th>Изготовитель / модель</th><th>Трасса</th><th>Пикетаж, м</th><th>Размеры / описание</th><th>Основание</th><th>Кол., ед.</th></tr>{{range .Project.Installations}}<tr><td>{{val .Mark}}</td><td>{{val .Type}}</td><td>{{val .Manufacturer}} / {{val .Model}}</td><td>{{val .RouteID}}</td><td>{{num .StationM}}</td><td>{{val .Dimensions}}</td><td>{{val .Foundation}}; {{val .Notes}}</td><td>{{num .Quantity}} {{val .Unit}}</td></tr>{{else}}<tr><td colspan="8">Монтажные позиции не заданы.</td></tr>{{end}}</table><h3>Спецификация оборудования</h3><table class="data"><tr><th>Марка</th><th>Наименование</th><th>Изготовитель</th><th>Модель / исполнение</th><th>Ед.</th><th>Кол.</th><th>Примечание</th></tr>{{range .Project.Equipment}}<tr><td>{{val .Mark}}</td><td>{{val .Name}}</td><td>{{val .Manufacturer}}</td><td>{{val .Model}}</td><td>{{val .Unit}}</td><td>{{num .Quantity}}</td><td>{{val .Notes}}</td></tr>{{else}}<tr><td colspan="7">Оборудование не задано.</td></tr>{{end}}</table><h3>Кабельная ведомость</h3><table class="data"><tr><th>Марка</th><th>Обозначение</th><th>Жилы</th><th>Сечение, мм²</th><th>Длина, м</th><th>Откуда → куда</th><th>Примечание</th></tr>{{range .Project.Cables}}<tr><td>{{val .Mark}}</td><td>{{val .Designation}}</td><td>{{val .Cores}}</td><td>{{num .CrossSectionMM2}}</td><td>{{num .LengthM}}</td><td>{{val .From}} → {{val .To}}</td><td>{{val .Notes}}</td></tr>{{else}}<tr><td colspan="7">Кабели не заданы; их длины не вычисляются автоматически.</td></tr>{{end}}</table><div class="warn">Изделия, количество и длины берутся из файла исходных данных. До выпуска проверьте модели, каталоги, основания и исполнительные размеры.</div><div class="footer">Лист 7 · Монтажные позиции, оборудование и кабели</div></section>
<section class="sheet"><h2>Ведомость пусконаладочных работ</h2><table class="data"><tr><th>№</th><th>Контрольное действие</th><th>Критерий приёмки</th><th>Основание</th><th>Ответственный</th></tr>{{range .Project.Commissioning}}<tr><td>{{val .Number}}</td><td>{{val .Operation}}</td><td>{{val .AcceptanceCriteria}}</td><td>{{val .Reference}}</td><td>{{val .Responsible}}</td></tr>{{else}}<tr><td colspan="5">Утверждённая программа ПНР не передана.</td></tr>{{end}}</table><div class="warn">Программа и критерии берутся из файла исходных данных. Их должен утвердить ответственный проектировщик и эксплуатирующая организация; автоматически нормативные испытания не назначаются.</div><div class="footer">Лист 8 · ПНР</div></section>
</body></html>`))
