package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// SIN commands. Every administrative power is a command in one registry:
// the console types them and the SIN menus call the same commands, so the
// two can never disagree. Commands validate their arguments, report useful
// errors, change real game state, and are journalled; changes that alter
// the world take a snapshot first so they can be undone.

type sinCmd struct {
	Name    string
	Usage   string
	Desc    string
	Cat     string
	Mutates bool
	Run     func(c *sinCtx, a []string) (string, error)
}

type sinCtx struct {
	g *Game
	w *World
}

var sinCmds []*sinCmd
var sinIndex = map[string]*sinCmd{}

func reg(cat, name, usage, desc string, mut bool, run func(c *sinCtx, a []string) (string, error)) {
	c := &sinCmd{Name: name, Usage: usage, Desc: desc, Cat: cat, Mutates: mut, Run: run}
	sinCmds = append(sinCmds, c)
	sinIndex[name] = c
}

func alias(name, to string) { sinIndex[name] = sinIndex[to] }

// SinExec runs one console line (with or without the leading slash).
func (g *Game) SinExec(line string) (string, error) {
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "/"))
	if line == "" {
		return "", nil
	}
	f := splitArgs(line)
	// two-word commands ("npc heal", "player money") take precedence
	var cmd *sinCmd
	var args []string
	if len(f) >= 2 {
		if c, ok := sinIndex[strings.ToLower(f[0]+" "+f[1])]; ok {
			cmd, args = c, f[2:]
		}
	}
	if cmd == nil {
		if c, ok := sinIndex[strings.ToLower(f[0])]; ok {
			cmd, args = c, f[1:]
		}
	}
	if cmd == nil {
		sug := sinSuggest(line, 3)
		msg := "Unknown command \"" + f[0] + "\"."
		if len(sug) > 0 {
			msg += " Did you mean: /" + strings.Join(sug, ", /") + "?"
		}
		return "", errors.New(msg)
	}
	w := g.W
	if cmd.Mutates {
		g.pushUndo()
	}
	out, err := cmd.Run(&sinCtx{g: g, w: g.W}, args)
	if err != nil {
		if cmd.Mutates {
			g.popUndoUnused()
		}
		err = fmt.Errorf("%v  (usage: /%s)", err, cmd.Usage)
	}
	if w = g.W; w != nil && w.Admin != nil {
		res := out
		if err != nil {
			res = "error: " + err.Error()
		}
		w.Admin.Log = append(w.Admin.Log, AdminLogEntry{When: w.DateString() + " " + w.TimeString(), Command: "/" + line, Result: res})
		if len(w.Admin.Log) > 500 {
			w.Admin.Log = w.Admin.Log[len(w.Admin.Log)-500:]
		}
	}
	return out, err
}

func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	q := false
	for _, r := range s {
		switch {
		case r == '"':
			q = !q
		case r == ' ' && !q:
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// sinSuggest returns commands matching a partial line, for autocomplete.
func sinSuggest(prefix string, n int) []string {
	prefix = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(prefix), "/"))
	var out []string
	seen := map[string]bool{}
	for _, c := range sinCmds {
		if strings.HasPrefix(c.Name, prefix) && !seen[c.Name] {
			out = append(out, c.Name)
			seen[c.Name] = true
		}
	}
	if len(out) == 0 && prefix != "" {
		first := strings.Fields(prefix)[0]
		for _, c := range sinCmds {
			if strings.Contains(c.Name, first) && !seen[c.Name] {
				out = append(out, c.Name)
				seen[c.Name] = true
			}
		}
	}
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// ---------------------------------------------------------------------------
// argument helpers

func norm(s string) string {
	return strings.ToLower(strings.NewReplacer("_", " ", "-", " ").Replace(strings.TrimSpace(s)))
}

// findActor matches a person by name: exact, first name, prefix, then
// contains. Dead people are included (for revive and the life viewer).
func (c *sinCtx) findActor(name string) (*Actor, error) {
	q := norm(name)
	if q == "" {
		return nil, errors.New("name a person")
	}
	if q == "player" || q == "me" {
		return c.w.Player, nil
	}
	if id, err := strconv.Atoi(q); err == nil {
		if a := c.w.actorByID(id); a != nil {
			return a, nil
		}
	}
	var cands []*Actor
	for _, a := range c.w.Actors {
		if a.NPC == nil {
			continue
		}
		if norm(a.Name) == q {
			return a, nil
		}
		cands = append(cands, a)
	}
	for _, pass := range []func(n string) bool{
		func(n string) bool { return norm(firstName(n)) == q },
		func(n string) bool { return strings.HasPrefix(norm(n), q) },
		func(n string) bool { return strings.Contains(norm(n), q) },
	} {
		var m []*Actor
		for _, a := range cands {
			if pass(a.Name) {
				m = append(m, a)
			}
		}
		if len(m) == 1 {
			return m[0], nil
		}
		if len(m) > 1 {
			var ns []string
			for _, a := range m {
				ns = append(ns, a.Name)
			}
			return nil, fmt.Errorf("\"%s\" matches several people: %s", name, strings.Join(ns, ", "))
		}
	}
	return nil, fmt.Errorf("nobody called \"%s\"", name)
}

func parseItem(s string) (ItemID, error) {
	q := norm(s)
	for id, it := range Items {
		if it != nil && norm(it.Name) == q {
			return ItemID(id), nil
		}
	}
	var m []ItemID
	for id, it := range Items {
		if it != nil && strings.Contains(norm(it.Name), q) {
			m = append(m, ItemID(id))
		}
	}
	if len(m) == 1 {
		return m[0], nil
	}
	if len(m) > 1 {
		var ns []string
		for _, id := range m {
			ns = append(ns, Items[id].Name)
		}
		return 0, fmt.Errorf("\"%s\" could be: %s", s, strings.Join(ns, ", "))
	}
	return 0, fmt.Errorf("no item called \"%s\" (try /item list)", s)
}

func parseRace(s string) (Race, error) {
	q := norm(s)
	syn := map[string]Race{"human": Human, "sylph": Sylph, "fairy": Sylph, "stoneborn": Stoneborn, "duskborn": Duskborn, "vampire": Duskborn, "lumen": Lumen, "celestial": Lumen, "angel": Lumen, "goddess": Lumen,
		"wildkin": Wildkin, "beastfolk": Wildkin, "beast": Wildkin, "faelorn": Faelorn, "elf": Faelorn, "elves": Faelorn, "cinderkin": Cinderkin, "demon": Cinderkin, "wyrmblood": Wyrmblood, "dragon": Wyrmblood, "dragonblood": Wyrmblood, "giant": Giant, "hollowborn": Hollowborn}
	if r, ok := syn[q]; ok {
		return r, nil
	}
	return 0, fmt.Errorf("unknown race \"%s\" (human, sylph/fairy, stoneborn, duskborn/vampire, lumen/celestial, wildkin/beastfolk, faelorn/elf, cinderkin/demon, wyrmblood/dragon, giant, hollowborn)", s)
}

func parseAff(s string) (int, error) {
	q := norm(s)
	if q == "none" {
		return -1, nil
	}
	syn := map[string]int{"fire": int(AffEmber), "ember": int(AffEmber), "ice": int(AffFrost), "frost": int(AffFrost), "water": int(AffFrost),
		"wind": int(AffGale), "air": int(AffGale), "gale": int(AffGale), "earth": int(AffStone), "stone": int(AffStone),
		"lightning": int(AffSpark), "spark": int(AffSpark), "light": int(AffRadiance), "radiance": int(AffRadiance), "holy": int(AffRadiance)}
	if a, ok := syn[q]; ok {
		return a, nil
	}
	return 0, fmt.Errorf("unknown magic \"%s\" (fire, ice, wind, earth, lightning, light, none)", s)
}

func parseRole(s string) (Role, error) {
	q := norm(s)
	syn := map[string]Role{"blacksmith": RoleSmith, "smith": RoleSmith, "guard": RoleWarden, "warden": RoleWarden, "soldier": RoleWarden,
		"farmer": RoleFarmer, "fisher": RoleFisher, "baker": RoleBaker, "merchant": RoleMerchant, "shopkeeper": RoleMerchant,
		"priest": RolePriest, "healer": RolePriest, "scholar": RoleScholar, "librarian": RoleScholar, "mage": RoleScholar,
		"innkeeper": RoleInnkeeper, "cook": RoleCook, "bard": RoleBard, "herbalist": RoleHerbalist, "woodcutter": RoleWoodcutter,
		"child": RoleChild, "elder": RoleElder, "traveller": RoleTraveller, "adventurer": RoleTraveller, "none": RoleNone}
	if r, ok := syn[q]; ok {
		return r, nil
	}
	return 0, fmt.Errorf("unknown job \"%s\"", s)
}

func parseNum(s string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSuffix(s, "x"), 64)
	if err != nil {
		return 0, fmt.Errorf("\"%s\" is not a number", s)
	}
	return v, nil
}

func parseOnOff(a []string, cur bool) (bool, error) {
	if len(a) == 0 {
		return !cur, nil
	}
	switch strings.ToLower(a[0]) {
	case "on", "true", "1", "yes", "enable":
		return true, nil
	case "off", "false", "0", "no", "disable":
		return false, nil
	}
	return false, fmt.Errorf("say on or off")
}

func need(a []string, n int) error {
	if len(a) < n {
		return errors.New("missing arguments")
	}
	return nil
}

// ---------------------------------------------------------------------------
// snapshots: undo, redo, rewind, backups and alternate realities

type snapshot struct {
	data  []byte
	clock float64
	label string
}

func (g *Game) snapshot(label string) *snapshot {
	sd, err := g.buildSave()
	if err != nil {
		return nil
	}
	b, err := json.Marshal(sd)
	if err != nil {
		return nil
	}
	return &snapshot{data: b, clock: g.W.Clock, label: label}
}

func (g *Game) restore(s *snapshot) error {
	var sd SaveData
	if err := json.Unmarshal(s.data, &sd); err != nil {
		return err
	}
	keep := g.Sin
	err := g.loadSave(&sd)
	g.Sin = keep
	return err
}

