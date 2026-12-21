"""Pack only counts and the CC0 IDs to review. Never ingest provider records."""
import argparse
import gzip
import json
from pathlib import Path
import csv

ROOT = Path(__file__).resolve().parents[1] / "internal"


def pack(comparison):
    systems = comparison["systems"]
    mapping = json.loads((ROOT / "platform/igdb.json").read_text())
    evidence = json.loads((ROOT / "library/evidence.json").read_text())
    if set(systems) != set(mapping):
        raise ValueError("Incomplete comparison")
    names = {}
    with gzip.open(ROOT / "catalog/games.tsv.gz", "rt", encoding="utf8") as data:
        for row in csv.reader(data, delimiter="\t", quoting=csv.QUOTE_NONE):
            names[row[0]] = row[2], row[6].casefold()
    result = {}
    for sys, entry in systems.items():
        ids = set(entry["queue"]) | set(entry["reviewedMatches"])
        if len(ids) != entry["matched"] or any(names[ref][0] != sys for ref in ids):
            raise ValueError("Review the source index and platform mapping")
        result[sys] = {
            "index": entry["index"], "external": entry["external"],
            "matched": len(ids), "compared": bool(mapping[sys]),
            "queue": sorted(ids - evidence.keys(), key=lambda k: (names[k][1], k)),
        }
    data = json.dumps(dict(date=comparison["date"], systems=result), separators=(",", ":")).encode()
    with gzip.GzipFile(filename="", fileobj=(ROOT / "catalog/review.json.gz").open("wb"),
                       mode="wb", mtime=0) as output:
        output.write(data)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("report", type=Path)
    pack(json.loads(parser.parse_args().report.read_text(encoding="utf8")))
