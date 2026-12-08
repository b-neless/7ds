#!/usr/bin/env python3
"""Builds REQUIREMENTS.md: every section of every specification the user
has sent, with its implementation status.

    python3 tools/reqs.py /mnt/user-data/uploads > REQUIREMENTS.md

Statuses come from tools/req_status.tsv (doc key, section pattern, status,
note, and optionally the level reached). A section with no entry is listed
as Open: nothing is hidden.

Levels (LIFE §206) run Designed, Defined, Partially implemented,
Functional, Integrated, Accessible, Tested, Graphically complete. Where a
row doesn't name its level, it is worked out cautiously from the status:
Open is only Designed (written in a specification), Partial and Ongoing
are Partially implemented, Done is Tested when its note names the test
that proves it and Functional otherwise. Integrated, Accessible and
Graphically complete are never assumed: a row has to claim them.
"""
import hashlib, os, re, sys

ORDER = [  # (file id, short key, when it was sent) in the order received
    ("73ef1d96", "LEGENDS", "Original master prompt (adapted to the original EVERWOVEN setting)"),
    ("7df1212b", "ULTIMATE", "Ultimate master game development prompt"),
    ("99730f96", "ARCH", "Master development requirements: architecture, simulation, quality"),
    ("d3230db2", "SIN1", "SIN: ultimate administration system"),
    ("600799fb", "SIN2", "Master prompt 2: SIN"),
    ("2485329e", "LR1", "The Living Realms"),
    ("096b6d24", "LR2", "The Living Realms expansion"),
    ("346e57b4", "LR3", "The Living Realms expansion"),
    ("a64f2836", "LR4", "The Living Realms expansion"),
    ("702c98b9", "LR5", "The Living Realms expansion"),
    ("3ac526cd", "LR6", "The Living Realms expansion"),
    ("f3e9efff", "GFX1", "Complete graphical and presentation upgrade"),
    ("4eb5f3bf", "GFX2", "Critical graphical overhaul"),
    ("3755be80", "DPLOCK", "Visual direction lock: Diamond/Pearl"),
    ("5c960a19", "PIXEL", "Diamond/Pearl pixel art reconstruction"),
    ("3536f4b1", "UI", "Complete UI, UX and presentation overhaul"),
    ("37020814", "ECO", "Complete persistent animal life and ecosystem simulation"),
    ("8bf1692d", "ENV3D", "Complete environmental 2.5D and 3D graphical reconstruction"),
    ("e9c0cfd3", "WWL", "The World Without Limits (master expansion)"),
    ("30e2fac6", "FREE", "The Complete Freedom of Existence (supreme master expansion)"),
    ("4dbcda84", "BAL", "Natural world balance, intelligent inhabitants and civilisation expansion"),
    ("0b2f545a", "LEGACY", "The Art of Living, Learning and Leaving a Legacy (martial arts, schools, hobbies, beauty, legacy)"),
    ("a1ef81eb", "FISH", "Complete fishing, aquatic ecosystems, animal interaction and companionship"),
    ("540b60b3", "ZOO", "Animal enclosures, zoos, wildlife parks, capture and animal management"),
    ("fb6ae831", "WORLD", "The Complete Living World (conversation, individual magic, birds, carrying, building mode, survival, guilds, academies, continents)"),
    ("86505370", "THREADS", "The Seven Threads: the complete magic expansion (powers, moves, Legendary Laws and abilities)"),
    ("e694f22c", "HUMAN", "The Human Experience (individual simulation, emotion, memory, knowledge, conversation, persuasion, family, play)"),
    ("5d34d374", "INTERACT", "The Complete Interactive World (accessibility loops, grief, gatherings, attention, romance, traps, cultures, caves, food, crafting)"),
    ("e11f550d", "LIFE", "The Ultimate Life and Immersion Expansion (hand crafting, emotes, dancing, bodily needs, looting, arenas, tournaments, childhood, time, journals, generations)"),
    ("18c8f213", "BIRTH", "The Beginning of Life: supreme corrective (natural birth instead of hero creation, genetics, infancy, childhood, parenting, one clock for a whole life)"),
    ("cae03e2d", "CAMERA", "Urgent camera jitter and rendering quality correction (subpixel camera, render resolution, stable sampling, frame pacing)"),
    ("7435fec0", "FIXES", "Master correction: sleeping, furniture, animations, infant movement, broken keybinds, interface functionality and wildlife realism"),
    ("b3aabafb", "SDV", "Definitive Stardew Valley-inspired visual reconstruction: art direction, rendering, sprites, environments, furniture, architecture, animation and UI"),
    ("6910e83d", "WBIRTH", "World generation and unrestricted birth location: no starting region, births selected from the whole living world, the mother's real location"),
    ("b16f10aa", "NOPLOT", "No Predetermined Life: emergent childhoods, changing family circumstances, survival, adoption, disappearances, no plot armour"),
]