func (g *Game) pushUndo() {
	if g.W == nil || g.W.Player == nil || g.State != StPlay {
		return
	}
	if s := g.snapshot("undo"); s != nil {
		g.undo = append(g.undo, s)
		if len(g.undo) > 25 {
			g.undo = g.undo[1:]
		}
		g.redo = nil
		g.undoUsed = false
	}
}

// popUndoUnused drops the snapshot of a command that failed.
func (g *Game) popUndoUnused() {
	if len(g.undo) > 0 {
		g.undo = g.undo[:len(g.undo)-1]
	}
}

// keepTimeline stores an hourly snapshot for rewinding.
func (g *Game) keepTimeline() {
	w := g.W
	if w == nil || g.State != StPlay || g.Headless && !g.timelineInTests {
		return
	}
	if len(g.timeline) > 0 && w.Clock-g.timeline[len(g.timeline)-1].clock < 60 {
		return
	}
	if s := g.snapshot("hourly"); s != nil {
		g.timeline = append(g.timeline, s)
		if len(g.timeline) > 36 {
			g.timeline = g.timeline[1:]
		}
	}
}

func (g *Game) slotFile(kind, name string) string {
	clean := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, name)
	return filepath.Join(g.SaveDir, kind+"_"+clean+".json")
}

func (g *Game) writeFileSave(path string) error {
	sd, err := g.buildSave()
	if err != nil {
		return err
	}
	b, err := json.Marshal(sd)
	if err != nil {
		return err
	}
	return atomicWrite(path, b)
}

func (g *Game) readFileSave(path string) error {
	sd, err := readSave(path)
	if err != nil {
		return err
	}
	keep := g.Sin
	err = g.loadSave(sd)
	g.Sin = keep
	return err
}

func listFiles(dir, prefix string) []string {
	ents, _ := os.ReadDir(dir)
	var out []string
	for _, e := range ents {
		n := e.Name()
		if strings.HasPrefix(n, prefix+"_") && strings.HasSuffix(n, ".json") {
			out = append(out, strings.TrimSuffix(strings.TrimPrefix(n, prefix+"_"), ".json"))
		}
	}
	sort.Strings(out)
	return out
}

// ---------------------------------------------------------------------------

