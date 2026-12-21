"""Find review candidates in the bundled Wikidata index, without touching user data.

Run after refreshing the index. A single platform in a source is only a
candidate. Validate with the publisher before adding a release to a challenge.
"""
import argparse
import csv
import gzip
import json
import re
import unicodedata
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1] / "internal"


def normalize(value):
    value = re.sub(r"([^\W_])[+＋](?=$|[^\w+＋])", r"\1 plus ", value)
    return "".join(
        c for c in unicodedata.normalize("NFKD", value.casefold()) if c.isalnum()
    )


def report(system, terms):
    with (ROOT / "library/editions.csv").open(encoding="utf8") as catalog:
        roster = {row["wikidata"]: row for row in csv.DictReader(catalog)}
    evidence = json.loads((ROOT / "library/evidence.json").read_text(encoding="utf8"))
    index = json.loads((ROOT / "catalog/release.json").read_text(encoding="utf8"))
    if system not in index["platforms"]:
        raise SystemExit("Unknown platform")
    print(f"Index {index['date']} · {system} · single-system candidates require manual review")
    candidates, reviewed, excluded, conflicts, found = [], [], [], [], set()
    with gzip.open(ROOT / "catalog/games.tsv.gz", "rt", encoding="utf8") as f:
        for row in csv.reader(f, delimiter="\t", quoting=csv.QUOTE_NONE):
            ref, year, hardware = row[:3]
            keys = hardware.split(",")
            release = roster.get(ref, {})
            if system not in keys and release.get("platforms") != system:
                continue
            if terms and not any(t in normalize(" ".join(row[6:])) for t in terms):
                continue
            found.add(ref)
            item = f"{year}  {row[6]}  https://www.wikidata.org/wiki/{ref}"
            if release.get("platforms") == system:
                proof = evidence.get(ref, {})
                reviewed.append(f"{item}  {proof.get('reviewed')}  {proof.get('source')}")
                if hardware != system or proof.get("native") != system:
                    conflicts.append(f"{item}  {hardware}")
            elif ref in evidence and not evidence[ref].get("id"):
                proof = evidence[ref]
                excluded.append(f"{item}  {proof['format']}  {proof['reviewed']}  {proof['source']}")
            elif keys == [system] and ref not in evidence:
                candidates.append(item)
    for label, lines in [
        ("Unreviewed", candidates),
        ("Review source discrepancies", conflicts),
        ("Excluded with evidence", excluded),
        ("Reviewed", reviewed),
    ]:
        print(f"\n{label} ({len(lines)})")
        for line in sorted(lines):
            print(line)
    if not terms:
        missing = [ref for ref, row in roster.items()
                   if row["platforms"] == system and ref not in found]
        if missing:
            print("Missing from the current index", ", ".join(missing))
            return 1
    return int(bool(conflicts))


if __name__ == "__main__":
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("system", help="Platform code, e.g. sw or sw2")
    args.add_argument("terms", nargs="*", help="Optional title terms (match any)")
    request = args.parse_args()
    raise SystemExit(report(request.system, [normalize(t) for t in request.terms]))