CHAT = [  # requests sent as chat messages rather than files
    ("CHAT-1", "Run for hours perfecting all prompts to the detail; add extra things the world needs; research similar games for missing mechanics"),
    ("CHAT-2", "Never stop until everything is done"),
    ("CHAT-3", "Add a bestiary: see whether species are extinct; unlock entries when you discover them"),
    ("CHAT-4", "Ecosystem naturally sustainable and balanced; extinction possible but healthy ecosystems don't routinely collapse; common species very hard to eliminate, rare and isolated ones vulnerable; run 100/500/1,000/10,000-year simulations over several seeds recording fluctuations, births, deaths, extinctions, food and recovery; fix unintended mass extinctions; no respawning, minimum populations, immortal pairs or secret regeneration"),
    ("CHAT-5", "Do everything in all the prompts; nothing ever sent may go unimplemented"),
    ("CHAT-6", "Unrestricted emergent world habitation: NPCs settle anywhere (hermits, wanderers, refugees, nomads, settlers), build, dig shelters, treehouses, occupy caves, reclaim ruins; survivors of destroyed villages found new and underground communities; isolated families over generations, orphans, adoption, consanguinity with its consequences (non-graphic); every dwelling has a real history; nothing spawned on entry; persistent and simulated off-screen; possible without SIN; no two worlds alike"),
    ("CHAT-7", "Do literally everything said before; never skip anything; all prompts complete"),
    ("CHAT-8", "Permanent world setting restriction, strict medieval fantasy: no industrial, modern, steampunk or futuristic age however many years pass; no electrical technology, firearms, engines, vehicles, electronics; lightning stays magic; magic never disguises modern technology; applies to generation, NPC research, history and all future content"),
    ("CHAT-9", "The hero creation screen had no button to begin and text stacked on top of each other: fix it"),
    ("CHAT-10", "A button to check for a new version that updates the game automatically from the public GitHub"),
    ("CHAT-11", "Anything that can happen in life should have a chance of happening, at any age: parents abandoning you at birth, being kidnapped as a child, parents dying (agreed: never sexual harm of a child, in any form)"),
    ("CHAT-12", "Stop the game being flagged by virus detection"),
]

def headings(path):
    out = []
    for i, line in enumerate(open(path, encoding="utf-8", errors="replace"), 1):
        s = line.rstrip("\n")
        m = re.match(r"^(#{1,4})\s+(.*)", s)
        if m:
            out.append((len(m.group(1)), m.group(2).strip()))
        elif path.endswith("5c960a19-attachment.txt") and re.match(r"^\d+\.\s+\S", s):
            out.append((3, s.strip()))
    return out

def load_status(path):
    rules = []
    if os.path.exists(path):
        for line in open(path, encoding="utf-8"):
            if not line.strip() or line.startswith("#"):
                continue
            parts = line.rstrip("\n").split("\t")
            while len(parts) < 5:
                parts.append("")
            rules.append(parts[:5])
    return rules