func init() {
	// --- help
	reg("Help", "help", "help [command]", "List commands, or explain one.", false, func(c *sinCtx, a []string) (string, error) {
		if len(a) > 0 {
			q := strings.ToLower(strings.Join(a, " "))
			if cmd := sinIndex[q]; cmd != nil {
				return "/" + cmd.Usage + " — " + cmd.Desc, nil
			}
			return "", fmt.Errorf("no command \"%s\"", q)
		}
		cats := map[string][]string{}
		var order []string
		for _, cmd := range sinCmds {
			if _, ok := cats[cmd.Cat]; !ok {
				order = append(order, cmd.Cat)
			}
			cats[cmd.Cat] = append(cats[cmd.Cat], cmd.Name)
		}
		var b strings.Builder
		for _, k := range order {
			b.WriteString(k + ": " + strings.Join(cats[k], ", ") + "\n")
		}
		return b.String(), nil
	})
	reg("Help", "search", "search <words>", "Find commands by what they do.", false, func(c *sinCtx, a []string) (string, error) {
		q := strings.ToLower(strings.Join(a, " "))
		var b strings.Builder
		for _, cmd := range sinCmds {
			if strings.Contains(strings.ToLower(cmd.Desc+" "+cmd.Name), q) {
				b.WriteString("/" + cmd.Usage + " — " + cmd.Desc + "\n")
			}
		}
		if b.Len() == 0 {
			return "", fmt.Errorf("nothing matches \"%s\"", q)
		}
		return b.String(), nil
	})
	reg("Help", "log", "log", "Show recent admin actions.", false, func(c *sinCtx, a []string) (string, error) {
		l := c.w.Admin.Log
		var b strings.Builder
		for i := max(0, len(l)-15); i < len(l); i++ {
			b.WriteString(l[i].When + "  " + l[i].Command + "  → " + l[i].Result + "\n")
		}
		return b.String(), nil
	})

	// --- god mode
	for i := Cheat(0); i < NumCheats; i++ {
		ch := i
		reg("God mode", CheatNames[ch], CheatNames[ch]+" [on|off]", CheatDescs[ch], true, func(c *sinCtx, a []string) (string, error) {
			v, err := parseOnOff(a, c.w.Admin.Cheats[ch])
			if err != nil {
				return "", err
			}
			c.w.Admin.Cheats[ch] = v
			if ch == CheatGod && v {
				p := c.w.Player
				p.HP, p.KO = p.MaxHP, false
			}
			return fmt.Sprintf("%s %s", CheatNames[ch], map[bool]string{true: "ON", false: "off"}[v]), nil
		})
	}
	alias("immortal", "godmode")
	alias("god", "godmode")
	alias("fly", "flight")

	// --- player editor
	reg("Player", "player heal", "player heal", "Restore health, stamina, mana, needs and wounds.", true, func(c *sinCtx, a []string) (string, error) {
		p := c.w.Player
		p.HP, p.St, p.MP, p.KO = p.MaxHP, p.MaxSt, p.MaxMP, false
		p.P.Needs = Needs{100, 100, 100, 100, 100}
		p.P.Injury = Injuries{Scars: p.P.Injury.Scars, LostArmL: p.P.Injury.LostArmL, LostArmR: p.P.Injury.LostArmR}
		c.w.Cure(p)
		c.w.RefreshLook(p)
		return "Fully healed.", nil
	})
	alias("heal", "player heal")
	reg("Player", "player money", "player money <amount>", "Set your gold.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		v, err := parseNum(a[0])
		if err != nil {
			return "", err
		}
		c.w.Player.Coins = int(v)
		return fmt.Sprintf("Gold set to %d.", int(v)), nil
	})
	reg("Player", "give", "give <item|gold> [amount]", "Give yourself items or gold.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		n := 1.0
		name := a
		if len(a) >= 2 {
			if v, err := parseNum(a[len(a)-1]); err == nil {
				n, name = v, a[:len(a)-1]
			}
		}
		if norm(strings.Join(name, " ")) == "gold" {
			c.w.Player.Coins += int(n)
			return fmt.Sprintf("+%d gold.", int(n)), nil
		}
		if n > 9999 {
			return "", errors.New("at most 9999 at a time")
		}
		id, err := parseItem(strings.Join(name, " "))
		if err != nil {
			return "", err
		}
		c.w.Player.Inv.Add(id, int(n))
		return fmt.Sprintf("+%d %s.", int(n), Items[id].Name), nil
	})
	alias("item spawn", "give")
	reg("Player", "player speed", "player speed <multiplier>", "Movement speed multiplier (1 = normal).", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		v, err := parseNum(a[0])
		if err != nil || v <= 0 || v > 20 {
			return "", errors.New("use a speed between 0.1 and 20")
		}
		c.w.Admin.SpeedMul = v
		return fmt.Sprintf("Speed ×%.1f.", v), nil
	})
	alias("set speed", "player speed")
	reg("Player", "player race", "player race <race>", "Change your race (looks and racial abilities).", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		r, err := parseRace(a[0])
		if err != nil {
			return "", err
		}
		p := c.w.Player
		p.P.Race = r
		p.P.Look.Race = r
		sk := RaceSkins(r)
		p.P.Look.Skin = sk[0]
		p.Big = raceBig(r)
		p.Size = 5
		if p.Big {
			p.Size = 7
		}
		c.w.RefreshLook(p)
		return "You are now " + RaceNames[r] + ".", nil
	})
	alias("set race", "player race")
	alias("race change", "player race")
	reg("Player", "player age", "player age <years>", "Set your age.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		v, err := parseNum(a[0])
		if err != nil || v < 0 || v > 5000 {
			return "", errors.New("age must be 0-5000")
		}
		c.w.Player.P.Age = v
		return fmt.Sprintf("You are %.0f.", v), nil
	})
	alias("set age", "player age")
	reg("Player", "player name", "player name <new name>", "Rename yourself.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		c.w.Player.Name = strings.Join(a, " ")
		return "You are now known as " + c.w.Player.Name + ".", nil
	})
	reg("Player", "player gift", "player gift <beastspeech|appraisal|earthsense|presence|nightsight|secondbreath|truthsense|strong|modest|faint|none>", "Grant a rare gift, or set how strong your magical gift is.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		p := c.w.Player
		k := norm(a[0])
		for i, gn := range giftNames {
			if strings.ToLower(gn) == k {
				p.P.Gift = i
				p.P.WakeLessons = lessonsToWake(i)
				return "Your magical gift is now " + strings.ToLower(gn) + ".", nil
			}
		}
		if k == "truthsense" {
			p.P.Truthsense = math.Max(p.P.Truthsense, 0.3)
			return "You have Truthsense.", nil
		}
		if giftByKey(k) == nil {
			return "", errors.New("no such gift")
		}
		c.w.grantGift(p, k)
		return "Granted: " + giftByKey(k).Name + ".", nil
	})
	reg("Player", "player stat", "player stat <arcana|vigor|resolve|mastery|maxhp|maxmana|maxstamina> <value>", "Set a statistic.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		v, err := parseNum(a[1])
		if err != nil {
			return "", err
		}
		p := c.w.Player
		switch norm(a[0]) {
		case "arcana":
			p.P.Arcana = v
		case "vigor":
			p.P.Vigor = v
		case "resolve":
			p.P.Resolve = v
		case "mastery":
			p.P.Mastery = v
		case "maxhp", "health":
			p.MaxHP, p.HP = v, v
		case "maxmana", "mana":
			p.MaxMP, p.MP = v, v
		case "maxstamina", "stamina":
			p.MaxSt, p.St = v, v
		default:
			return "", fmt.Errorf("unknown stat \"%s\"", a[0])
		}
		return fmt.Sprintf("%s = %.0f. Valor now %.0f.", a[0], v, c.w.ValorOf(p)), nil
	})
	reg("Player", "player level", "player level <valor>", "Set overall power by spreading Valor over Arcana, Vigor and Resolve.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		v, err := parseNum(a[0])
		if err != nil || v < 0 {
			return "", errors.New("give a positive number")
		}
		p := c.w.Player.P
		p.Arcana, p.Vigor, p.Resolve = v/3, v/3, v/3
		return fmt.Sprintf("Valor set to about %.0f.", c.w.ValorOf(c.w.Player)), nil
	})
	reg("Magic", "player magic", "player magic <fire|ice|wind|earth|lightning|light>", "Change your innate magic.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		af, err := parseAff(a[0])
		if err != nil || af < 0 {
			return "", errors.New("choose fire, ice, wind, earth, lightning or light")
		}
		c.w.Player.P.Aff = Affinity(af)
		return "Your innate magic is now " + AffNames[af] + ".", nil
	})
	alias("give magic", "player magic")
	reg("Magic", "player magic unlock-all", "player magic unlock-all", "Master your magic: both spells, full mastery.", true, func(c *sinCtx, a []string) (string, error) {
		c.w.Player.P.Mastery = 200
		return "Mastery set to 200: both spells unlocked at full strength.", nil
	})
	reg("Player", "player look", "player look <hair|haircolor|skin|eyes|top|hat|build|height|beard|cape> <value>", "Edit your appearance.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		p := c.w.Player
		if err := editLook(&p.P.Look, a[0], strings.Join(a[1:], " ")); err != nil {
			return "", err
		}
		c.w.RefreshLook(p)
		return "Appearance updated.", nil
	})
	reg("Health", "player injure", "player injure <bleed|leg|arm|head|burn|lose-left-arm|lose-right-arm|scar>", "Inflict a wound.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		in := &c.w.Player.P.Injury
		switch norm(a[0]) {
		case "bleed":
			in.Bleed = 60
		case "leg":
			in.Leg = 48
		case "arm":
			in.Arm = 48
		case "head":
			in.Head = 24
		case "burn":
			in.Burn = 24
		case "lose left arm":
			in.LostArmL = true
		case "lose right arm":
			in.LostArmR = true
		case "scar":
			in.Scars++
		default:
			return "", fmt.Errorf("unknown wound \"%s\"", a[0])
		}
		c.w.RefreshLook(c.w.Player)
		return "Wound inflicted.", nil
	})
	reg("Health", "player restore-limbs", "player restore-limbs", "Regrow lost limbs and remove scars.", true, func(c *sinCtx, a []string) (string, error) {
		in := &c.w.Player.P.Injury
		in.LostArmL, in.LostArmR, in.Scars = false, false, 0
		c.w.RefreshLook(c.w.Player)
		return "Limbs restored.", nil
	})
	reg("Player", "player needs", "player needs <hunger|thirst|energy|hygiene|all> <0-100>", "Set survival needs.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		v, err := parseNum(a[1])
		if err != nil {
			return "", err
		}
		v = math.Max(0, math.Min(100, v))
		n := &c.w.Player.P.Needs
		switch norm(a[0]) {
		case "hunger":
			n.Hunger = v
		case "thirst":
			n.Thirst = v
		case "energy":
			n.Energy = v
		case "hygiene":
			n.Hygiene = v
		case "all":
			*n = Needs{v, v, v, v, v}
		default:
			return "", fmt.Errorf("unknown need \"%s\"", a[0])
		}
		return "Needs updated.", nil
	})
	reg("Player", "set fame", "set fame <amount>", "Set how famous you are in the valley.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		v, err := parseNum(a[0])
		if err != nil {
			return "", err
		}
		p := c.w.Player.P
		if p.Fame == nil {
			p.Fame = map[string]float64{}
		}
		p.Fame[c.w.Over.Name] = v
		return fmt.Sprintf("Fame in %s: %.0f.", c.w.Over.Name, v), nil
	})

	// --- inventory
	reg("Items", "item list", "item list [filter]", "List every item (filter by name).", false, func(c *sinCtx, a []string) (string, error) {
		q := norm(strings.Join(a, " "))
		var ns []string
		for _, it := range Items {
			if it != nil && strings.Contains(norm(it.Name), q) {
				ns = append(ns, it.Name)
			}
		}
		return strings.Join(ns, ", "), nil
	})
	reg("Items", "item remove", "item remove <item> [amount]", "Remove items from your inventory.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		n := 1
		name := a
		if len(a) >= 2 {
			if v, err := parseNum(a[len(a)-1]); err == nil {
				n, name = int(v), a[:len(a)-1]
			}
		}
		id, err := parseItem(strings.Join(name, " "))
		if err != nil {
			return "", err
		}
		have := c.w.Player.Inv.Count(id)
		c.w.Player.Inv.Take(id, min(n, have))
		return fmt.Sprintf("Removed %d %s.", min(n, have), Items[id].Name), nil
	})
	reg("Items", "duplicate", "duplicate <item> [copies]", "Copy an item you hold (unique items keep all their properties).", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		n := 1
		name := a
		if len(a) >= 2 {
			if v, err := parseNum(a[len(a)-1]); err == nil {
				n, name = int(v), a[:len(a)-1]
			}
		}
		id, err := parseItem(strings.Join(name, " "))
		if err != nil {
			return "", err
		}
		if c.w.Player.Inv.Count(id) == 0 {
			return "", fmt.Errorf("you don't have a %s to copy", Items[id].Name)
		}
		c.w.Player.Inv.Add(id, n)
		return fmt.Sprintf("Duplicated %s ×%d.", Items[id].Name, n), nil
	})
	alias("item duplicate", "duplicate")
	reg("Items", "inventory clear", "inventory clear", "Empty your inventory (equipment too).", true, func(c *sinCtx, a []string) (string, error) {
		p := c.w.Player
		p.Inv.Items = map[ItemID]int{}
		p.P.Equip = [NumSlots]ItemID{}
		p.P.Weapon = INone
		c.w.RefreshLook(p)
		return "Inventory emptied.", nil
	})
	reg("Items", "item create", "item create <name> <base item> [dmg N] [armour N] [price N] [desc text]", "Create a new custom item based on an existing one.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		base, err := parseItem(a[1])
		if err != nil {
			return "", err
		}
		ci := CustomItem{Name: a[0], Base: base}
		for i := 2; i+1 < len(a); i += 2 {
			v, _ := parseNum(a[i+1])
			switch norm(a[i]) {
			case "dmg", "damage":
				ci.Dmg = v
			case "armour", "armor", "defence", "defense":
				ci.Armour = v
			case "price", "value":
				ci.Price = int(v)
			case "desc":
				ci.Desc = strings.Join(a[i+1:], " ")
				i = len(a)
			}
		}
		id := c.w.addCustomItem(ci)
		c.w.Admin.Custom = append(c.w.Admin.Custom, ci)
		c.w.Player.Inv.Add(id, 1)
		return "Created " + ci.Name + " (and gave you one).", nil
	})

	// --- NPC manager
	reg("NPCs", "npc list", "npc list [filter]", "List everyone (alive, dead, jailed).", false, func(c *sinCtx, a []string) (string, error) {
		q := norm(strings.Join(a, " "))
		var b strings.Builder
		for _, x := range c.w.Actors {
			if x.NPC == nil || !strings.Contains(norm(x.Name+" "+x.NPC.Title), q) {
				continue
			}
			b.WriteString(fmt.Sprintf("#%d %s — %s, %d, %s", x.ID, x.Name, x.NPC.Title, x.NPC.Age, RaceNames[raceOf(x)]))
			if x.NPC.Dead {
				b.WriteString(" (dead)")
			} else if x.NPC.Jailed {
				b.WriteString(" (in the cells)")
			}
			b.WriteString("\n")
		}
		return b.String(), nil
	})
	reg("NPCs", "npc inspect", "npc inspect <name>", "Full profile of a person.", false, func(c *sinCtx, a []string) (string, error) {
		x, err := c.findActor(strings.Join(a, " "))
		if err != nil {
			return "", err
		}
		return c.w.Profile(x), nil
	})
	alias("edit", "npc inspect")
	alias("npc edit", "npc inspect")
	reg("NPCs", "npc life", "npc life <name>", "A person's whole life as a timeline.", false, func(c *sinCtx, a []string) (string, error) {
		x, err := c.findActor(strings.Join(a, " "))
		if err != nil {
			return "", err
		}
		return c.w.LifeStory(x), nil
	})
	reg("NPCs", "npc rename", "npc rename <name> <new name>", "Rename someone (quote names with spaces).", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		x, err := c.findActor(a[0])
		if err != nil {
			return "", err
		}
		old := x.Name
		delete(c.w.ByName, old)
		x.Name = strings.Join(a[1:], " ")
		c.w.ByName[x.Name] = x
		if i := strings.LastIndex(x.Name, " "); i > 0 && x.NPC != nil {
			x.NPC.Surname = x.Name[i+1:]
		}
		return old + " is now " + x.Name + ".", nil
	})
	npcSimple := func(name, usage, desc string, f func(c *sinCtx, x *Actor, rest []string) (string, error)) {
		reg("NPCs", name, usage, desc, true, func(c *sinCtx, a []string) (string, error) {
			if err := need(a, 1); err != nil {
				return "", err
			}
			// the name may contain spaces: try the longest prefix that matches
			for k := len(a); k >= 1; k-- {
				x, err := c.findActor(strings.Join(a[:k], " "))
				if err == nil {
					return f(c, x, a[k:])
				}
				if k == 1 {
					return "", err
				}
			}
			return "", errors.New("no such person")
		})
	}
	npcSimple("npc heal", "npc heal <name>", "Heal someone fully.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		x.HP, x.KO, x.Restrained = x.MaxHP, false, false
		if x.NPC != nil {
			x.NPC.Injured = false
		}
		c.w.Cure(x)
		return x.Name + " is healed.", nil
	})
	npcSimple("npc sicken", "npc sicken <name> [cold|fever|wasting|flux|hayfever|wound|worms|tooth|marsh|joints|frost|sun]", "Make someone ill (some illnesses spread).", func(c *sinCtx, x *Actor, r []string) (string, error) {
		kind := 1
		if len(r) > 0 {
			k, ok := map[string]int{"cold": 0, "fever": 1, "wasting": 2, "plague": 2, "flux": 3, "hayfever": IllHayFever, "wound": IllWound,
				"worms": IllWorms, "tooth": IllTooth, "toothache": IllTooth, "marsh": IllMarsh, "joints": IllJoints, "frost": IllFrost, "sun": IllSun}[strings.ToLower(r[0])]
			if !ok {
				return "", errors.New("illness must be cold, fever, wasting, flux, hayfever, wound, worms, tooth, marsh, joints, frost or sun")
			}
			kind = k
		}
		if x.NPC != nil {
			x.NPC.ImmuneUntil = 0
			x.NPC.Sick = nil
		}
		if x.P != nil {
			x.P.ImmuneUntil = 0
			x.P.Sick = nil
		}
		if !c.w.Sicken(x, kind, "an unseen hand") {
			return "", errors.New("they can't fall ill")
		}
		return x.Name + " has " + IllnessNames[kind] + ".", nil
	})
	npcSimple("npc kill", "npc kill <name>", "End a life (permanent; can be undone with /undo).", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if x == c.w.Player || x.NPC == nil || x.NPC.Dead {
			return "", errors.New("they can't be killed")
		}
		hide := c.w.Admin.HideAdmin
		cause := "struck down by an unseen power"
		if hide {
			cause = "a sudden illness"
		}
		c.w.KillActor(x, cause, nil)
		c.w.addGrave(x)
		return x.Name + " is dead.", nil
	})
	npcSimple("npc revive", "npc revive <name>", "Bring the dead back.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if x.NPC == nil || !x.NPC.Dead {
			return "", errors.New("they are not dead")
		}
		x.NPC.Dead, x.Removed, x.HP = false, false, x.MaxHP
		if x.NPC.Home != nil {
			c.w.MoveHouse(x, x.NPC.Home)
			cx, cy := x.NPC.Home.Center()
			c.w.Teleport(x, x.NPC.Home.Map, cx, cy)
		}
		c.w.ChronicleKind(HGeneral, 4, x.Name+" returned from the dead.", x.ID)
		return x.Name + " lives again.", nil
	})
	npcSimple("npc freeze", "npc freeze <name>", "Freeze someone in place.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		x.NPC.Frozen = true
		return x.Name + " is frozen.", nil
	})
	npcSimple("npc unfreeze", "npc unfreeze <name>", "Release a frozen person.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		x.NPC.Frozen = false
		return x.Name + " moves again.", nil
	})
	npcSimple("npc summon", "npc summon <name>", "Bring someone to you.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		p := c.w.Player
		c.w.StandUp(x)
		c.w.Teleport(x, p.Map, p.X+20, p.Y)
		c.w.Unstick(x)
		x.NPC.Act = nil
		return x.Name + " appears beside you.", nil
	})
	alias("npc teleport-to-player", "npc summon")
	npcSimple("npc send-home", "npc send-home <name>", "Send someone home.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if x.NPC.Home == nil {
			return "", errors.New("they have no home")
		}
		c.w.StandUp(x)
		cx, cy := x.NPC.Home.Center()
		c.w.Teleport(x, x.NPC.Home.Map, cx, cy)
		c.w.Unstick(x)
		x.NPC.Act = nil
		return x.Name + " is home.", nil
	})
	npcSimple("npc teleport", "npc teleport <name> <place|person|tx ty>", "Move someone anywhere.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		m, px, py, err := c.where(r)
		if err != nil {
			return "", err
		}
		c.w.StandUp(x)
		c.w.Teleport(x, m, px, py)
		c.w.Unstick(x)
		x.NPC.Act = nil
		return x.Name + " moved.", nil
	})
	npcSimple("npc follow", "npc follow <name>", "Make someone follow you.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		x.Follow = c.w.Player
		x.NPC.Act = nil
		return x.Name + " follows you.", nil
	})
	npcSimple("npc stop-follow", "npc stop-follow <name>", "Stop someone following.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		x.Follow = nil
		return x.Name + " goes about their business.", nil
	})
	npcSimple("npc set-job", "npc set-job <name> <job>", "Change someone's occupation and daily routine.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if err := need(r, 1); err != nil {
			return "", err
		}
		role, err := parseRole(strings.Join(r, " "))
		if err != nil {
			return "", err
		}
		n := x.NPC
		n.Role, n.Title = role, RoleTitles[role]
		n.Sched = schedFor(role, n.Shift, false)
		n.Act = nil
		return x.Name + " is now a " + strings.ToLower(n.Title) + ".", nil
	})
	npcSimple("npc set-race", "npc set-race <name> <race>", "Change someone's race.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if err := need(r, 1); err != nil {
			return "", err
		}
		race, err := parseRace(r[0])
		if err != nil {
			return "", err
		}
		l := x.Sheet.Look
		l.Race = race
		l.Skin = RaceSkins(race)[0]
		x.Sheet = NewSheet(l)
		x.Big = raceBig(race)
		return x.Name + " is now " + RaceNames[race] + ".", nil
	})
	npcSimple("npc set-age", "npc set-age <name> <years>", "Change someone's age (children grow up, elders grey).", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if err := need(r, 1); err != nil {
			return "", err
		}
		v, err := parseNum(r[0])
		if err != nil || v < 0 {
			return "", errors.New("give an age")
		}
		x.NPC.Born = c.w.dayIndex() - int(v*DaysPerYear)
		x.NPC.Age = int(v)
		l := x.Sheet.Look
		race := l.Race
		l.Child = v < adultAge(race)
		l.Elder = v >= lifespan(race)*0.72
		if l.Child && x.NPC.Role != RoleChild {
			x.NPC.Role, x.NPC.Title = RoleChild, RoleTitles[RoleChild]
			x.NPC.Sched = schedFor(RoleChild, 0, false)
		}
		x.Sheet = NewSheet(l)
		if !l.Child && x.NPC.Role == RoleChild {
			c.w.comeOfAge(x)
		}
		return fmt.Sprintf("%s is now %.0f.", x.Name, v), nil
	})
	npcSimple("npc set-wealth", "npc set-wealth <name> <gold>", "Set someone's gold.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if err := need(r, 1); err != nil {
			return "", err
		}
		v, err := parseNum(r[0])
		if err != nil {
			return "", err
		}
		x.Coins = int(v)
		return fmt.Sprintf("%s has %d gold.", x.Name, int(v)), nil
	})
	npcSimple("npc set-magic", "npc set-magic <name> <magic> [potential 0-1]", "Change someone's innate magic.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if err := need(r, 1); err != nil {
			return "", err
		}
		af, err := parseAff(r[0])
		if err != nil {
			return "", err
		}
		x.NPC.Magic.Affinity = af
		if len(r) > 1 {
			if v, err := parseNum(r[1]); err == nil {
				x.NPC.Magic.Potential = math.Max(0, math.Min(1, v))
			}
		}
		return x.Name + "'s magic changed.", nil
	})
	npcSimple("npc set-personality", "npc set-personality <name> <trait> <0-1>", "Set a personality trait: social, diligent, brave, temper, curious, pious, generous, cheer (or a preset: friendly, aggressive, shy, greedy, generous, cowardly, brave, lazy).", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if err := need(r, 1); err != nil {
			return "", err
		}
		t := &x.NPC.Tr
		if len(r) == 1 {
			switch norm(r[0]) {
			case "friendly":
				t.Social, t.Cheer, t.Temper = 0.9, 0.85, 0.1
			case "aggressive":
				t.Temper, t.Brave, t.Cheer = 0.95, 0.8, 0.2
			case "shy":
				t.Social, t.Brave = 0.1, 0.3
			case "greedy":
				t.Generous = 0.05
			case "generous":
				t.Generous = 0.95
			case "cowardly":
				t.Brave = 0.05
			case "brave":
				t.Brave = 0.95
			case "lazy":
				t.Diligent = 0.05
			case "curious":
				t.Curious = 0.95
			default:
				return "", fmt.Errorf("unknown preset \"%s\"", r[0])
			}
			return x.Name + " is now " + r[0] + ".", nil
		}
		v, err := parseNum(r[1])
		if err != nil {
			return "", err
		}
		v = math.Max(0, math.Min(1, v))
		m := map[string]*float64{"social": &t.Social, "diligent": &t.Diligent, "brave": &t.Brave, "temper": &t.Temper, "curious": &t.Curious, "pious": &t.Pious, "generous": &t.Generous, "cheer": &t.Cheer}
		f, ok := m[norm(r[0])]
		if !ok {
			return "", fmt.Errorf("unknown trait \"%s\"", r[0])
		}
		*f = v
		return "Personality updated.", nil
	})
	npcSimple("npc set-ambition", "npc set-ambition <name> <text>", "Give someone a new life goal.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		x.NPC.Ambition = strings.Join(r, " ")
		return x.Name + " now dreams to " + x.NPC.Ambition + ".", nil
	})
	npcSimple("npc make-famous", "npc make-famous <name>", "Make someone renowned.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		x.NPC.Fame += 100
		ev := c.w.NewEvent(EvLegend, x, nil, c.w.Over.Name, 0.8, false)
		ev.Text = "They say " + firstName(x.Name) + " is destined for great things."
		for _, o := range c.w.Actors {
			if o.NPC != nil && c.w.Rng.Chance(0.6) {
				o.NPC.Knows[ev.ID] = true
			}
		}
		return x.Name + " is famous.", nil
	})
	npcSimple("npc imprison", "npc imprison <name> [days]", "Put someone in the cells.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		days := 3.0
		if len(r) > 0 {
			if v, err := parseNum(r[0]); err == nil {
				days = v
			}
		}
		c.w.JailNPC(x, days*1440, "by order of an unseen authority")
		return fmt.Sprintf("%s is jailed for %.0f days.", x.Name, days), nil
	})
	alias("arrest", "npc imprison")
	npcSimple("npc release", "npc release <name>", "Free someone from the cells.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if !x.NPC.Jailed {
			return "", errors.New("they are not in the cells")
		}
		x.NPC.JailUntil = c.w.Clock
		c.w.updateJailed(x)
		return x.Name + " is free.", nil
	})
	alias("release", "npc release")
	npcSimple("npc immortal", "npc immortal <name> [on|off]", "Immortal Witness: immune to death and ageing.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		v, err := parseOnOff(r, x.NPC.Immortal)
		if err != nil {
			return "", err
		}
		x.NPC.Immortal = v
		return x.Name + map[bool]string{true: " will not die.", false: " is mortal again."}[v], nil
	})
	npcSimple("npc say", "npc say <name> <words>", "Make someone speak.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		x.Say(strings.Join(r, " "), 5)
		return "", nil
	})
	npcSimple("npc friendly", "npc friendly <name>", "Make someone like you.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		rl := x.NPC.R(c.w.Player.ID)
		rl.Aff, rl.Trust, rl.Fear, rl.Resent = 80, 70, 0, 0
		return x.Name + " likes you.", nil
	})
	alias("npc make-friendly", "npc friendly")
	npcSimple("npc hostile", "npc hostile <name>", "Make someone hate you.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		rl := x.NPC.R(c.w.Player.ID)
		rl.Aff, rl.Trust, rl.Resent = -80, -50, 80
		return x.Name + " despises you.", nil
	})
	alias("npc make-hostile", "npc hostile")
	npcSimple("npc remember", "npc remember <name> <about: player|name> <gift|rescued|helped|insult|theft|assault|betrayal|...> [weight 0-1] [what]", "Memory Implant: plant a memory that changes how they feel and act.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if err := need(r, 2); err != nil {
			return "", err
		}
		about, err := c.findActor(r[0])
		if err != nil {
			return "", err
		}
		kind, aff, trust := memKindFor(r[1])
		weight := 0.8
		rest := r[2:]
		if len(rest) > 0 {
			if v, err := parseNum(rest[0]); err == nil {
				weight, rest = math.Max(0, math.Min(1, v)), rest[1:]
			}
		}
		text := strings.Join(rest, " ")
		if text == "" {
			text = r[1] + " involving " + firstName(about.Name)
		}
		x.NPC.Remember(c.w, kind, about.ID, weight, text)
		rl := x.NPC.R(about.ID)
		rl.Aff = math.Max(-100, math.Min(100, rl.Aff+aff*weight))
		rl.Trust = math.Max(-100, math.Min(100, rl.Trust+trust*weight))
		rl.Fam = math.Max(rl.Fam, 40)
		return x.Name + " now remembers: " + text + ".", nil
	})
	npcSimple("npc forget", "npc forget <name> <player|name|all>", "Make someone forget a person (or everything).", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if err := need(r, 1); err != nil {
			return "", err
		}
		n := x.NPC
		if norm(r[0]) == "all" {
			n.Mem = nil
			for _, rl := range n.Rel {
				rl.Fam, rl.Aff, rl.Trust = math.Min(rl.Fam, 10), 0, 0
			}
			return x.Name + " remembers nothing of anyone.", nil
		}
		about, err := c.findActor(strings.Join(r, " "))
		if err != nil {
			return "", err
		}
		var kept []*Memory
		for _, m := range n.Mem {
			if m.Who != about.ID {
				kept = append(kept, m)
			}
		}
		n.Mem = kept
		delete(n.Rel, about.ID)
		delete(n.Greeted, about.ID)
		return x.Name + " has forgotten " + firstName(about.Name) + ".", nil
	})
	npcSimple("npc memories", "npc memories <name>", "Memory Vision: what someone remembers.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		var b strings.Builder
		for _, m := range x.NPC.Mem {
			b.WriteString(fmt.Sprintf("day %d · %s · about %s · weight %.1f\n", m.Day, m.Note, c.w.nameOf(m.Who), m.Sev))
		}
		if b.Len() == 0 {
			return x.Name + " remembers nothing in particular.", nil
		}
		return b.String(), nil
	})
	reg("Relationships", "npc set-relationship", "npc set-relationship <a> <b> <stranger|acquaintance|friend|best-friend|rival|enemy|crush|lover|spouse|parent|child|sibling|mentor|student>", "Set how two people relate.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 3); err != nil {
			return "", err
		}
		x, err := c.findActor(a[0])
		if err != nil {
			return "", err
		}
		y, err := c.findActor(a[1])
		if err != nil {
			return "", err
		}
		if x.NPC == nil || y.NPC == nil && y != c.w.Player {
			return "", errors.New("both must be people of the world")
		}
		return c.w.SetRelationship(x, y, norm(a[2]))
	})
	alias("relationship", "npc set-relationship")
	npcSimple("npc fate", "npc fate <name> <marry|friend|rival|die|famous|ruler|discover|ambition> [target] [in N days] [note]", "Fate Editor: give someone a destiny.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if err := need(r, 1); err != nil {
			return "", err
		}
		f := &Fate{Kind: norm(r[0])}
		rest := r[1:]
		if f.Kind == "marry" || f.Kind == "friend" || f.Kind == "rival" {
			if err := need(rest, 1); err != nil {
				return "", errors.New("name who")
			}
			t, err := c.findActor(rest[0])
			if err != nil {
				return "", err
			}
			f.Target = t.ID
			rest = rest[1:]
		}
		if len(rest) > 0 {
			if v, err := parseNum(rest[0]); err == nil {
				f.Day = c.w.dayIndex() + int(v)
				rest = rest[1:]
			}
		}
		f.Note = strings.Join(rest, " ")
		x.NPC.Fate = append(x.NPC.Fate, f)
		when := "whenever it comes"
		if f.Day != 0 {
			when = "in " + itoa(f.Day-c.w.dayIndex()) + " days"
		}
		return "Fate set for " + x.Name + ": " + f.Kind + " (" + when + ").", nil
	})
	reg("Fate", "fate random", "fate random [count]", "Fate Randomizer: hand out random destinies.", true, func(c *sinCtx, a []string) (string, error) {
		n := 3
		if len(a) > 0 {
			if v, err := parseNum(a[0]); err == nil {
				n = int(v)
			}
		}
		var alive []*Actor
		for _, x := range c.w.Actors {
			if x.NPC != nil && !x.NPC.Dead {
				alive = append(alive, x)
			}
		}
		var out []string
		kinds := []string{"famous", "ruler", "discover", "friend", "rival", "marry"}
		for i := 0; i < n && len(alive) > 1; i++ {
			x := alive[c.w.Rng.Intn(len(alive))]
			k := kinds[c.w.Rng.Intn(len(kinds))]
			f := &Fate{Kind: k, Day: c.w.dayIndex() + 1 + c.w.Rng.Intn(30)}
			if k == "friend" || k == "rival" || k == "marry" {
				t := alive[c.w.Rng.Intn(len(alive))]
				if t == x {
					continue
				}
				f.Target = t.ID
			}
			if k == "discover" {
				f.Note = []string{"a buried shrine of the old empire", "a vein of glimmer crystal", "a map to a lost relic"}[c.w.Rng.Intn(3)]
			}
			x.NPC.Fate = append(x.NPC.Fate, f)
			out = append(out, x.Name+": "+k)
		}
		return strings.Join(out, "\n"), nil
	})
	reg("NPCs", "npc spawn", "npc spawn [race] [count] [job]", "Create new, fully simulated people near you.", true, func(c *sinCtx, a []string) (string, error) {
		race := Human
		n := 1
		role := RoleTraveller
		for _, s := range a {
			if r, err := parseRace(s); err == nil {
				race = r
			} else if v, err := parseNum(s); err == nil {
				n = int(v)
			} else if ro, err := parseRole(s); err == nil {
				role = ro
			} else {
				return "", fmt.Errorf("don't understand \"%s\"", s)
			}
		}
		if n < 1 || n > 50 {
			return "", errors.New("spawn 1 to 50 at a time")
		}
		extras := 0
		for _, x := range c.w.Actors {
			if x.NPC != nil && x.NPC.Extra && !x.NPC.Dead {
				extras++
			}
		}
		if extras+n > 400 {
			return "", errors.New("population limit reached (400 extra people) to keep the game smooth")
		}
		p := c.w.Player
		for i := 0; i < n; i++ {
			x := c.w.randomPerson(race, role, p.Map, p.X+float64(c.w.Rng.Intn(120)-60), p.Y+float64(c.w.Rng.Intn(80)-40))
			_ = x
		}
		return fmt.Sprintf("%d %s %s arrived.", n, RaceNames[race], strings.ToLower(RoleTitles[role])), nil
	})
	alias("spawn npc", "npc spawn")
	npcSimple("npc duplicate", "npc duplicate <name> [copies]", "Create look-alike relatives of someone.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		n := 1
		if len(r) > 0 {
			if v, err := parseNum(r[0]); err == nil {
				n = int(v)
			}
		}
		if n < 1 || n > 20 {
			return "", errors.New("1 to 20 copies")
		}
		for i := 0; i < n; i++ {
			name := givenNames[c.w.Rng.Intn(len(givenNames))] + " " + x.NPC.Surname
			c.w.SpawnPerson(PersonSpec{Name: name, Look: x.Sheet.Look, Role: x.NPC.Role, Home: x.NPC.Home, Born: x.NPC.Born, Surname: x.NPC.Surname, Map: x.Map, X: x.X + 20, Y: x.Y})
		}
		return fmt.Sprintf("%d look-alikes of %s appear.", n, x.Name), nil
	})
	npcSimple("npc family", "npc family <name>", "Give someone a spouse and a child.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if x.NPC.Spouse != 0 {
			return "", errors.New("they are already married")
		}
		sp := c.w.randomPerson(raceOf(x), RoleNone, x.Map, x.X+20, x.Y)
		sp.NPC.Born = x.NPC.Born
		c.w.Marry(x, sp)
		kid := c.w.Birth(x, sp)
		if kid != nil {
			kid.NPC.Born = c.w.dayIndex() - 6*DaysPerYear
		}
		return x.Name + " now has a family: " + sp.Name + andName(kid) + ".", nil
	})
	npcSimple("npc possess", "npc possess <name>", "Possession: control someone directly (press the console key and /release-body to return).", func(c *sinCtx, x *Actor, r []string) (string, error) {
		if x.NPC == nil || x.NPC.Dead {
			return "", errors.New("you can only possess the living")
		}
		c.w.StandUp(x)
		c.w.Possessed = x
		x.NPC.Act = nil
		return "You are " + x.Name + ". Move with the usual keys; /release-body returns you.", nil
	})
	alias("possess", "npc possess")
	alias("npc control", "npc possess")
	reg("Secret powers", "release-body", "release-body", "Return from possession to your own body.", false, func(c *sinCtx, a []string) (string, error) {
		if c.w.Possessed == nil {
			return "", errors.New("you aren't possessing anyone")
		}
		n := c.w.Possessed.Name
		c.w.Possessed = nil
		return "You return to yourself. " + n + " blinks, puzzled.", nil
	})
	npcSimple("observe", "observe <name>", "World Observation: the camera follows someone without you being there.", func(c *sinCtx, x *Actor, r []string) (string, error) {
		c.g.observe = x
		return "Observing " + x.Name + ". /observe-stop to return.", nil
	})
	reg("Secret powers", "observe-stop", "observe-stop", "Stop observing.", false, func(c *sinCtx, a []string) (string, error) {
		c.g.observe = nil
		return "Camera back on you.", nil
	})

	// --- teleport
	reg("Teleport", "teleport", "teleport <building|person|tx ty|mine|upstairs>", "Go anywhere instantly.", true, func(c *sinCtx, a []string) (string, error) {
		m, x, y, err := c.where(a)
		if err != nil {
			return "", err
		}
		p := c.w.Player
		c.w.StandUp(p)
		c.w.Teleport(p, m, x, y)
		c.g.Cam.init = false
		return "Teleported.", nil
	})
	alias("tp", "teleport")
	reg("Teleport", "reveal map", "reveal map", "Reveal every place on the map.", true, func(c *sinCtx, a []string) (string, error) {
		for _, m := range c.w.MapList {
			for i := range m.Explored {
				m.Explored[i] = true
			}
		}
		return "The whole map is revealed.", nil
	})
	alias("reveal", "reveal map")

	// --- weather, time, seasons
	reg("Weather & time", "weather", "weather <clear|cloudy|rain|storm|fog|snow|blizzard>", "Change the weather.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		wt := c.w.Weather
		wt.ForceSnow = false
		switch norm(a[0]) {
		case "clear":
			c.w.SetWeather(WClear)
		case "cloudy":
			c.w.SetWeather(WCloudy)
		case "rain":
			c.w.SetWeather(WRain)
		case "storm", "thunderstorm":
			c.w.SetWeather(WStorm)
		case "fog":
			c.w.SetWeather(WFog)
		case "snow":
			c.w.SetWeather(WRain)
			wt.ForceSnow = true
		case "blizzard":
			c.w.SetWeather(WStorm)
			wt.ForceSnow = true
			wt.Wind = 1
		default:
			return "", fmt.Errorf("unknown weather \"%s\"", a[0])
		}
		wt.Forced = true
		return "The sky obeys.", nil
	})
	alias("world weather", "weather")
	reg("Weather & time", "time", "time <HH:MM|dawn|morning|noon|evening|midnight|freeze|unfreeze>", "Set or freeze the time of day.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		w := c.w
		h := -1.0
		switch norm(a[0]) {
		case "freeze":
			w.Admin.TimeFrozen = true
			return "Time stands still.", nil
		case "unfreeze":
			w.Admin.TimeFrozen = false
			return "Time flows again.", nil
		case "dawn":
			h = 6
		case "morning":
			h = 8
		case "noon":
			h = 12
		case "evening":
			h = 19
		case "midnight":
			h = 0
		default:
			parts := strings.Split(a[0], ":")
			v, err := strconv.ParseFloat(parts[0], 64)
			if err != nil || v < 0 || v > 24 {
				return "", errors.New("give a time like 14:30")
			}
			h = v
			if len(parts) > 1 {
				m, _ := strconv.ParseFloat(parts[1], 64)
				h += m / 60
			}
		}
		day := math.Floor(w.Clock / 1440)
		target := day*1440 + h*60
		if target < w.Clock {
			target += 1440
		}
		c.g.SkipTime(target, "Time bends...", nil)
		return fmt.Sprintf("Skipping to %02d:%02d (the world catches up on the way).", int(h), int(math.Mod(h*60, 60))), nil
	})
	alias("world time", "time")
	reg("Weather & time", "skip", "skip <N days|N hours>", "Fast-forward; everyone carries on living meanwhile.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		v, err := parseNum(a[0])
		if err != nil || v <= 0 {
			return "", errors.New("how long?")
		}
		unit := "hours"
		if len(a) > 1 {
			unit = norm(a[1])
		}
		mins := v * 60
		if strings.HasPrefix(unit, "day") {
			mins = v * 1440
		} else if strings.HasPrefix(unit, "year") {
			mins = v * 1440 * DaysPerYear
		}
		if mins > 1440*DaysPerYear*50 {
			return "", errors.New("at most 50 years at once")
		}
		if mins > 1440*3 {
			// long skips run the abstract simulation day by day
			days := int(mins / 1440)
			for i := 0; i < days; i++ {
				c.w.Clock += 1440
				c.w.newDay()
			}
			return fmt.Sprintf("%d days pass. It is now %s.", days, c.w.DateString()), nil
		}
		c.g.SkipTime(c.w.Clock+mins, "Time passes...", nil)
		return "Time passes...", nil
	})
	reg("Weather & time", "season", "season <spring|summer|autumn|winter>", "Jump to the start of a season.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		want := -1
		for i, s := range SeasonNames {
			if norm(a[0]) == strings.ToLower(s) || norm(a[0]) == "fall" && i == 2 {
				want = i
			}
		}
		if want < 0 {
			return "", fmt.Errorf("unknown season \"%s\"", a[0])
		}
		w := c.w
		cur := w.dayIndex()
		yearStart := cur - cur%DaysPerYear
		target := yearStart + want*DaysPerSeason
		if target <= cur {
			target += DaysPerYear
		}
		w.DayOffset += target - cur
		w.applySeason(false)
		return SeasonNames[want] + " it is. " + w.DateString() + ".", nil
	})
	alias("world season", "season")

	// --- simulation
	reg("Simulation", "freeze npcs", "freeze npcs", "Pause everyone.", true, func(c *sinCtx, a []string) (string, error) {
		c.w.Admin.FreezeNPCs = true
		return "The world holds its breath.", nil
	})
	reg("Simulation", "unfreeze npcs", "unfreeze npcs", "Let everyone move again.", true, func(c *sinCtx, a []string) (string, error) {
		c.w.Admin.FreezeNPCs = false
		return "Life resumes.", nil
	})
	reg("Simulation", "sim speed", "sim speed <0|1|2|5|10|50|100>", "Run the world faster (0 or 1 = normal).", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		v, err := parseNum(a[0])
		if err != nil || v < 0 || v > 100 {
			return "", errors.New("0 to 100")
		}
		c.w.Admin.SimSpeed = v
		return fmt.Sprintf("Simulation ×%.0f.", math.Max(1, v)), nil
	})
	alias("world speed", "sim speed")
	reg("Simulation", "hide-admin", "hide-admin [on|off]", "Hide all evidence of admin powers from ordinary people.", true, func(c *sinCtx, a []string) (string, error) {
		v, err := parseOnOff(a, c.w.Admin.HideAdmin)
		if err != nil {
			return "", err
		}
		c.w.Admin.HideAdmin = v
		return "Hidden: " + strconv.FormatBool(v), nil
	})

	// --- creatures
	reg("Creatures", "spawn", "spawn <wolf|corrupt|alpha|outlaw> [count]", "Spawn creatures or outlaws near you.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		n := 1
		if len(a) > 1 {
			if v, err := parseNum(a[1]); err == nil {
				n = int(v)
			}
		}
		if n < 1 || n > 30 {
			return "", errors.New("1 to 30 at a time")
		}
		p := c.w.Player
		for i := 0; i < n; i++ {
			x, y := p.X+float64(c.w.Rng.Intn(200)-100), p.Y+float64(c.w.Rng.Intn(140)-70)
			switch norm(a[0]) {
			case "wolf", "wolves":
				wf := c.w.SpawnWolf(p.Map, x, y, false, false, false)
				// a real wolf: the ecology gets it too (brought in from outside)
				if rg := c.w.ecoRegionAt(p.Map, x, y); rg >= 0 {
					ec := c.w.eco()
					an := ec.found(spIdx("wolf"), rg, ec.Day)
					ec.index()
					wf.Mon.Rec, wf.Mon.recRegion = an.ID, rg
				}
			case "corrupt", "hollow":
				c.w.SpawnWolf(p.Map, x, y, true, false, false)
			case "alpha", "boss":
				c.w.SpawnWolf(p.Map, x, y, true, true, false)
			case "outlaw", "bandit", "criminal":
				o := c.w.randomPerson(Human, RoleTraveller, p.Map, x, y)
				o.NPC.Faction, o.NPC.Bounty = "outlaw", 20+c.w.Rng.Intn(60)
			default:
				return "", fmt.Errorf("unknown creature \"%s\"", a[0])
			}
		}
		return fmt.Sprintf("%d %s appear.", n, a[0]), nil
	})

	// --- crime and prison
	reg("Crime & prison", "crime clear-wanted", "crime clear-wanted", "Forget all your crimes.", true, func(c *sinCtx, a []string) (string, error) {
		cs := c.w.Crime
		cs.Level, cs.Pursuing, cs.Bounty, cs.Arrest = 0, false, 0, nil
		for _, x := range c.w.Actors {
			if x.NPC != nil {
				for id := range x.NPC.Knows {
					for _, ev := range c.w.Events {
						if ev.ID == id && ev.Crime && ev.Who == c.w.Player.ID {
							delete(x.NPC.Knows, id)
						}
					}
				}
			}
		}
		return "Your record is clean.", nil
	})
	alias("clear-wanted", "crime clear-wanted")
	reg("Crime & prison", "crime set-wanted", "crime set-wanted <0-5>", "Set your wanted level.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		v, err := parseNum(a[0])
		if err != nil || v < 0 || v > 5 {
			return "", errors.New("0 to 5")
		}
		c.w.Crime.Level = v
		c.w.Crime.Pursuing = v >= 1
		return fmt.Sprintf("Wanted level %.0f.", v), nil
	})
	reg("Crime & prison", "crime bounty", "crime bounty <gold>", "Set the bounty on your head.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		v, err := parseNum(a[0])
		if err != nil {
			return "", err
		}
		c.w.Crime.Bounty = int(v)
		return fmt.Sprintf("Bounty: %d gold.", int(v)), nil
	})
	reg("Crime & prison", "prison list", "prison list", "Everyone in the cells.", false, func(c *sinCtx, a []string) (string, error) {
		var b strings.Builder
		for _, x := range c.w.Actors {
			if x.NPC != nil && x.NPC.Jailed {
				b.WriteString(fmt.Sprintf("%s — %.1f days left\n", x.Name, (x.NPC.JailUntil-c.w.Clock)/1440))
			}
		}
		if b.Len() == 0 {
			return "The cells are empty.", nil
		}
		return b.String(), nil
	})
	reg("Crime & prison", "prison release-all", "prison release-all", "Free every prisoner.", true, func(c *sinCtx, a []string) (string, error) {
		n := 0
		for _, x := range c.w.Actors {
			if x.NPC != nil && x.NPC.Jailed {
				x.NPC.JailUntil = c.w.Clock
				c.w.updateJailed(x)
				n++
			}
		}
		return fmt.Sprintf("%d released.", n), nil
	})

	// --- history, legends, reality
	reg("History", "history list", "history list [n] [filter]", "Read the world chronicle.", false, func(c *sinCtx, a []string) (string, error) {
		n := 20
		q := ""
		if len(a) > 0 {
			if v, err := parseNum(a[0]); err == nil {
				n, a = int(v), a[1:]
			}
			q = norm(strings.Join(a, " "))
		}
		var b strings.Builder
		h := c.w.History
		count := 0
		for i := len(h) - 1; i >= 0 && count < n; i-- {
			if q != "" && !strings.Contains(norm(h[i].Text), q) {
				continue
			}
			b.WriteString(fmt.Sprintf("[%d] %s — %s\n", i, h[i].DateString(), h[i].Text))
			count++
		}
		return b.String(), nil
	})
	reg("History", "history add", "history add <year> <text>", "World History Editor: add an event to the past (negative years are before the Age of Embers).", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		y, err := parseNum(a[0])
		if err != nil {
			return "", err
		}
		h := &HistEntry{Year: int(y), Ancient: int(y) < StartYear, Text: strings.Join(a[1:], " "), Importance: 3}
		c.w.History = append(c.w.History, h)
		c.w.sortHistory()
		c.w.spreadLore(h, 0.5)
		return "History rewritten: " + h.DateString() + " — " + h.Text, nil
	})
	reg("History", "history edit", "history edit <index> <new text>", "Change what happened.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		i, err := strconv.Atoi(a[0])
		if err != nil || i < 0 || i >= len(c.w.History) {
			return "", errors.New("no such entry (see /history list)")
		}
		c.w.History[i].Text = strings.Join(a[1:], " ")
		c.w.spreadLore(c.w.History[i], 0.3)
		return "The chronicle now reads: " + c.w.History[i].Text, nil
	})
	reg("History", "history remove", "history remove <index>", "Erase something from history.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		i, err := strconv.Atoi(a[0])
		if err != nil || i < 0 || i >= len(c.w.History) {
			return "", errors.New("no such entry")
		}
		t := c.w.History[i].Text
		c.w.History = append(c.w.History[:i], c.w.History[i+1:]...)
		return "Erased: " + t, nil
	})
	reg("History", "legend", "legend <name> <deeds...>", "Legend Creator: a legendary figure whose tales people tell.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		name, deeds := a[0], strings.Join(a[1:], " ")
		year := c.w.Year() - 20 - c.w.Rng.Intn(400)
		h := &HistEntry{Year: year, Ancient: true, Kind: HGeneral, Text: name + " " + deeds, Importance: 4}
		c.w.History = append(c.w.History, h)
		c.w.sortHistory()
		c.w.spreadLore(h, 0.7)
		return "The legend of " + name + " is now told in the valley.", nil
	})
	reg("History", "chronicle", "chronicle <text>", "Record something in today's chronicle.", true, func(c *sinCtx, a []string) (string, error) {
		c.w.ChronicleKind(HGeneral, 2, strings.Join(a, " "))
		return "Recorded.", nil
	})

	// --- saves and realities
	reg("Save & reality", "save", "save [slot 1-3]", "Save the world.", false, func(c *sinCtx, a []string) (string, error) {
		slot := c.g.Slot
		if len(a) > 0 {
			v, err := parseNum(a[0])
			if err != nil || v < 1 || v > 3 {
				return "", errors.New("slot 1-3")
			}
			slot = int(v) - 1
		}
		if err := c.g.Save(slot); err != nil {
			return "", err
		}
		return fmt.Sprintf("Saved to slot %d.", slot+1), nil
	})
	reg("Save & reality", "backup", "backup [name]", "Make a named backup of the world.", false, func(c *sinCtx, a []string) (string, error) {
		name := time.Now().Format("2006-01-02_1504")
		if len(a) > 0 {
			name = strings.Join(a, "_")
		}
		if err := c.g.writeFileSave(c.g.slotFile("backup", name)); err != nil {
			return "", err
		}
		return "Backup \"" + name + "\" made.", nil
	})
	alias("save backup", "backup")
	reg("Save & reality", "backups", "backups", "List named backups.", false, func(c *sinCtx, a []string) (string, error) {
		l := listFiles(c.g.SaveDir, "backup")
		if len(l) == 0 {
			return "No backups yet.", nil
		}
		return strings.Join(l, "\n"), nil
	})
	reg("Save & reality", "restore", "restore <backup name>", "Restore a named backup (the current world is backed up first).", false, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		path := c.g.slotFile("backup", strings.Join(a, "_"))
		if _, err := os.Stat(path); err != nil {
			return "", errors.New("no such backup (see /backups)")
		}
		_ = c.g.writeFileSave(c.g.slotFile("backup", "before-restore"))
		if err := c.g.readFileSave(path); err != nil {
			return "", err
		}
		return "Restored. (The world as it was is saved as backup \"before-restore\".)", nil
	})
	reg("Save & reality", "undo", "undo", "Undo the last admin change.", false, func(c *sinCtx, a []string) (string, error) {
		g := c.g
		if len(g.undo) == 0 {
			return "", errors.New("nothing to undo")
		}
		cur := g.snapshot("redo")
		s := g.undo[len(g.undo)-1]
		g.undo = g.undo[:len(g.undo)-1]
		if err := g.restore(s); err != nil {
			return "", err
		}
		if cur != nil {
			g.redo = append(g.redo, cur)
		}
		return "Undone.", nil
	})
	reg("Save & reality", "redo", "redo", "Redo what you undid.", false, func(c *sinCtx, a []string) (string, error) {
		g := c.g
		if len(g.redo) == 0 {
			return "", errors.New("nothing to redo")
		}
		cur := g.snapshot("undo")
		s := g.redo[len(g.redo)-1]
		g.redo = g.redo[:len(g.redo)-1]
		if err := g.restore(s); err != nil {
			return "", err
		}
		if cur != nil {
			g.undo = append(g.undo, cur)
		}
		return "Redone.", nil
	})
	reg("Save & reality", "rewind", "rewind <minutes|hours> [unit]", "World Rewind: return the world to an earlier hour of this session (a recovery snapshot is kept for /redo).", false, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		v, err := parseNum(a[0])
		if err != nil || v <= 0 {
			return "", errors.New("how far back?")
		}
		mins := v
		if len(a) > 1 && strings.HasPrefix(norm(a[1]), "hour") {
			mins *= 60
		} else if len(a) > 1 && strings.HasPrefix(norm(a[1]), "day") {
			mins *= 1440
		}
		g := c.g
		target := g.W.Clock - mins
		var best *snapshot
		for _, s := range g.timeline {
			if s.clock <= target {
				best = s
			}
		}
		if best == nil {
			if len(g.timeline) == 0 {
				return "", errors.New("no rewind points yet (one is kept every game hour)")
			}
			best = g.timeline[0]
		}
		cur := g.snapshot("before rewind")
		if err := g.restore(best); err != nil {
			return "", err
		}
		if cur != nil {
			g.redo = append(g.redo, cur)
		}
		return "The world rewinds to " + g.W.DateString() + " " + g.W.TimeString() + ". /redo to come back.", nil
	})
	reg("Save & reality", "reality new", "reality new <name>", "Alternate Reality: branch the world into a separate save you can experiment in.", false, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		name := strings.Join(a, "_")
		if err := c.g.writeFileSave(c.g.slotFile("reality", name)); err != nil {
			return "", err
		}
		c.g.reality = name
		return "Reality \"" + name + "\" branched. Your main saves are untouched.", nil
	})
	reg("Save & reality", "reality list", "reality list", "List alternate realities.", false, func(c *sinCtx, a []string) (string, error) {
		l := listFiles(c.g.SaveDir, "reality")
		if len(l) == 0 {
			return "No alternate realities.", nil
		}
		return strings.Join(l, "\n"), nil
	})
	reg("Save & reality", "reality enter", "reality enter <name>", "Step into an alternate reality (your current world is backed up first).", false, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		name := strings.Join(a, "_")
		path := c.g.slotFile("reality", name)
		if _, err := os.Stat(path); err != nil {
			return "", errors.New("no such reality")
		}
		_ = c.g.writeFileSave(c.g.slotFile("backup", "before-reality"))
		if err := c.g.readFileSave(path); err != nil {
			return "", err
		}
		c.g.reality = name
		return "You are in reality \"" + name + "\". /reality save keeps changes there.", nil
	})
	reg("Save & reality", "reality save", "reality save", "Save the reality you are in.", false, func(c *sinCtx, a []string) (string, error) {
		if c.g.reality == "" {
			return "", errors.New("you are in the main world (use /save)")
		}
		return "Reality saved.", c.g.writeFileSave(c.g.slotFile("reality", c.g.reality))
	})
}

