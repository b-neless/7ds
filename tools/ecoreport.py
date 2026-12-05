#!/usr/bin/env python3
"""Summarises cmd/ecosim CSV runs into ECOSYSTEM_REPORT.md tables.

    python3 tools/ecoreport.py RUNDIR > section.md

RUNDIR holds sSEED_1k.csv and sSEED_10k.csv files from
    go run ./cmd/ecosim -seed S -years N -csv sS_1k.csv
"""
import csv, glob, os, re, statistics, sys

SPECIES = ["rabbit", "deer", "boar", "wolf", "fox", "hedgehog", "duck", "vole"]

def load(path):
    return [r for r in csv.DictReader(open(path)) if r.get("mast") not in (None, "")]

def window(rows, years):
    return [r for r in rows if int(r["year"]) <= years]

def stats(rows, sp):
    pops = [int(r[sp + "_pop"]) for r in rows if int(r["year"]) >= 10] or [int(r[sp + "_pop"]) for r in rows]
    mean = statistics.mean(pops)
    # a crash: falling below half the run's mean; a recovery: back above 90% of it
    crashes = rec = 0
    down = False
    for v in pops:
        if not down and v < mean * 0.5:
            down, crashes = True, crashes + 1
        elif down and v >= mean * 0.9:
            down, rec = False, rec + 1
    ext = next((int(r["year"]) for r in rows if int(r[sp + "_pop"]) == 0), None)
    births = sum(int(r[sp + "_births"]) for r in rows)
    deaths = sum(int(r[sp + "_" + k]) for r in rows for k in ("starved", "killed", "old", "ill", "hunted", "other"))
    lost = sum(1 for a, b in zip(rows, rows[1:]) if int(a[sp + "_valley"]) > 0 and int(b[sp + "_valley"]) == 0)
    return min(pops), mean, max(pops), crashes, rec, births, deaths, lost, ext

def table(rows, title):
    out = [f"\n**{title}** ({len(rows)} years)\n",
           "| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |",
           "|---|---:|---:|---:|---:|---:|---:|---:|---:|---|"]
    for sp in SPECIES:
        mn, mean, mx, cr, rec, b, d, lost, ext = stats(rows, sp)
        out.append(f"| {sp} | {mn} | {mean:.0f} | {mx} | {cr} | {rec} | {b:,} | {d:,} | {lost} | {'year %d' % ext if ext else 'no'} |")
    food = [float(r["grass"]) + float(r["browse"]) for r in rows]
    dr = sum(1 for r in rows if float(r["summer"]) < 0.75)
    hw = sum(1 for r in rows if float(r["winter"]) > 1.4)
    mast = sum(1 for r in rows if r["mast"] == "true")
    out.append(f"\nFood (mean standing grass and browse): min {min(food):.0f}, mean {statistics.mean(food):.0f}, max {max(food):.0f}. "
               f"Climate: {dr} drought summers, {hw} hard winters, {mast} mast autumns.")
    return "\n".join(out)

def main():
    d = sys.argv[1]
    parts = []
    for path in sorted(glob.glob(os.path.join(d, "s*_10k.csv"))):
        seed = re.search(r"s(\d+)_10k", path).group(1)
        rows = load(path)
        parts.append(f"\n### Seed {seed}: 10,000 years\n")
        for n in (100, 500, 1000):
            parts.append(table(window(rows, n), f"First {n:,} years"))
        parts.append(table(rows, f"All {len(rows):,} years"))
    for path in sorted(glob.glob(os.path.join(d, "s*_1k.csv"))):
        seed = re.search(r"s(\d+)_1k", path).group(1)
        rows = load(path)
        parts.append(f"\n### Seed {seed}: 1,000 years\n")
        for n in (100, 500):
            parts.append(table(window(rows, n), f"First {n} years"))
        parts.append(table(rows, "All 1,000 years"))
    print("\n".join(parts))

main()
