package game

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// The gameplay accessibility audit (LIFE §203). For every major feature:
// how the player finds out about it, what they press, what it needs and
// where that comes from, the test that proves it works in ordinary play
// (without SIN), the villagers' own version of it and its test, where it
// is saved, and a real message the game gives when it can't be done. The
// audit checks each claim against the game itself: the tip or the words
// are really in the game, the control is a real action, every item has a
// way to be come by, the tests exist and don't use SIN, the save field is
// real, and the failure message is one the game really says.
type auditFeature struct {
	Name     string
	Discover string   // "tip:<key>" (a first-time tip) or words the game shows
	Control  string   // a bindable action, or words of a menu the game shows
	Items    []ItemID // what it needs
	Test     string   // proves it in ordinary play
	NPC      string   // the villagers' version ("" if it's the player's alone, with Why)
	NPCTest  string
	Why      string // why there's no villagers' version
	Persist  string // "SaveData.X" or "PlayerData.X"
	Failure  string // a message the game gives when it can't be done
}

var auditFeatures = []auditFeature{
	{Name: "Hand crafting from nothing", Discover: "By hand", Control: "Inventory", Items: []ItemID{IFibre, IStraightBranch, IFlint, IStone},
		Test: "TestFromNothingByHand", NPC: "a hermit builds a home with their own hands", NPCTest: "TestHermitBuildsAHome", Persist: "SaveData.Player", Failure: "You've nothing to cook with on you."},
	{Name: "Crafting at stations", Discover: "tip:bench", Control: "Interact / Talk", Items: []ItemID{IWood, IIronOre, IHammer},
		Test: "TestCraftingAtStations", NPC: "the smith works the anvil", NPCTest: "TestBlacksmithDay", Persist: "SaveData.Player", Failure: "You can't afford it."},
	{Name: "Cooking", Discover: "tip:stove", Control: "Interact / Talk", Items: []ItemID{IFish, ICarrot, IWheat},
		Test: "TestMeals", NPC: "the Kettle cooks and brews", NPCTest: "TestKettleBrewsItsAle", Persist: "PlayerData.Needs", Failure: "You've nothing to cook with on you."},
	{Name: "Fishing", Discover: "fishing", Control: "Use selected item", Items: []ItemID{IRodHazel, IWorm},
		Test: "TestStrikeAndReel", NPC: "fishers fish the river and rest a poor reach", NPCTest: "TestFishersRestAPoorReach", Persist: "PlayerData.Angling", Failure: "It got away..."},
	{Name: "Farming", Discover: "seeds", Control: "Use selected item", Items: []ItemID{ISeeds, IWater},
		Test: "TestSowWaterHarvest", NPC: "the farm's haymaking", NPCTest: "TestHaymakingShift", Persist: "SaveData.Objects", Failure: "You've no seeds."},
	{Name: "Bodily needs and privies", Discover: "You need a privy, and soon.", Control: "Interact / Talk",
		Test: "TestPriviesAndTheWilds", NPC: "villagers use privies, pots and the wild", NPCTest: "TestBodilyNeeds", Persist: "PlayerData.Relief", Failure: "You need a privy, and soon."},
	{Name: "Emotes and gestures", Discover: "Gesture", Control: "Gesture",
		Test: "TestGestures", NPC: "villagers gesture on their own and answer yours", NPCTest: "TestEmotesAndTouch", Persist: "SaveData.NPCs", Failure: "a kiss"},
	{Name: "Dancing", Discover: "Watch someone dance it, or ask to be taught.", Control: "Gesture",
		Test: "TestDancingContest", NPC: "a villager starts a dance and others join", NPCTest: "TestDancing", Persist: "SaveData.NPCs", Failure: "You don't know that one. Watch someone dance it, or ask to be taught."},
	{Name: "Tournaments", Discover: "tip:notice", Control: "Interact / Talk",
		Test: "TestTournamentPlayerBouts", NPC: "villagers enter, fight and watch", NPCTest: "TestTournamentVillagersAndCrowd", Persist: "SaveData.Tourneys", Failure: "It's too late to enter now."},
	{Name: "Justice and hearings", Discover: "tip:wanted", Control: "Interact / Talk",
		Test: "TestEvidenceAndAdvocates", NPC: "the Wardens bring a villager's case", NPCTest: "TestWardensBringCaseToHearing", Persist: "SaveData.Hearings", Failure: "The Wardens want a word with you."},
	{Name: "Inventions", Discover: "tip:stove", Control: "Interact / Talk", Items: []ItemID{IFish, IHerb},
		Test: "TestInventADish", NPC: "villagers invent and show it at the well", NPCTest: "TestNPCInventorsDemonstrate", Persist: "SaveData.Inventions", Failure: "It needs a name."},
	{Name: "Magic", Discover: "teach me your gift", Control: "Magic: Move II",
		Test: "TestMagicalGift", NPC: "the gifted use it in their work", NPCTest: "TestMagicTouchesTheWorld", Persist: "PlayerData.Mastery", Failure: "Not enough mana"},
	{Name: "Paid passage", Discover: "book passage", Control: "Interact / Talk",
		Test: "TestJourneyToKingsbridgeAndBack", Why: "villagers travel by the same passages in the realm's own reckoning", Persist: "SaveData.Travellers", Failure: "Full on the next one, I'm afraid. Try the one after."},
	{Name: "Founding a place", Discover: "Spend a week on the land with the settlers", Control: "Interact / Talk",
		Test: "TestPlayerFoundsAPlace", NPC: "crowns send out settlers in stages", NPCTest: "TestNPCsFoundASettlement", Persist: "SaveData.Realm", Failure: "You're too young to lead settlers."},
	{Name: "Childhood", Discover: "lessons", Control: "Interact / Talk",
		Test: "TestGrowingUp", NPC: "the valley's children grow, learn and come of age", NPCTest: "TestChildrenGrowYearByYear", Persist: "PlayerData.Age", Failure: "You're too young for that. Better not."},
	{Name: "Death and going on", Discover: "Begin another life: the next child born in the valley", Control: "Confirm",
		Test: "TestAnotherLifeIsABirth", Why: "villagers' lives simply go on; the choice is the player's", Persist: "SaveData.Legacies", Failure: "estate"},
	{Name: "Remains and belongings", Discover: "The body of ", Control: "Interact / Talk",
		Test: "TestRemainsAndBelongings", NPC: "family lay the dead to rest and take their things", NPCTest: "TestRemainsAndBelongings", Persist: "SaveData.Remains", Failure: "Someone lies here under a cloak."},
	{Name: "Building", Discover: "Build mode", Control: "Build mode", Items: []ItemID{IWood, IStone},
		Test: "TestBuildMode", NPC: "builders raise what's planned", NPCTest: "TestBuildingPlans", Persist: "SaveData.Projects", Failure: "You're too tired to build."},
	{Name: "Romance and family", Discover: "courting", Control: "Interact / Talk",
		Test: "TestPlayerRomanceAndFamily", NPC: "villagers court, wed and mourn", NPCTest: "TestWeddingAndFuneral", Persist: "SaveData.Ceremonies", Failure: " isn't interested in learning from you."},
	{Name: "Horses", Discover: "Gil at the farm sells horses", Control: "Whistle for your horse", Items: []ItemID{ISaddle},
		Test: "TestHorses", NPC: "the caravan's mule and the stables", NPCTest: "TestStablesAndTheCaravanMule", Persist: "SaveData.Horses", Failure: "You whistle. Nothing comes. (Gil at the farm sells horses.)"},
	{Name: "Pets", Discover: "shies away from your hand", Control: "Interact / Talk",
		Test: "TestPetsTameFollowGuardAndSave", NPC: "villagers keep animals", NPCTest: "TestKeepingWildAnimals", Persist: "SaveData.Pets", Failure: "shies away from your hand."},
	{Name: "Campfires", Discover: "kindling", Control: "Use selected item", Items: []ItemID{IFlint, IFirewood},
		Test: "TestCampfire", NPC: "travellers and camps", NPCTest: "TestCampsAndRealmExpeditions", Persist: "SaveData.Campfires", Failure: "It's pouring. The kindling won't catch. (A dry fuel bundle would.)"},
	{Name: "Passing time", Discover: "Stop passing time for...", Control: "Time (speed, waiting, routines)",
		Test: "TestPassTimeInterruptions", Why: "the world's people live through the same time", Persist: "SaveData.Clock", Failure: "Danger nearby"},
	{Name: "Music", Discover: "Play for the judge", Control: "Use selected item", Items: []ItemID{ILute},
		Test: "TestPlayTheLute", NPC: "minstrels play and compete", NPCTest: "TestMinstrelsContest", Persist: "SaveData.Player", Failure: "The room's heard you tonight"},
	{Name: "Trade at stalls", Discover: "stall", Control: "Interact / Talk",
		Test: "TestStallCustomersBuy", NPC: "villagers shop and keep stalls", NPCTest: "TestMarketStalls", Persist: "SaveData.Player", Failure: "You can't afford it."},
}