func memKindFor(s string) (MemKind, float64, float64) {
	switch norm(s) {
	case "gift":
		return MemGift, 25, 10
	case "rescued", "saved", "rescue":
		return MemRescued, 45, 35
	case "helped", "help", "kindness":
		return MemHelped, 20, 15
	case "compliment":
		return MemCompliment, 10, 5
	case "insult":
		return MemInsult, -20, -10
	case "theft", "robbed":
		return MemTheft, -35, -40
	case "assault", "attacked":
		return MemAssault, -50, -40
	case "betrayal", "betrayed":
		return MemBrokenPromise, -55, -70
	case "threat":
		return MemThreat, -30, -30
	case "married":
		return MemMarried, 60, 50
	case "witnessed", "murder":
		return MemWitnessed, -20, -20
	}
	return MemImplanted, 0, 0
}

func editLook(l *Look, field, v string) error {
	n, _ := strconv.Atoi(v)
	hexv := func() (uint32, error) {
		h, err := strconv.ParseUint(strings.TrimPrefix(v, "#"), 16, 32)
		return uint32(h), err
	}
	named := func(names []string) (int, error) {
		for i, s := range names {
			if norm(s) == norm(v) {
				return i, nil
			}
		}
		if i, err := strconv.Atoi(v); err == nil && i >= 0 && i < len(names) {
			return i, nil
		}
		return 0, fmt.Errorf("choose one of: %s", strings.Join(names, ", "))
	}
	var err error
	switch norm(field) {
	case "hair":
		l.Hair, err = named(HairNames[:])
	case "haircolor", "hair color", "haircolour":
		l.HairC, err = hexv()
	case "skin":
		l.Skin, err = hexv()
	case "eyes", "eye":
		l.Eye, err = hexv()
	case "top", "clothes", "outfit":
		l.Top, err = named(TopNames[:])
	case "hat", "headwear":
		l.Hat, err = named(HatNames[:])
	case "build", "body":
		l.Build, err = named(BuildNames)
	case "height":
		l.Height, err = named(HeightNames)
	case "beard", "facial hair":
		l.Beard, err = named(BeardNames)
	case "mark", "marking", "scar", "tattoo":
		l.Mark, err = named(MarkNames)
	case "cape", "cloak":
		l.Cape = norm(v) != "off" && norm(v) != "none"
		if c, e2 := hexv(); e2 == nil {
			l.CapeC = c
		}
	case "color", "colour", "c1":
		l.C1, err = hexv()
	case "color2", "colour2", "c2":
		l.C2, err = hexv()
	default:
		_ = n
		return fmt.Errorf("unknown look field \"%s\"", field)
	}
	return err
}

