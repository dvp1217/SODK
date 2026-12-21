from pathlib import Path
import json
import xml.etree.ElementTree as ET

ROOT = Path(__file__).resolve().parents[1]
BUNDLE = ROOT / "autocad" / "SODK2024.bundle"
LISP = BUNDLE / "Contents" / "Windows" / "SODK2024.lsp"
UPDATER = BUNDLE / "Contents" / "Windows" / "SODKUpdate.ps1"
ENGINE_DIR = ROOT / "engine"


def test_bundle_targets_autocad_2024_only():
    root = ET.parse(BUNDLE / "PackageContents.xml").getroot()
    assert root.attrib["AppVersion"] == "1.0.6"
    assert (BUNDLE / "Contents" / "Windows" / "SODK.version").read_text(encoding="utf-8").strip() == "1.0.6"
    runtime = root.find("RuntimeRequirements")
    assert runtime is not None
    assert runtime.attrib["SeriesMin"] == runtime.attrib["SeriesMax"] == "R24.3"
    entry = root.find("./Components/ComponentEntry")
    assert entry is not None
    assert entry.attrib["ModuleName"].endswith("SODK2024.lsp")
    assert entry.attrib["LoadOnAutoCADStartup"] == "True"


def test_lisp_parentheses_are_balanced_and_required_commands_exist():
    source = LISP.read_text(encoding="utf-8-sig")
    depth = 0
    in_string = False
    escaped = False
    in_comment = False
    for char in source:
        if in_comment:
            if char == "\n":
                in_comment = False
            continue
        if in_string:
            if escaped:
                escaped = False
            elif char == "\\":
                escaped = True
            elif char == '"':
                in_string = False
            continue
        if char == ";":
            in_comment = True
        elif char == '"':
            in_string = True
        elif char == "(":
            depth += 1
        elif char == ")":
            depth -= 1
            assert depth >= 0
    assert not in_string
    assert depth == 0
    for command in ("c:SODKGEN", "c:SODKOPT", "c:SODKUPDATE", "c:SODKABOUT"):
        assert f"(defun {command}" in source
    assert "(entmake (list" in source
    assert "entmakex" not in source
    assert '(sodk:companion-path "sodk-engine.exe")' in source
    assert '(sodk:companion-path "project-data.template.json")' in source
    assert (BUNDLE / "Contents" / "Windows" / "project-data.template.json").is_file()
    assert '(findfile name)' in source
    assert '(defun sodk:engine-path' in source
    assert '(setq engine (sodk:engine-path))' in source
    assert '(defun sodk:companion-path' in source
    assert '(getenv "APPDATA")' in source
    assert '(if full (setq probe (open full "r")))' in source
    assert '(progn (close probe) full)' in source
    assert 'vl-file-syst-exists-p' not in source
    assert '"schemaVersion\\":1' in source
    assert "-strategy " in source
    assert '" -html \\"' in source
    assert '" -project \\"' in source
    assert "экономичный" in source
    assert "1 — камера, 2 — угол" in source
    assert "Сформировать черновой HTML-комплект" in source
    assert 'initget "Economy Balanced Precision Access"' not in source
    assert 'initget "Chamber Bend"' not in source
    assert "Комплект-СОДК-черновик.html" in source


def test_updater_uses_latest_release_and_verifies_hash_without_tokens():
    source = UPDATER.read_text(encoding="utf-8")
    assert "releases/latest" in source
    assert "Get-FileHash" in source
    assert "SHA256SUMS.txt" in source
    assert "Invoke-RestMethod" in source
    assert "PAT" not in source


def test_installer_is_per_user_and_targets_autocad_plugin_folder():
    script = (ROOT / "installer" / "SODK2024.iss").read_text(encoding="utf-8")
    assert "PrivilegesRequired=lowest" in script
    assert "MessagesFile: \"compiler:Languages\\Russian.isl\"" in script
    assert "AppName=Пилот СОДК для AutoCAD 2024" in script
    assert "ApplicationPlugins\\SODK2024.bundle" in script
    assert "SODK2024.bundle\\*" in script


def test_go_engine_is_dependency_free_and_release_pipeline_builds_it():
    manifest = (ENGINE_DIR / "go.mod").read_text(encoding="utf-8")
    assert "module github.com/dvp1217/SODK/engine" in manifest
    assert "require " not in manifest
    for source in (
        ENGINE_DIR / "cmd" / "sodk-engine" / "main.go",
        ENGINE_DIR / "internal" / "optimizer" / "optimize.go",
        ENGINE_DIR / "internal" / "optimizer" / "validate.go",
        ENGINE_DIR / "internal" / "optimizer" / "optimizer_test.go",
    ):
        assert source.is_file()
    workflow = (ROOT / ".github" / "workflows" / "release-autocad2024.yml").read_text(encoding="utf-8")
    assert "go test ./..." in workflow
    assert (ENGINE_DIR / "internal" / "docpack" / "input.go").is_file()
    assert (ENGINE_DIR / "internal" / "docpack" / "input_test.go").is_file()
    assert (ENGINE_DIR / "testproject" / "fixtures" / "project-data.template.json").is_file()
    cli = (ENGINE_DIR / "cmd" / "sodk-engine" / "main.go").read_text(encoding="utf-8")
    assert "файл исходных проектных данных JSON" in cli
    assert "Экономичный" in cli or "экономичный" in cli
    assert "ТИП_ЗАПИСИ" in cli
    assert "GOOS = 'windows'" in workflow
    assert "sodk-engine.exe" in workflow
    assert "Validate release version" in workflow
    assert "run-demo.ps1" in workflow


def test_sample_test_project_has_valid_and_negative_fixtures():
    project = ENGINE_DIR / "testproject"
    demo = json.loads((project / "fixtures" / "demo-request.json").read_text(encoding="utf-8"))
    expected = json.loads((project / "fixtures" / "expected-summary.json").read_text(encoding="utf-8"))
    infeasible = json.loads((project / "fixtures" / "infeasible-request.json").read_text(encoding="utf-8"))
    assert demo["schemaVersion"] == 1
    assert len(demo["runs"]) == 3
    assert set(expected) == {"economy", "balanced", "precision", "access"}
    assert all(summary["feasible"] for summary in expected.values())
    assert infeasible["minGapM"] > infeasible["maxZoneM"]
    assert len(infeasible["runs"]) == 1
    assert (project / "run-demo.ps1").is_file()
    assert (project / "verify_demo.py").is_file()
    dxf = (project / "drawing" / "SODK-Optimizer-TestProject.dxf").read_text(encoding="ascii")
    assert "AC1032" in dxf and "$INSUNITS" in dxf
    assert "SODK-TEST-ROUTES" in dxf and "SODK-TEST-ACCESS" in dxf