func TestGameplayAccessibilityAudit(t *testing.T) {
	w := newTestWorld(t)
	q := w.acquisitions()
	// the game's own words and its tests, read from the source
	src, tests := "", map[string]string{}
	files, _ := os.ReadDir(".")
	fn := regexp.MustCompile(`(?m)^func (Test\w+)\(`)
	for _, f := range files {
		b, err := os.ReadFile(f.Name())
		if err != nil || !strings.HasSuffix(f.Name(), ".go") {
			continue
		}
		if !strings.HasSuffix(f.Name(), "_test.go") {
			src += string(b)
			continue
		}
		s := string(b)
		locs := fn.FindAllStringSubmatchIndex(s, -1)
		for i, l := range locs {
			end := len(s)
			if i+1 < len(locs) {
				end = locs[i+1][0]
			}
			tests[s[l[2]:l[3]]] = s[l[0]:end]
		}
	}
	tipKeys := map[string]bool{}
	for _, tp := range tips {
		tipKeys[tp.Key] = true
	}
	actions := map[string]bool{}
	for _, a := range e.ActionNames {
		actions[a] = true
	}
	field := func(path string) bool {
		parts := strings.SplitN(path, ".", 2)
		if len(parts) != 2 {
			return false
		}
		var ty reflect.Type
		switch parts[0] {
		case "SaveData":
			ty = reflect.TypeOf(SaveData{})
		case "PlayerData":
			ty = reflect.TypeOf(PlayerData{})
		default:
			return false
		}
		_, ok := ty.FieldByName(parts[1])
		return ok
	}
	sinFree := func(name string) string {
		body, ok := tests[name]
		if !ok {
			return "no such test"
		}
		for _, s := range []string{"SinExec", "sin(t,", "g.Sin ="} {
			if strings.Contains(body, s) {
				return "uses SIN"
			}
		}
		return ""
	}
	for _, f := range auditFeatures {
		var bad []string
		if k, ok := strings.CutPrefix(f.Discover, "tip:"); ok {
			if !tipKeys[k] {
				bad = append(bad, "no tip "+k)
			}
		} else if !strings.Contains(src, f.Discover) {
			bad = append(bad, "the game never says "+f.Discover)
		}
		if !actions[f.Control] && !strings.Contains(src, f.Control) {
			bad = append(bad, "no control "+f.Control)
		}
		for _, id := range f.Items {
			if !itemOK(id) || len(q.routes(id)) == 0 {
				bad = append(bad, "no way to come by "+itemBaseName(id))
			}
		}
		if why := sinFree(f.Test); why != "" {
			bad = append(bad, f.Test+": "+why)
		}
		if f.NPC != "" {
			if why := sinFree(f.NPCTest); why != "" {
				bad = append(bad, f.NPCTest+": "+why)
			}
		} else if f.Why == "" {
			bad = append(bad, "no villagers' version and no reason given")
		}
		if !field(f.Persist) {
			bad = append(bad, "not saved: "+f.Persist)
		}
		if !strings.Contains(src, f.Failure) {
			bad = append(bad, "the game never says "+f.Failure)
		}
		if len(bad) > 0 {
			t.Errorf("%s: %s", f.Name, strings.Join(bad, "; "))
		}
	}
	t.Logf("%d major features audited", len(auditFeatures))
}

// LIFE §8: every item says what it's for, not just what it is.
func TestEveryItemSaysWhatItDoes(t *testing.T) {
	for id := ItemID(1); id < NumItems; id++ {
		it := Items[id]
		if it == nil {
			continue
		}
		if len(it.Desc) < 30 {
			t.Errorf("%s: %q says too little", it.Name, it.Desc)
		}
	}
}
