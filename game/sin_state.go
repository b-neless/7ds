package game

// AdminState holds SIN's persistent switches for one save. Cheats are
// individually toggled; every change is also journalled for undo.

type Cheat int

const (
	CheatGod Cheat = iota
	CheatInfMana
	CheatInfStamina
	CheatNoNeeds
	CheatNoClip
	CheatInvisible
	CheatNoCrime
	CheatFlight
	CheatInfGold
	CheatNoAging
	CheatInstantCraft
	CheatOneHit
	NumCheats
)

var CheatNames = [NumCheats]string{"godmode", "infmana", "infstamina", "noneeds", "noclip", "invisible", "nocrime", "flight", "infgold", "noaging", "instantcraft", "onehit"}
var CheatDescs = [NumCheats]string{
	"Take no damage and never fall.",
	"Mana never runs out.",
	"Stamina never runs out.",
	"No hunger, thirst, tiredness or dirt.",
	"Walk through walls and water.",
	"Ordinary people can't see you.",
	"Crimes are never noticed or punished.",
	"Fly over anything (implies no-clip outdoors).",
	"Purchases never cost gold.",
	"You never age.",
	"Crafting completes instantly without materials.",
	"Your hits defeat anything in one blow.",
}

type AdminState struct {
	Unlocked   bool
	Cheats     [NumCheats]bool
	SpeedMul   float64 // player movement multiplier (0 = normal)
	SimSpeed   float64 // world simulation multiplier (0 = normal)
	FreezeNPCs bool
	TimeFrozen bool
	HideAdmin  bool // NPCs never react to admin powers
	Log        []AdminLogEntry
	Custom     []CustomItem
}

// CustomItem is an item made in SIN's content creator.
type CustomItem struct {
	Name   string
	Base   ItemID
	Dmg    float64
	Armour float64
	Price  int
	Desc   string
}

type AdminLogEntry struct {
	When    string
	Command string
	Result  string
}

func (s *AdminState) On(c Cheat) bool { return s != nil && s.Cheats[c] }
