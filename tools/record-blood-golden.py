#!/usr/bin/env python3
"""Record the Blood testdata CLI's output as fixtures for the Go tests.

Usage: python3 -I tools/record-blood-golden.py path/to/blood/testdata > testdata/blood-cli.json

Build the Blood CLI from coreyhaines31/blood-test-data (branch feature/test-data-v1, commit
54b55b44a588c432fc9523ecc805031ccec20f81) with Blood 0.0.24 first. The Go tests compare the Go
CLI's stdout, stderr and exit status with every recorded case. Development only: nothing at
build or run time needs Python or Blood.
"""
import json
import subprocess
import sys

KINDS = ["person", "people", "first-name", "last-name", "name", "email", "phone", "street",
         "city", "state", "postal-code", "address", "company", "date"]

CASES = [
    # README and smoke test examples.
    ["person", "--seed", "42"],
    ["people", "--seed", "42", "--count", "5", "--format", "csv"],
    ["email", "--seed", "demo"],
    ["email", "--seed", "demo", "--json"],
    ["date", "--seed", "7", "--from", "2020-01-01", "--to", "2026-12-31"],
    ["person", "--seed", "42", "--json"],
    ["company", "--seed", "2", "--count", "4", "--format", "csv"],
    ["people", "--seed", "42"],
    ["people", "--seed", "demo", "--json"],
    ["people", "--count", "25", "--from", "1999-01-01", "--to", "1999-01-31", "--format", "csv"],
    ["date", "--seed", "7", "--count", "20", "--from", "2024-12-30", "--to", "2025-01-01"],
    ["date", "--seed", "x", "--count", "10", "--from", "0001-01-01", "--to", "9999-12-31", "--json"],
    ["city", "--count", "0"],
    ["city", "--count", "0", "--json"],
    ["people", "--count", "0", "--format", "csv"],
    ["city", "--count", "+007"],
    ["email", "--seed", "18446744073709551615", "--count", "3"],
    ["email", "--seed", "99999999999999999999", "--count", "3"],
    ["email", "--seed", "-1"],
    ["name", "--seed", "emoji \U0001F389", "--count", "3"],
    ["email", "--seed=a=b"],
    ["--seed", "5", "city", "--count", "3"],
    ["email", "--json", "--format=text"],
    ["email", "--format", "csv", "--json"],
    # Help and version.
    ["--help"], ["help"], ["person", "-h"], ["email", "--seed", "--help"], ["--version"],
    # Bad input.
    [], [""], ["-"], ["--"], ["--=x"], ["robot"], ["email", "extra"], ["email", "--colour"],
    ["email", "--seed"], ["email", "--seed="], ["people", "--count", "-3"],
    ["people", "--count", "ten"], ["people", "--count", "+"], ["people", "--count", "++5"],
    ["people", "--count", " 5"], ["people", "--count", "18446744073709551616"],
    ["people", "--count", "100001"], ["email", "--format", "xml"], ["email", "--format"],
    ["date", "--from", "2020-02-30"], ["date", "--to", "12/31/2026"],
    ["date", "--from", "0000-01-01"], ["date", "--from", "2020-13-01"],
    ["date", "--from", "2026-01-02", "--to", "2026-01-01"], ["person", "--from", "2010-01-01"],
    ["people", "--to", "1949-12-31"], ["email", "--from", "2020-01-01"],
    ["email", "--json=yes"], ["--count", "x"], ["--seed", "1"],
]
for kind in KINDS:
    for seed in ["0", "3", "demo"]:
        CASES.append([kind, "--seed", seed])
        CASES.append([kind, "--seed", seed, "--count", "12", "--format", "csv"])
        CASES.append([kind, "--seed", seed, "--count", "4", "--json"])


def main():
    blood = sys.argv[1]
    out = []
    for args in CASES:
        p = subprocess.run([blood] + args, capture_output=True, check=False)
        out.append({
            "args": args,
            "stdout": p.stdout.decode("utf-8"),
            "stderr": p.stderr.decode("utf-8"),
            "code": p.returncode,
        })
    json.dump(out, sys.stdout, ensure_ascii=False, indent=1)
    sys.stdout.write("\n")


if __name__ == "__main__":
    main()
