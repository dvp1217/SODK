from pathlib import Path
import re
import xml.etree.ElementTree as ET

ROOT = Path(__file__).resolve().parents[1]
BUNDLE = ROOT / "autocad" / "SODK2024.bundle"
LISP = BUNDLE / "Contents" / "Windows" / "SODK2024.lsp"
UPDATER = BUNDLE / "Contents" / "Windows" / "SODKUpdate.ps1"


def test_bundle_targets_autocad_2024_only():
    root = ET.parse(BUNDLE / "PackageContents.xml").getroot()
    assert root.attrib["AppVersion"] == "1.0.1"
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
    for command in ("c:SODKGEN", "c:SODKUPDATE", "c:SODKABOUT"):
        assert f"(defun {command}" in source
    assert "(entmake (list" in source
    assert "entmakex" not in source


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
    assert "ApplicationPlugins\\SODK2024.bundle" in script
    assert "SODK2024.bundle\\*" in script
