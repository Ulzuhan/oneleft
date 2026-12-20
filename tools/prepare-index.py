"""Pack only CC0 structured game facts, never artwork, reviews or site accounts.
Run from the project root with a path to the local focalnull-data checkout.
"""
from collections import Counter
from pathlib import Path
import gzip
import hashlib
import json
import re
import subprocess
import sys
import unicodedata

REVISION = "48823a992034edc1907def8e9f58339213935cba"
REGISTRY = json.loads((Path(__file__).resolve().parents[1] / "internal/platform/systems.json").read_text(encoding="utf-8"))
SYSTEMS = {ref: code for code, system in REGISTRY.items() for ref in system["refs"]}
if len(SYSTEMS) != sum(len(p["refs"]) for p in REGISTRY.values()):
    raise ValueError("A Wikidata platform ID maps to more than one system")
CATEGORIES = {
    "platformer": r"platform game",
    "racing": r"racing video game|kart racing|driving game",
    "rpg": r"role-playing|roleplaying",
    "sport": r"sports video game|football video game|basketball video game",
    "strategy": r"strategy video game|real-time strategy|turn-based strategy|tower defense",
    "puzzle": r"puzzle video game|hidden object game|maze video game",
    "explore": r"metroidvania|exploration game",
    "mystery": r"detective video game|mystery video game",
    "sim": r"simulation video game|simulation game|flight simulator|city-building game",
    "adventure": r"adventure (game|video game)|point-and-click adventure|interactive fiction",
    "action": r"shooter|action game|fighting game|beat 'em up|shoot 'em up|hack and slash",
}

def clean(s):
    s = unicodedata.normalize("NFC", s)
    return " ".join("".join(" " if unicodedata.category(c) in {"Cc", "Cf", "Cs"} else c for c in s).split())

def pack(game, labels, current):
    if not game.get("is_game") or not re.fullmatch("Q[1-9][0-9]+", game["id"]):
        return
    systems = list(dict.fromkeys(SYSTEMS[p] for p in game.get("platforms", []) if p in SYSTEMS))
    if not systems:
        return
    years = [int(x["time"][:4]) for x in game.get("release_dates", [])
             if x.get("rank") != "deprecated" and x.get("precision", 0) >= 9
             and re.match(r"^[0-9]{4}-", x.get("time", ""))]
    year = min(years, default=0)
    if year and not 1950 <= year <= current:
        return
    names = []
    for lang in ("en", "mul", "es", "de", "fr"):
        name = clean(game.get("labels", {}).get(lang, ""))
        if name and name not in names and len(name) <= 200:
            names.append(name)
    if not names:
        return
    for lang in ("es", "en", "fr", "de"):
        for alt in game.get("aliases", {}).get(lang, [])[:3]:
            alt = clean(alt)
            if 1 < len(alt) <= 120 and alt not in names:
                names.append(alt)

    def label(q):
        info = labels.get(q, {})
        return clean(info.get("en") or info.get("mul") or "")

    developers = list(dict.fromkeys(filter(None, map(label, game.get("developers", [])))))
    studio = " / ".join(developers[:2])
    if len(studio) > 105:
        studio = developers[0] if len(developers[0]) <= 105 else ""
    tags = " / ".join(map(label, game.get("genres", []))).lower()
    genre = next((k for k, expr in CATEGORIES.items() if re.search(expr, tags)), "unknown")
    ids = [v for v in game.get("steam", []) if re.fullmatch(r"[0-9]{1,10}", v) and 0 < int(v) <= 4294967295]
    return [game["id"], str(year), ",".join(systems), genre, studio, ",".join(ids), *names[:12]]

def build(root):
    rev = subprocess.check_output(["git", "-C", root, "rev-parse", "HEAD"], text=True).strip()
    if rev != REVISION:
        raise ValueError("Review updates and pin the data revision before rebuilding")
    folder = root / "sources/wikidata-details"
    labels = json.loads((folder / "labels.json").read_text(encoding="utf-8"))
    current = int(labels["as_of"][:4])
    files = sorted((folder / "games").glob("*.json"))
    if len(files) != 1000:
        raise ValueError("Incomplete dataset")
    items = []
    for file in files:
        for game in json.loads(file.read_text(encoding="utf-8")):
            row = pack(game, labels["items"], current)
            if row:
                items.append(row)
    if len(items) < 100000 or len(set(item[0] for item in items)) != len(items):
        raise ValueError("Unexpected or duplicate entries")
    items.sort(key=lambda x: int(x[0][1:]))
    data = "".join("\t".join(row) + "\n" for row in items).encode()
    dst = Path("internal/catalog")
    with gzip.GzipFile(str(dst / "games.tsv.gz"), "wb", compresslevel=9, mtime=0) as f:
        f.write(data)
    apps = Counter(k for row in items if row[5] for k in row[5].split(","))
    counts = Counter(s for item in items for s in item[2].split(","))
    manifest = {
        "source": "https://github.com/focalnull/focalnull-data/tree/"+rev+"/sources/wikidata-details",
        "license": "https://creativecommons.org/publicdomain/zero/1.0/",
        "date": labels["as_of"],
        "titles": len(items),
        "platforms": {k: counts[k] for k in sorted(REGISTRY)},
        "unambiguousAppIDs": sum(v == 1 for v in apps.values()),
        "sha256": hashlib.sha256(data).hexdigest()
    }
    (dst / "release.json").write_text(json.dumps(manifest, indent=2)+"\n", encoding="utf-8")
    print(manifest)

if __name__ == "__main__":
    build(Path(sys.argv[1]))