// where resolves a destination: a building, a person, a map or tile coords.
func (c *sinCtx) where(a []string) (*Map, float64, float64, error) {
	w := c.w
	if len(a) == 0 {
		return nil, 0, 0, errors.New("where?")
	}
	if len(a) >= 2 {
		x, e1 := strconv.Atoi(a[0])
		y, e2 := strconv.Atoi(a[1])
		if e1 == nil && e2 == nil {
			m := w.Player.Map
			if len(a) >= 3 && w.Maps[a[2]] != nil {
				m = w.Maps[a[2]]
			}
			if !m.In(x, y) {
				return nil, 0, 0, errors.New("outside the map")
			}
			px, py := tileCenter(x, y)
			return m, px, py, nil
		}
	}
	q := norm(strings.Join(a, " "))
	switch q {
	case "mine", "old mine":
		px, py := tileCenter(8, 4)
		return w.Maps["mine"], px, py, nil
	case "upstairs", "kettle upstairs", "guest room":
		px, py := tileCenter(7, 6)
		return w.Maps["kettle_up"], px, py, nil
	case "square", "village", "thistledown", "town":
		px, py := tileCenter(60, 45)
		return w.Over, px, py, nil
	}
	for _, b := range w.Buildings {
		if strings.Contains(norm(b.Name), q) {
			x, y := b.Center()
			return b.Map, x, y, nil
		}
	}
	if x, err := c.findActor(strings.Join(a, " ")); err == nil {
		return x.Map, x.X + 16, x.Y, nil
	}
	return nil, 0, 0, fmt.Errorf("don't know where \"%s\" is", strings.Join(a, " "))
}

