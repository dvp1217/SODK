#!/usr/bin/env python3
"""Проверка JSON, CSV и HTML тестового проекта СОДК."""

import csv
import json
import sys
from pathlib import Path

for stream in (sys.stdout, sys.stderr):
    if hasattr(stream, "reconfigure"):
        stream.reconfigure(encoding="utf-8", errors="backslashreplace")

HERE = Path(__file__).resolve().parent
EXPECTED = json.loads((HERE / "fixtures" / "expected-summary.json").read_text(encoding="utf-8"))


def main() -> int:
    if len(sys.argv) not in (3, 4):
        print("Использование: verify_demo.py результат.json ведомость.csv [черновой-комплект.html]", file=sys.stderr)
        return 2

    result_path, csv_path = map(Path, sys.argv[1:3])
    html_path = Path(sys.argv[3]) if len(sys.argv) == 4 else None
    response = json.loads(result_path.read_text(encoding="utf-8"))
    assert response["schemaVersion"] == 1
    variants = {item["strategy"]["id"]: item for item in response["variants"]}
    assert set(variants) == set(EXPECTED), f"неожиданный набор вариантов: {sorted(variants)}"

    for strategy_id, expected in EXPECTED.items():
        actual = variants[strategy_id]
        for key, value in expected.items():
            assert actual[key] == value, (
                f"{strategy_id}.{key}: ожидалось {value!r}, получено {actual[key]!r}"
            )
        assert len(actual["runs"]) == 3, f"{strategy_id}: ожидалось три трассы"
        for run in actual["runs"]:
            assert run["feasible"] is True, f"{strategy_id}/{run['id']} нет допустимого решения"
            assert run["maxZoneM"] <= actual["targetZoneM"] + 0.001
            assert abs(sum(zone["lengthM"] for zone in run["zones"]) - run["lengthM"]) <= 0.003

    with csv_path.open(newline="", encoding="utf-8-sig") as stream:
        rows = list(csv.reader(stream, delimiter=";"))
    assert rows, "файл CSV пуст"
    column_count = len(rows[0])
    assert column_count == 18, f"ожидалось 18 столбцов CSV, получено {column_count}"
    assert all(len(row) == column_count for row in rows), "число столбцов в строках CSV различается"
    assert any(row[0] == "META" and row[1] == "balanced" and row[7] == "true" for row in rows)
    assert any(row[0] == "POINT" for row in rows), "в CSV нет записей о точках"
    assert any(row[0] == "ZONE" for row in rows), "в CSV нет записей о зонах"

    if html_path is not None:
        report = html_path.read_text(encoding="utf-8")
        for expected_text in (
            "Состав комплекта и общие данные",
            "Сравнение вариантов размещения",
            "Схема контрольных точек",
            "Ведомость контрольных точек и зон",
            "Схема электрических соединений",
            "Незаполненные или неполные исходные данные",
            "НЕ ЗАДАНО",
            "Нет исходных назначений",
            "не подтверждает соответствие нормам",
        ):
            assert expected_text in report, f"в HTML-комплекте отсутствует раздел {expected_text!r}"
        assert "<svg" in report, "в HTML-комплекте нет схемы трассы"
        assert "\ufffd" not in report, "в HTML-комплекте повреждена кодировка текста"

    print("Проверка примера СОДК: УСПЕХ (4 варианта, 3 трассы, JSON + CSV + HTML)")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as error:
        print(f"::error title=Проверка тестового проекта::{type(error).__name__}: {error}", file=sys.stdout)
        raise
