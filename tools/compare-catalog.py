"""Produce an editorial queue, not a list of confirmed exclusives.

Run offline tests without credentials. For a fresh comparison, explicitly
provide the IGDB client ID/secret in the environment and a new output path.
Only public hardware IDs are sent. No account, library or title is uploaded.
Output contains totals and Wikidata identifiers, never IGDB records or art.
"""
from collections import defaultdict
from datetime import datetime, timezone
import argparse
import csv
import gzip
import http.client
import json
import os
import re
from pathlib import Path
import time
import unicodedata
import urllib.parse

ROOT = Path(__file__).resolve().parents[1] / "internal"
HARDWARE = json.loads((ROOT / "platform/igdb.json").read_text(encoding="utf8"))


def post(host, path, body, headers):
    for attempt in range(5):
        conn = http.client.HTTPSConnection(host, timeout=30)
        try:
            conn.request("POST", path, body, headers)
            response = conn.getresponse()
            payload = response.read(2_000_001)
            if response.status == 200 and len(payload) <= 2_000_000:
                return json.loads(payload)
            if response.status not in {408, 429, 500, 502, 503, 504}:
                raise RuntimeError(f"{host} HTTP {response.status}")
        except (OSError, http.client.HTTPException):
            pass
        finally:
            conn.close()
        time.sleep(2**attempt)
    raise RuntimeError(f"{host} unavailable")


def connect():
    client = os.environ["ONELEFT_IGDB_CLIENT_ID"]
    auth = post("id.twitch.tv", "/oauth2/token", urllib.parse.urlencode({
        "client_id": client,
        "client_secret": os.environ["ONELEFT_IGDB_CLIENT_SECRET"],
        "grant_type": "client_credentials",
    }), {"Content-Type": "application/x-www-form-urlencoded"})
    return {"Client-ID": client, "Authorization": "Bearer " + auth["access_token"],
            "Content-Type": "text/plain", "Accept": "application/json"}


def records(headers, hardware, cutoff):
    cursor = 0
    while True:
        # Require a single listed machine. Include expanded games such as
        # Pokkén Tournament DX. Omit bundles, ports and alternate packages.
        # A positive result is still not proof that another release doesn't exist.
        query = ("fields name,first_release_date,platforms,game_type,game_status,ports;"
                 f" where platforms={{{hardware}}} & id>{cursor}"
                 f" & first_release_date < {cutoff} & version_parent=null"
                 " & game_type=(0,8,9,10); sort id asc; limit 500;")
        time.sleep(.36)
        page = post("api.igdb.com", "/v4/games", query, headers)
        if not isinstance(page, list):
            raise ValueError("Invalid page")
        for game in page:
            if game["id"] <= cursor or game["platforms"] != [hardware]:
                raise ValueError("Check provider pagination and syntax")
            cursor = game["id"]
            if game.get("game_status", 0) in (0, 5, 8) and not game.get("ports"):
                yield game
        if len(page) < 500:
            break


def normalize(s):
    s = re.sub(r"([^\W_])[+＋](?=$|[^\w+＋])", r"\1 plus ", s)
    return " ".join("".join(c if c.isalnum() else " " for c in unicodedata.normalize(
        "NFD", s.casefold()) if not unicodedata.combining(c)).split())


def queue():
    index = defaultdict(lambda: defaultdict(set))
    single = defaultdict(set)
    with gzip.open(ROOT / "catalog/games.tsv.gz", "rt", encoding="utf8") as data:
        for row in csv.reader(data, delimiter="\t", quoting=csv.QUOTE_NONE):
            ref, year, machines = row[:3]
            if machines in HARDWARE:
                single[machines].add(ref)
            if int(year) > 0:
                for machine in machines.split(","):
                    for name in row[6:]:
                        index[machine][normalize(name), int(year)].add(ref)
    return index, single


def compare(index, single, reviewed, games):
    matches = defaultdict(int)
    eligible = 0
    for game in games:
        eligible += 1
        year = datetime.fromtimestamp(game["first_release_date"], timezone.utc).year
        refs = index.get((normalize(game["name"]), year), set())
        if len(refs) == 1:
            ref, = refs
            if ref in single:
                matches[ref] += 1
    overlap = {ref for ref, count in matches.items() if count == 1}
    return dict(index=len(single), external=eligible, matched=len(overlap),
                queue=sorted(overlap - reviewed), reviewedMatches=sorted(overlap & reviewed))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("systems", nargs="*")
    opts = parser.parse_args()
    if opts.output.exists() or not set(opts.systems) <= set(HARDWARE):
        parser.error("Choose a new path and valid platform IDs")
    headers = connect()
    now = datetime.now(timezone.utc)
    cutoff = int(now.replace(hour=0, minute=0, second=0, microsecond=0).timestamp())
    reviewed = set(json.loads((ROOT / "library/evidence.json").read_text(encoding="utf8")))
    index, single = queue()
    systems = {}
    for code in opts.systems or HARDWARE:
        games = (g for hardware in HARDWARE[code] for g in records(headers, hardware, cutoff))
        result = compare(index[code], single[code], reviewed, games)
        systems[code] = result
        print(code, result["index"], result["external"] if HARDWARE[code] else "-",
              result["matched"], len(result["queue"]), flush=True)
    with opts.output.open("x", encoding="utf8") as file:
        json.dump(dict(date=str(now.date()), systems=systems), file, indent=2)
        file.write("\n")


if __name__ == "__main__":
    main()