// randomPerson creates a random new resident near a point.
func (w *World) randomPerson(race Race, role Role, m *Map, x, y float64) *Actor {
	r := w.Rng
	skins := RaceSkins(race)
	l := Look{Race: race, Build: r.Intn(4), Height: r.Intn(3), Skin: skins[r.Intn(len(skins))], Hair: r.Intn(int(NumHair)),
		HairC: HairColors[r.Intn(len(HairColors))], Eye: EyeColors[r.Intn(len(EyeColors))], Top: []int{TopTunic, TopVest, TopCoat, TopJerkin, TopDress, TopRobe}[r.Intn(6)],
		C1: ClothColors[r.Intn(len(ClothColors))], C2: ClothColors[r.Intn(len(ClothColors))], Pants: 0x4a3a2e, Boots: 0x2e2220}
	if r.Chance(0.3) {
		l.Hat = r.Intn(int(NumHats))
		l.HatC = ClothColors[r.Intn(len(ClothColors))]
	}
	if role == RoleChild {
		l.Child = true
	}
	sur := surnames[r.Intn(len(surnames))]
	name := givenNames[r.Intn(len(givenNames))] + " " + sur
	for w.ByName[name] != nil {
		name = givenNames[r.Intn(len(givenNames))] + " " + surnames[r.Intn(len(surnames))]
	}
	age := 18 + r.Intn(40)
	if role == RoleChild {
		age = 6 + r.Intn(8)
	}
	return w.SpawnPerson(PersonSpec{Name: name, Look: l, Role: role, Home: w.buildingNamed("The Gilded Kettle"), Born: w.dayIndex() - age*DaysPerYear, Surname: sur, Map: m, X: x, Y: y})
}