LEVELS = ["Designed", "Defined", "Partially implemented", "Functional", "Integrated", "Accessible", "Tested", "Graphically complete"]

def level_for(st, note, claimed):
    if claimed:
        return claimed
    if st == "Open":
        return "Designed"
    if st in ("Partial", "Ongoing"):
        return "Partially implemented"
    if re.search(r"\bTest[A-Z]\w+", note):
        return "Tested"
    return "Functional"

def status_for(rules, key, title):
    for k, pat, st, note, lvl in rules:
        if (k == key or k == "*" and key != "CHAT") and re.search(pat, title, re.I):
            return st, note, level_for(st, note, lvl)
    return "Open", "", "Designed"

def main():
    up = sys.argv[1]
    rules = load_status(os.path.join(os.path.dirname(__file__), "req_status.tsv"))
    seen = set()
    counts = {}
    levels = {}
    body = []
    for fid, key, desc in ORDER:
        path = os.path.join(up, fid + "-attachment.txt")
        if not os.path.exists(path):
            body.append(f"\n## {key}: {desc}\n\n(Source file not available here.)\n")
            continue
        h = hashlib.sha1(open(path, "rb").read()).hexdigest()
        if h in seen:
            continue
        seen.add(h)
        hs = headings(path)
        title = hs[0][1] if hs else desc
        body.append(f"\n## {key}: {desc}\n\n| § | Requirement | Status | Level | Notes |\n|---|---|---|---|---|")
        for lvl, t in hs:
            if lvl == 1 and re.match(r"(EVERWOVEN|THE WORLD|THE LIVING|ULTIMATE|MASTER|THE SEVEN|FINAL|EVERWOVEN:)", t):
                continue
            st, note, lv = status_for(rules, key, t)
            if lvl <= 1 and not re.match(r"\d+\.\s", t) or re.match(r"(VOLUME|PART|SECTION)\b", t):
                body.append(f"| | **{t}** | | | |")
                continue
            counts[st] = counts.get(st, 0) + 1
            levels[lv] = levels.get(lv, 0) + 1
            body.append(f"| {key} | {t.replace('|', '/')} | {st} | {lv} | {note} |")
    body.append("\n## Requests sent in chat\n\n| § | Requirement | Status | Level | Notes |\n|---|---|---|---|---|")
    for key, text in CHAT:
        st, note, lv = status_for(rules, "CHAT", key)
        counts[st] = counts.get(st, 0) + 1
        levels[lv] = levels.get(lv, 0) + 1
        body.append(f"| {key} | {text} | {st} | {lv} | {note} |")
    head = ["# EVERWOVEN requirements register", "",
            "Every section of every specification and every request sent so far, with its honest status. "
            "Generated by `tools/reqs.py` from the original documents; statuses live in `tools/req_status.tsv`. "
            "Nothing is removed from this list when it is hard: a section stays Open until it is built and tested in the game.", "",
            "Statuses: **Done** (built, in the game, tested), **Partial** (some of it is in the game; the note says what is missing), "
            "**Open** (not built yet), **Adapted** (built in a changed form to keep within the project's rules: original IP only, adults-only romance, non-graphic handling of disturbing themes).", "",
            "Levels: **Designed** (written in a specification, nothing more), **Defined** (its data or rules exist in the game but it doesn't act yet), "
            "**Partially implemented**, **Functional** (works in the game), **Integrated** (works together with the systems around it), "
            "**Accessible** (reachable in ordinary play, without SIN, with what the world provides), **Tested** (an automated test proves it), "
            "**Graphically complete** (looks finished on screen). A row's level is worked out cautiously from its status unless the row claims one: "
            "Done counts as Tested only when its note names the test, and Integrated, Accessible and Graphically complete are never assumed.", "",
            "Totals: " + ", ".join(f"{k} {v}" for k, v in sorted(counts.items())) + ".", "",
            "By level: " + ", ".join(f"{k} {levels[k]}" for k in LEVELS if k in levels) + ".", ""]
    print("\n".join(head + body))

main()
