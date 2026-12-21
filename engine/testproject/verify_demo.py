#!/usr/bin/env python3
"""Verify the SODK engine sample project's JSON and semicolon-CSV outputs."""

import csv
import json
import sys
from pathlib import Path


HERE = Path(__file__).resolve().parent
EXPECTED = json.loads((HERE / "fixtures" / "expected-summary.json").read_text(encoding="utf-8"))


def main() -> int:
    if len(sys.argv) != 3:
        print("usage: verify_demo.py result.json schedule.csv", file=sys.stderr)
        return 2

    result_path, csv_path = map(Path, sys.argv[1:])
    response = json.loads(result_path.read_text(encoding="utf-8"))
    assert response["schemaVersion"] == 1
    variants = {item["strategy"]["id"]: item for item in response["variants"]}
    assert set(variants) == set(EXPECTED), f"unexpected strategies: {sorted(variants)}"

    for strategy_id, expected in EXPECTED.items():
        actual = variants[strategy_id]
        for key, value in expected.items():
            assert actual[key] == value, (
                f"{strategy_id}.{key}: expected {value!r}, got {actual[key]!r}"
            )
        assert len(actual["runs"]) == 3, f"{strategy_id}: expected three runs"
        for run in actual["runs"]:
            assert run["feasible"] is True, f"{strategy_id}/{run['id']} infeasible"
            assert run["maxZoneM"] <= actual["targetZoneM"] + 0.001
            assert abs(sum(zone["lengthM"] for zone in run["zones"]) - run["lengthM"]) <= 0.003

    with csv_path.open(newline="", encoding="utf-8-sig") as stream:
        rows = list(csv.reader(stream, delimiter=";"))
    assert rows, "CSV output is empty"
    column_count = len(rows[0])
    assert column_count == 18, f"expected 18 CSV columns, got {column_count}"
    assert all(len(row) == column_count for row in rows), "CSV rows have inconsistent column counts"
    assert any(row[0] == "META" and row[1] == "balanced" and row[7] == "true" for row in rows)
    assert any(row[0] == "POINT" for row in rows), "CSV has no point records"
    assert any(row[0] == "ZONE" for row in rows), "CSV has no zone records"

    print("SODK test project: PASS (4 strategies, 3 routes, JSON + CSV)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