// SetRelationship sets how two people relate, both ways where it applies.
func (w *World) SetRelationship(x, y *Actor, kind string) (string, error) {
	set := func(a, b *Actor, aff, trust float64, tag string, romance int, kin string, fam bool) {
		if a.NPC == nil {
			return
		}
		r := a.NPC.R(b.ID)
		r.Aff, r.Trust, r.Tag, r.Romance, r.Kin, r.Family = aff, trust, tag, romance, kin, fam
		r.Fam = math.Max(r.Fam, 70)
	}
	switch kind {
	case "stranger":
		if x.NPC != nil {
			delete(x.NPC.Rel, y.ID)
		}
		if y.NPC != nil {
			delete(y.NPC.Rel, x.ID)
		}
	case "acquaintance":
		set(x, y, 10, 20, "acquaintance", 0, "", false)
		set(y, x, 10, 20, "acquaintance", 0, "", false)
	case "friend":
		set(x, y, 55, 50, "friend", 0, "", false)
		set(y, x, 55, 50, "friend", 0, "", false)
	case "best friend":
		set(x, y, 90, 85, "best friend", 0, "", false)
		set(y, x, 90, 85, "best friend", 0, "", false)
	case "rival":
		set(x, y, -25, 0, "rival", 0, "", false)
		set(y, x, -25, 0, "rival", 0, "", false)
	case "enemy":
		set(x, y, -80, -60, "enemy", 0, "", false)
		set(y, x, -80, -60, "enemy", 0, "", false)
	case "crush":
		set(x, y, 50, 40, "crush", 1, "", false)
		if x.NPC != nil {
			x.NPC.R(y.ID).Attract = 70
		}
	case "lover":
		if x.NPC == nil || y.NPC == nil {
			return "", errors.New("both must be people of the world")
		}
		set(x, y, 75, 60, "lover", 2, "", false)
		set(y, x, 75, 60, "lover", 2, "", false)
		x.NPC.Courting, y.NPC.Courting = y.ID, x.ID
	case "spouse":
		if x.NPC == nil || y.NPC == nil {
			return "", errors.New("both must be people of the world")
		}
		w.Marry(x, y)
	case "parent", "child":
		par, ch := x, y
		if kind == "child" {
			par, ch = y, x
		}
		if ch.NPC == nil {
			return "", errors.New("the child must be a person of the world")
		}
		set(par, ch, 80, 80, "family", 0, "child", true)
		set(ch, par, 75, 80, "family", 0, "parent", true)
		if ch.NPC.Parents[0] == 0 {
			ch.NPC.Parents[0] = par.ID
		} else {
			ch.NPC.Parents[1] = par.ID
		}
		if par.NPC != nil {
			par.NPC.Children = appendUnique(par.NPC.Children, ch.ID)
		}
	case "sibling":
		set(x, y, 60, 60, "family", 0, "sibling", true)
		set(y, x, 60, 60, "family", 0, "sibling", true)
	case "mentor", "student":
		m, s := x, y
		if kind == "student" {
			m, s = y, x
		}
		set(m, s, 45, 55, "student", 0, "student", false)
		set(s, m, 55, 60, "mentor", 0, "mentor", false)
	default:
		return "", fmt.Errorf("unknown relationship \"%s\"", kind)
	}
	return firstName(x.Name) + " and " + firstName(y.Name) + ": " + kind + ".", nil
}
