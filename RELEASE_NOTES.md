# Everwoven — pre-alpha

**Download:** `Everwoven.exe` below (one file, about 4 MB, Windows 10/11 64-bit). Double-click it to play. There is nothing to install or extract, and no internet is needed.

## What to expect

A first playable slice: the village of Thistledown and its 18 villagers living their days, with the tavern, shops, the chapel on the hill, the Warden Post, the farm, the woods and the old mine. The prologue questline takes roughly 1–2 hours, and you're free to ignore it and just live there.

The visuals, the world size and most of the long-term systems are about to change a great deal. The plan is in `DEVELOPMENT_ROADMAP.md` in the repository.

## Known limitations

- **Unsigned executable:** your browser may ask whether to keep the file, and Windows SmartScreen may say "Windows protected your PC". Click *Keep*, then *More info → Run anyway*.
- Audio and controller support are implemented but have not yet been verified on physical hardware.
- No crafting, building, companions, families or SIN administration yet. The story ends after the prologue.

## Files the game creates

`%APPDATA%\Everwoven\`:
- `settings.json`
- `slot1.json` to `slot3.json`, each with a `.bak` copy
- `screenshots\` (F12)
- `crash.txt` (only if something goes wrong; please share it)

Saves from earlier *Legends of Hearthmoor* builds are copied from `%APPDATA%\LegendsOfHearthmoor\` the first time Everwoven runs.
