# SODK optimizer smoke-test project

This is a small, fictional test project for exercising the Go engine and its JSON/CSV contract. It is not an engineering design, a normative example, or a substitute for AutoCAD validation. The data fixture contains three independent route records: a 600 m route with two manually identified chambers, a 420 m route with one manually identified bend, and a 100 m route without access points. `drawing/SODK-Optimizer-TestProject.dxf` is a matching, ASCII DXF drawing that can be opened in AutoCAD 2024; its three route lines are exactly 600 m, 420 m, and 100 m in metre drawing units. Access markers and labels are on separate test layers. This project does not contain a DWG or any customer drawing.

## Run the test project

With Go 1.23+ installed, from this directory:

```powershell
.\run-demo.ps1
```

To validate a prebuilt Windows engine instead of using `go run`:

```powershell
.\run-demo.ps1 -EnginePath "C:\path\to\sodk-engine.exe"
```

The script writes JSON and CSV into a temporary folder and verifies them. The same fixture is exercised by `go test ./...`. On a release build, CI runs it against the bundled Windows executable as well. Expected aggregate outcomes are recorded in `fixtures/expected-summary.json`; the verifier checks all four strategies, feasibility, point and zone counts, maximum zone length, and CSV column consistency. `fixtures/infeasible-request.json` is a negative fixture: the maximum-zone and minimum spacing constraints conflict, so all variants must report infeasible and return no point placements; this negative case is covered by `go test ./...`.

## AutoCAD 2024 smoke checklist

This is a manual runtime check; it is not run in the current Linux development environment. It requires a Windows build containing the Go executable and the development bundle with `SODKOPT` (the published V1.0.1 installer does not contain it).

1. Open `drawing/SODK-Optimizer-TestProject.dxf` in AutoCAD 2024 and save a disposable copy as DWG.
2. Run `SODKOPT` and select just the 600 m route line. Enter metres-per-drawing-unit `1`, max zone `250`, minimum gap `30`, step `1`, snap radius `5`, strategy `Balanced`; mark the two chamber centers at stations 200 m and 400 m. Expected: two markers on `SODK2024-OPT-BALANCED`, no route-line edits.
3. Run `SODKOPT` for just the 420 m route. Use the same parameters and strategy `Access`; mark the bend at station 210 m. Expected: one marker at the bend on `SODK2024-OPT-ACCESS`.
4. Run `SODKOPT` for just the 100 m route, use strategy `Economy`, and press Enter at the access-point prompt. Expected: zero added markers and a feasible summary.
5. Undo each test run or discard the disposable DWG. Confirm the original route lines and the three access circles have not moved or changed.

## What it does not test

The Go fixtures test the placement engine; they do not test AutoLISP/COM behavior or AutoCAD itself. The DXF checklist is a manual smoke procedure and remains unexecuted here. It does not validate engineering norms, route-network topology, electrical wiring, or project documentation. Do not use production/customer drawings for this check.
