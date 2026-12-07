package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Birds of the country. Every part of the valley and every land around it
// holds real numbers of each kind of bird that lives there: the grown
// birds, this year's young, and, for those that go away for part of the
// year, the ones away. They eat the country's seeds, its flies and
// beetles, its worms, its fish, its carrion, and each other: the hawks and
// owls take voles, young rabbits and small birds, the herons and
// kingfishers take the fish out of the same waters you fish, the crows and
// magpies rob nests. In the valley every pair that breeds has a real nest
// in a real place (a tree, a hole in one, the eaves of a house, the reeds,
// a scrape in the meadow, a cliff ledge, a nest box), with real eggs that
// are sat on, hatch or don't, chicks that are fed from the food there is,
// and fledge, or don't. Fell the tree and the nest goes with it. Swallows
// and quail come in spring and go in autumn; geese come for the winter.
// Nothing is topped up: a kind that fails to breed for long enough dies
// out, here or everywhere.

// BirdFood: what birds live on.
const (
	BFSeeds   = iota // grain, weed seed, berries, nuts
	BFFlies          // insects caught on the wing and in the leaves
	BFWorms          // worms, beetles and slugs on the ground (the hedgehogs' food)
	BFFish           // small fish
	BFMeat           // prey: voles, rabbits, birds
	BFCarrion        // the dead
	BFWater          // pondweed and grazing (waterfowl)
	nBirdFood
)

// NestSite: where a kind nests.
const (
	NestCanopy = iota // twigs in the branches of a tree
	NestCavity        // a hole in a tree (or a nest box)
	NestEaves         // under the eaves of a building
	NestReeds         // in the reeds at the water's edge
	NestGround        // a scrape in the meadow grass
	NestCliff         // a ledge on a cliff
	NestBank          // a burrow in a bank over the water
	NestBox           // a box someone put up (counted as a cavity)
)

var nestSiteNames = []string{"in the branches of a tree", "in a hole in a tree", "under the eaves", "in the reeds", "in a scrape in the grass", "on a cliff ledge", "in a burrow in the bank", "in a nest box"}

// Migrant: when a kind is here.
const (
	Resident = iota
	SummerVisitor
	WinterVisitor
)

type BirdDef struct {
	Key, Name, Plural, Family string
	Food                      [nBirdFood]float64 // shares of its diet
	Prey                      map[string]float64 // what a hunter takes: vole, rabbit, smallbird, pigeon, duck
	// habitat: pairs a tile of each will hold
	Meadow, Forest, Water, Garden, Cliff float64
	Nest                                 int
	Clutch                               [2]int
	Incubate, Fledge                     int // days
	Broods                               int
	Breed                                [4]bool
	Migrant                              int
	Need                                 float64 // food a day
	AdultMort, JuvMort                   float64 // a year
	Raider                               float64 // robs other birds' nests
	Hardy                                float64 // 0 small and frail in frost .. 1 shrugs it off
	Flock, Night                         bool
	Size                                 int // 0 small, 1 thrush, 2 pigeon, 3 crow, 4 big
	Body, Wing, Belly, Beak              uint32
	Desc                                 string
}

var Birds = []*BirdDef{
	{Key: "sparrow", Name: "House sparrow", Plural: "house sparrows", Family: "Sparrow", Food: [nBirdFood]float64{BFSeeds: 0.7, BFFlies: 0.3},
		Meadow: 0.004, Garden: 0.07, Nest: NestEaves, Clutch: [2]int{3, 5}, Incubate: 3, Fledge: 3, Broods: 2, Breed: [4]bool{true, true, false, false},
		Need: 0.01, AdultMort: 0.45, JuvMort: 0.6, Hardy: 0.5, Flock: true, Size: 0, Body: 0x8a6a4a, Wing: 0x6a4a2e, Belly: 0xc8bca8, Beak: 0x3a3a3a,
		Desc: "Chirps and squabbles round every house, nesting under the eaves and living on the grain people spill. Where there are no houses there are no sparrows."},
	{Key: "chaffinch", Name: "Chaffinch", Plural: "chaffinches", Family: "Finch", Food: [nBirdFood]float64{BFSeeds: 0.6, BFFlies: 0.4},
		Meadow: 0.002, Forest: 0.012, Garden: 0.02, Nest: NestCanopy, Clutch: [2]int{3, 5}, Incubate: 3, Fledge: 3, Broods: 2, Breed: [4]bool{true, true, false, false},
		Need: 0.01, AdultMort: 0.4, JuvMort: 0.6, Hardy: 0.5, Size: 0, Body: 0xc07a6a, Wing: 0x4a5a6a, Belly: 0xe0a898, Beak: 0x8a8a90,
		Desc: "The commonest song of the woods in spring, a rattle ending in a flourish. Builds a neat cup of moss in a fork of a tree."},
	{Key: "goldfinch", Name: "Goldfinch", Plural: "goldfinches", Family: "Finch", Food: [nBirdFood]float64{BFSeeds: 0.9, BFFlies: 0.1},
		Meadow: 0.004, Garden: 0.02, Nest: NestCanopy, Clutch: [2]int{4, 6}, Incubate: 3, Fledge: 3, Broods: 2, Breed: [4]bool{false, true, false, false},
		Need: 0.008, AdultMort: 0.45, JuvMort: 0.6, Hardy: 0.4, Flock: true, Size: 0, Body: 0xb89a6a, Wing: 0x2a2a2a, Belly: 0xf0e8d8, Beak: 0xe8d8c0,
		Desc: "A little bird with a red face and a bar of gold on each wing, tumbling over the thistles in charms of a dozen."},
	{Key: "robin", Name: "Robin", Plural: "robins", Family: "Chat", Food: [nBirdFood]float64{BFFlies: 0.4, BFWorms: 0.4, BFSeeds: 0.2},
		Forest: 0.008, Garden: 0.04, Nest: NestBank, Clutch: [2]int{4, 6}, Incubate: 3, Fledge: 3, Broods: 2, Breed: [4]bool{true, true, false, false},
		Need: 0.01, AdultMort: 0.5, JuvMort: 0.65, Hardy: 0.35, Size: 0, Body: 0x8a6a48, Wing: 0x7a5a3a, Belly: 0xe0703a, Beak: 0x3a3030,
		Desc: "Sings all winter from a fence post, the only bird that does, and follows a spade for the worms it turns. Fights any other robin in its garden."},
	{Key: "blackbird", Name: "Blackbird", Plural: "blackbirds", Family: "Thrush", Food: [nBirdFood]float64{BFWorms: 0.5, BFSeeds: 0.3, BFFlies: 0.2},
		Meadow: 0.002, Forest: 0.008, Garden: 0.04, Nest: NestCanopy, Clutch: [2]int{3, 5}, Incubate: 3, Fledge: 3, Broods: 2, Breed: [4]bool{true, true, false, false},
		Need: 0.02, AdultMort: 0.35, JuvMort: 0.6, Hardy: 0.55, Size: 1, Body: 0x1e1e22, Wing: 0x16161a, Belly: 0x26262a, Beak: 0xf0a020,
		Desc: "The cock is black with a gold bill, the hen brown. Its evening song from the roof ridges is the best in the valley."},
	{Key: "swallow", Name: "Swallow", Plural: "swallows", Family: "Swallow", Food: [nBirdFood]float64{BFFlies: 1},
		Meadow: 0.003, Water: 0.02, Garden: 0.015, Nest: NestEaves, Clutch: [2]int{4, 5}, Incubate: 3, Fledge: 4, Broods: 2, Breed: [4]bool{false, true, false, false},
		Migrant: SummerVisitor, Need: 0.012, AdultMort: 0.45, JuvMort: 0.65, Hardy: 0.2, Flock: true, Size: 0, Body: 0x24305a, Wing: 0x1a2448, Belly: 0xf0e8e0, Beak: 0x2a2a2a,
		Desc: "Comes from the far south at the turn of spring to nest in barns and under eaves, hawking flies low over the meadows and the water all summer. Gone again in autumn."},
	{Key: "starling", Name: "Starling", Plural: "starlings", Family: "Starling", Food: [nBirdFood]float64{BFWorms: 0.4, BFFlies: 0.3, BFSeeds: 0.3},
		Meadow: 0.006, Garden: 0.02, Nest: NestCavity, Clutch: [2]int{4, 6}, Incubate: 3, Fledge: 4, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.015, AdultMort: 0.35, JuvMort: 0.6, Hardy: 0.6, Flock: true, Size: 1, Body: 0x2a2a34, Wing: 0x22222c, Belly: 0x3a3a48, Beak: 0xe0c040,
		Desc: "Glossy and spangled, a mimic of every sound it hears. In winter they gather in great murmurations over the reeds at dusk."},
	{Key: "woodpecker", Name: "Great spotted woodpecker", Plural: "great spotted woodpeckers", Family: "Woodpecker", Food: [nBirdFood]float64{BFFlies: 0.6, BFSeeds: 0.4},
		Forest: 0.004, Garden: 0.002, Nest: NestCavity, Clutch: [2]int{4, 6}, Incubate: 3, Fledge: 4, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.018, AdultMort: 0.3, JuvMort: 0.55, Hardy: 0.6, Size: 1, Body: 0x1e1e1e, Wing: 0x1a1a1a, Belly: 0xe8e4dc, Beak: 0x4a4a4a,
		Desc: "Drums on dead branches in spring and chisels its own nest hole in a trunk. Black and white with a crimson patch under the tail."},
	{Key: "bluetit", Name: "Blue tit", Plural: "blue tits", Family: "Tit", Food: [nBirdFood]float64{BFFlies: 0.7, BFSeeds: 0.3},
		Forest: 0.01, Garden: 0.025, Nest: NestCavity, Clutch: [2]int{6, 10}, Incubate: 3, Fledge: 4, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.007, AdultMort: 0.5, JuvMort: 0.7, Hardy: 0.3, Size: 0, Body: 0x6a9a5a, Wing: 0x4a7ac0, Belly: 0xf0d850, Beak: 0x2a2a2a,
		Desc: "Hangs upside down from twigs after caterpillars. Lays a great clutch in a hole in a tree, or in a nest box if anyone puts one up, timed to the caterpillars of the oaks."},
	{Key: "woodpigeon", Name: "Wood pigeon", Plural: "wood pigeons", Family: "Pigeon", Food: [nBirdFood]float64{BFSeeds: 1},
		Meadow: 0.003, Forest: 0.005, Garden: 0.01, Nest: NestCanopy, Clutch: [2]int{2, 2}, Incubate: 4, Fledge: 5, Broods: 2, Breed: [4]bool{true, true, false, false},
		Need: 0.03, AdultMort: 0.3, JuvMort: 0.5, Hardy: 0.7, Flock: true, Size: 2, Body: 0x8a8e9a, Wing: 0x7a7e8a, Belly: 0xb8a0a8, Beak: 0xe0a0a0,
		Desc: "Plump and grey with a white neck patch, clattering out of the trees. Its flimsy nest of sticks barely holds its two white eggs. Gets fat on the fields' grain."},
	{Key: "dove", Name: "Rock dove", Plural: "rock doves", Family: "Pigeon", Food: [nBirdFood]float64{BFSeeds: 1},
		Garden: 0.03, Cliff: 0.004, Nest: NestEaves, Clutch: [2]int{2, 2}, Incubate: 4, Fledge: 5, Broods: 2, Breed: [4]bool{true, true, false, false},
		Need: 0.025, AdultMort: 0.3, JuvMort: 0.5, Hardy: 0.6, Flock: true, Size: 2, Body: 0x8a8a96, Wing: 0x7a7a88, Belly: 0x9a8aa0, Beak: 0x4a4a4a,
		Desc: "The blue-grey dove of cliffs and church towers, nesting on any ledge it can find. Wherever there's spilt grain there are doves."},
	{Key: "pheasant", Name: "Pheasant", Plural: "pheasants", Family: "Gamebird", Food: [nBirdFood]float64{BFSeeds: 0.7, BFWorms: 0.3},
		Meadow: 0.0015, Forest: 0.002, Nest: NestGround, Clutch: [2]int{8, 12}, Incubate: 4, Fledge: 4, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.04, AdultMort: 0.45, JuvMort: 0.7, Hardy: 0.6, Size: 3, Body: 0xb0602a, Wing: 0x8a5a2a, Belly: 0xc0703a, Beak: 0xd8c8a0,
		Desc: "The cock is copper and green with a long barred tail and a red face; the hen sits alone on a great clutch in the grass, hard to see until you nearly tread on her."},
	{Key: "partridge", Name: "Grey partridge", Plural: "grey partridges", Family: "Gamebird", Food: [nBirdFood]float64{BFSeeds: 0.7, BFWorms: 0.3},
		Meadow: 0.003, Nest: NestGround, Clutch: [2]int{10, 15}, Incubate: 4, Fledge: 3, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.025, AdultMort: 0.5, JuvMort: 0.7, Hardy: 0.5, Flock: true, Size: 2, Body: 0x9a8a72, Wing: 0x8a6a4a, Belly: 0xb0a088, Beak: 0x6a6a60,
		Desc: "Keeps in coveys on the open fields and whirrs off low when flushed. A pair raises one great brood a year in a scrape under the hedge."},
	{Key: "quail", Name: "Quail", Plural: "quail", Family: "Gamebird", Food: [nBirdFood]float64{BFSeeds: 0.7, BFFlies: 0.3},
		Meadow: 0.0015, Nest: NestGround, Clutch: [2]int{8, 12}, Incubate: 3, Fledge: 3, Broods: 1, Breed: [4]bool{false, true, false, false},
		Migrant: SummerVisitor, Need: 0.012, AdultMort: 0.55, JuvMort: 0.7, Hardy: 0.3, Size: 1, Body: 0xa08a62, Wing: 0x8a6a42, Belly: 0xc0a880, Beak: 0x6a6a60,
		Desc: "Heard far more often than seen: wet-my-lips, wet-my-lips from the summer corn. Comes in spring and goes in autumn, walking more than it flies."},
	{Key: "crow", Name: "Carrion crow", Plural: "carrion crows", Family: "Crow", Food: [nBirdFood]float64{BFCarrion: 0.35, BFSeeds: 0.25, BFWorms: 0.25, BFFlies: 0.15},
		Meadow: 0.0015, Forest: 0.0015, Garden: 0.004, Nest: NestCanopy, Clutch: [2]int{3, 5}, Incubate: 4, Fledge: 5, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.04, AdultMort: 0.2, JuvMort: 0.5, Raider: 0.03, Hardy: 0.9, Size: 3, Body: 0x1a1a1e, Wing: 0x141418, Belly: 0x1e1e22, Beak: 0x1a1a1a,
		Desc: "Black from bill to toe. Eats anything: the dead, grain, worms, and the eggs and chicks of other birds. Clever, wary and long-lived."},
	{Key: "raven", Name: "Raven", Plural: "ravens", Family: "Crow", Food: [nBirdFood]float64{BFCarrion: 0.2, BFWorms: 0.4, BFMeat: 0.15, BFSeeds: 0.25},
		Prey: map[string]float64{"vole": 0.3, "mouse": 0.5, "smallbird": 0.2}, Cliff: 0.006, Forest: 0.0005, Meadow: 0.0002, Nest: NestCliff, Clutch: [2]int{3, 5}, Incubate: 5, Fledge: 6, Broods: 1,
		Breed: [4]bool{false, false, false, true}, Need: 0.06, AdultMort: 0.12, JuvMort: 0.4, Raider: 0.01, Hardy: 1, Size: 4, Body: 0x141418, Wing: 0x101014, Belly: 0x18181c, Beak: 0x141414,
		Desc: "A great black bird of the fells and crags with a deep croak, tumbling in the wind for the joy of it. Nests on cliff ledges in the depth of winter. Follows wolves for what they leave."},
	{Key: "magpie", Name: "Magpie", Plural: "magpies", Family: "Crow", Food: [nBirdFood]float64{BFWorms: 0.35, BFSeeds: 0.25, BFCarrion: 0.2, BFFlies: 0.2},
		Meadow: 0.001, Garden: 0.012, Forest: 0.002, Nest: NestCanopy, Clutch: [2]int{5, 7}, Incubate: 4, Fledge: 5, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.03, AdultMort: 0.3, JuvMort: 0.55, Raider: 0.04, Hardy: 0.8, Size: 3, Body: 0x1e1e2a, Wing: 0x2a3a6a, Belly: 0xf0f0ec, Beak: 0x1a1a1a,
		Desc: "Black and white with a long green-glossed tail, chattering from the hedges. Builds a domed nest of thorns, and robs the nests of smaller birds."},
	{Key: "jay", Name: "Jay", Plural: "jays", Family: "Crow", Food: [nBirdFood]float64{BFSeeds: 0.6, BFFlies: 0.3, BFWorms: 0.1},
		Forest: 0.004, Nest: NestCanopy, Clutch: [2]int{4, 6}, Incubate: 4, Fledge: 5, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.025, AdultMort: 0.3, JuvMort: 0.55, Raider: 0.025, Hardy: 0.7, Size: 2, Body: 0xb08a78, Wing: 0x3a6ab0, Belly: 0xc8a090, Beak: 0x2a2a2a,
		Desc: "A shy pinkish crow with a flash of blue on the wing and a screech that warns the whole wood. Buries acorns all autumn and finds most of them again."},
	{Key: "kestrel", Name: "Kestrel", Plural: "kestrels", Family: "Falcon", Food: [nBirdFood]float64{BFMeat: 0.75, BFFlies: 0.15, BFWorms: 0.1},
		Prey: map[string]float64{"vole": 1, "mouse": 0.4, "smallbird": 0.15}, Meadow: 0.0008, Garden: 0.0004, Cliff: 0.002, Nest: NestCavity, Clutch: [2]int{3, 5}, Incubate: 4, Fledge: 5, Broods: 1,
		Breed: [4]bool{true, false, false, false}, Need: 0.6, AdultMort: 0.3, JuvMort: 0.6, Hardy: 0.6, Size: 2, Body: 0xb0703a, Wing: 0x8a5a30, Belly: 0xe0c090, Beak: 0x3a3a40,
		Desc: "Hangs on the wind over the meadow, head still, wings flickering, and drops on the voles in the grass. Where the voles fail, the kestrels fail."},
	{Key: "buzzard", Name: "Buzzard", Plural: "buzzards", Family: "Hawk", Food: [nBirdFood]float64{BFMeat: 0.6, BFCarrion: 0.1, BFWorms: 0.3},
		Prey: map[string]float64{"vole": 0.6, "rabbit": 0.3, "mouse": 0.6, "smallbird": 0.1}, Meadow: 0.0008, Forest: 0.0008, Nest: NestCanopy, Clutch: [2]int{2, 3}, Incubate: 5, Fledge: 6, Broods: 1,
		Breed: [4]bool{true, false, false, false}, Need: 0.8, AdultMort: 0.15, JuvMort: 0.5, Hardy: 0.8, Size: 4, Body: 0x6a4a32, Wing: 0x5a3a28, Belly: 0xc8b090, Beak: 0x3a3a3a,
		Desc: "A broad-winged hawk that soars in wide circles over the woods, mewing. Takes voles and young rabbits, and isn't above earthworms after rain."},
	{Key: "falcon", Name: "Peregrine falcon", Plural: "peregrine falcons", Family: "Falcon", Food: [nBirdFood]float64{BFMeat: 0.9, BFCarrion: 0.1},
		Prey: map[string]float64{"pigeon": 1, "smallbird": 0.6, "duck": 0.2}, Cliff: 0.003, Nest: NestCliff, Clutch: [2]int{3, 4}, Incubate: 5, Fledge: 6, Broods: 1,
		Breed: [4]bool{true, false, false, false}, Need: 0.6, AdultMort: 0.15, JuvMort: 0.5, Hardy: 0.8, Size: 3, Body: 0x4a5a6a, Wing: 0x3a4a5a, Belly: 0xe8e0d8, Beak: 0x2a2a30,
		Desc: "The fastest thing alive, stooping on pigeons from a great height. Nests on high crags. Prized above any other bird by those who fly hawks."},
	{Key: "eagle", Name: "Golden eagle", Plural: "golden eagles", Family: "Eagle", Food: [nBirdFood]float64{BFMeat: 0.65, BFCarrion: 0.2, BFWorms: 0.15},
		Prey: map[string]float64{"rabbit": 1, "mouse": 0.8, "duck": 0.3}, Cliff: 0.01, Nest: NestCliff, Clutch: [2]int{1, 2}, Incubate: 6, Fledge: 8, Broods: 1,
		Breed: [4]bool{true, false, false, false}, Need: 0.5, AdultMort: 0.05, JuvMort: 0.4, Hardy: 1, Size: 4, Body: 0x5a3e28, Wing: 0x4a3220, Belly: 0x6a4a30, Beak: 0x3a3a3a,
		Desc: "A huge dark eagle of the high fells, gold on the nape, hunting hares and rabbits over the open hill. A pair holds a vast range and raises one young a year at best."},
	{Key: "tawnyowl", Name: "Tawny owl", Plural: "tawny owls", Family: "Owl", Food: [nBirdFood]float64{BFMeat: 0.7, BFWorms: 0.2, BFFlies: 0.1},
		Prey: map[string]float64{"mouse": 1, "vole": 0.5, "smallbird": 0.25}, Forest: 0.0012, Garden: 0.0005, Nest: NestCavity, Clutch: [2]int{2, 4}, Incubate: 5, Fledge: 6, Broods: 1,
		Breed: [4]bool{false, false, false, true}, Need: 0.6, AdultMort: 0.2, JuvMort: 0.6, Hardy: 0.8, Night: true, Size: 2, Body: 0x8a6a4a, Wing: 0x7a5a3a, Belly: 0xb09a7a, Beak: 0xb0a070,
		Desc: "The owl of the woods: the to-whit and to-whoo you hear at night are a pair calling to each other. Nests in a hollow tree and stays in the same wood all its life."},
	{Key: "barnowl", Name: "Barn owl", Plural: "barn owls", Family: "Owl", Food: [nBirdFood]float64{BFMeat: 0.85, BFFlies: 0.15},
		Prey: map[string]float64{"vole": 1, "mouse": 1}, Meadow: 0.0009, Garden: 0.0015, Nest: NestEaves, Clutch: [2]int{3, 6}, Incubate: 5, Fledge: 6, Broods: 1,
		Breed: [4]bool{true, false, false, false}, Need: 0.45, AdultMort: 0.28, JuvMort: 0.55, Hardy: 0.55, Night: true, Size: 2, Body: 0xd8b880, Wing: 0xc8a870, Belly: 0xf4f0e8, Beak: 0xd8c8b0,
		Desc: "A pale ghost quartering the meadows at dusk, nesting in barns and lofts. Lives on voles alone, and a long snowy winter kills many."},
	{Key: "heron", Name: "Grey heron", Plural: "grey herons", Family: "Heron", Food: [nBirdFood]float64{BFFish: 0.85, BFMeat: 0.15},
		Prey: map[string]float64{"vole": 1}, Water: 0.006, Nest: NestCanopy, Clutch: [2]int{3, 5}, Incubate: 5, Fledge: 7, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.15, AdultMort: 0.25, JuvMort: 0.6, Hardy: 0.5, Size: 4, Body: 0x9aa0a8, Wing: 0x7a828c, Belly: 0xe8e8e8, Beak: 0xd8b040,
		Desc: "Stands grey and patient in the shallows until a fish comes by, then strikes. Nests in colonies of great stick nests at the tops of tall trees by the water."},
	{Key: "kingfisher", Name: "Kingfisher", Plural: "kingfishers", Family: "Kingfisher", Food: [nBirdFood]float64{BFFish: 1},
		Water: 0.004, Nest: NestBank, Clutch: [2]int{5, 7}, Incubate: 3, Fledge: 4, Broods: 2, Breed: [4]bool{true, true, false, false},
		Need: 0.04, AdultMort: 0.55, JuvMort: 0.7, Hardy: 0.15, Size: 0, Body: 0x2a8aba, Wing: 0x2a7ab0, Belly: 0xe08030, Beak: 0x1a1a1a,
		Desc: "A streak of blue along the river, diving from an overhanging branch for minnows. Digs a tunnel into a bank to nest. A hard winter that freezes the water can kill nearly all of them."},
	{Key: "goose", Name: "Greylag goose", Plural: "greylag geese", Family: "Goose", Food: [nBirdFood]float64{BFWater: 1},
		Water: 0.004, Meadow: 0.0003, Nest: NestReeds, Clutch: [2]int{4, 6}, Incubate: 5, Fledge: 6, Broods: 1, Breed: [4]bool{true, false, false, false},
		Migrant: WinterVisitor, Need: 0.12, AdultMort: 0.15, JuvMort: 0.45, Hardy: 1, Flock: true, Size: 4, Body: 0x8a8070, Wing: 0x7a7060, Belly: 0xb0a898, Beak: 0xe09050,
		Desc: "Comes down from the north each autumn in honking skeins to winter on the marshes and graze the wet meadows, and leaves again in spring to breed far away."},
	{Key: "swan", Name: "Mute swan", Plural: "mute swans", Family: "Swan", Food: [nBirdFood]float64{BFWater: 1},
		Water: 0.002, Nest: NestReeds, Clutch: [2]int{4, 7}, Incubate: 6, Fledge: 8, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.18, AdultMort: 0.1, JuvMort: 0.4, Hardy: 0.8, Size: 4, Body: 0xf4f4f0, Wing: 0xe8e8e4, Belly: 0xf8f8f4, Beak: 0xe07030,
		Desc: "Great and white on the slow water, the pair together for life on a huge nest mound in the reeds. The cob drives off anything that comes near the cygnets."},
	{Key: "gull", Name: "Black-headed gull", Plural: "black-headed gulls", Family: "Gull", Food: [nBirdFood]float64{BFWorms: 0.35, BFFish: 0.25, BFCarrion: 0.2, BFSeeds: 0.2},
		Water: 0.008, Meadow: 0.0005, Nest: NestReeds, Clutch: [2]int{2, 3}, Incubate: 4, Fledge: 5, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.03, AdultMort: 0.2, JuvMort: 0.55, Raider: 0.01, Hardy: 0.8, Flock: true, Size: 2, Body: 0xd8dce0, Wing: 0xa8b0b8, Belly: 0xf4f4f4, Beak: 0xb03030,
		Desc: "Nests in noisy colonies on the marshes and follows the plough inland for worms. Its dark hood is chocolate-brown, not black, and it loses it in winter."},
	{Key: "stork", Name: "White stork", Plural: "white storks", Family: "Stork", Food: [nBirdFood]float64{BFWorms: 0.4, BFMeat: 0.3, BFFish: 0.3},
		Prey: map[string]float64{"vole": 1}, Water: 0.0008, Meadow: 0.0002, Garden: 0.0008, Nest: NestEaves, Clutch: [2]int{3, 4}, Incubate: 5, Fledge: 7, Broods: 1,
		Breed: [4]bool{false, true, false, false}, Migrant: SummerVisitor, Need: 0.2, AdultMort: 0.15, JuvMort: 0.5, Hardy: 0.5, Size: 4, Body: 0xf4f4f0, Wing: 0x1e1e1e, Belly: 0xf4f4f0, Beak: 0xd04030,
		Desc: "Builds a cartwheel of sticks on a roof ridge or a chimney and comes back to the same one every spring, clattering its bill. Thought lucky on a house; gone south by autumn."},
	{Key: "crane", Name: "Common crane", Plural: "common cranes", Family: "Crane", Food: [nBirdFood]float64{BFSeeds: 0.5, BFWorms: 0.3, BFFlies: 0.2},
		Water: 0.0015, Meadow: 0.0001, Nest: NestReeds, Clutch: [2]int{2, 2}, Incubate: 6, Fledge: 8, Broods: 1, Breed: [4]bool{true, false, false, false},
		Need: 0.15, AdultMort: 0.1, JuvMort: 0.45, Hardy: 0.8, Flock: true, Size: 4, Body: 0x9a9ea4, Wing: 0x7a7e84, Belly: 0xa8acb0, Beak: 0x8a8a7a,
		Desc: "Tall and grey with a red crown, dancing in pairs on the fens in spring with a bugling you hear for miles. Shy of people; it needs wide wet country."},
}

func birdIdx(key string) int {
	for i, b := range Birds {
		if b.Key == key {
			return i
		}
	}
	return -1
}

// BirdStock: one kind in one part of the country.
type BirdStock struct {
	Adult float64 `json:"a,omitempty"` // grown birds here now
	Young float64 `json:"y,omitempty"` // this year's young
	Away  float64 `json:"w,omitempty"` // gone south (or north) for the season
	Cond  float64 `json:"c,omitempty"` // how well fed (1 is well)
	Brood *Brood  `json:"b,omitempty"` // this part's nests, counted (outside the valley)
}

func (s BirdStock) count() float64 { return s.Adult + s.Young }

// Brood: the nesting going on in a land outside the valley, as numbers.
type Brood struct {
	Eggs, Chicks float64
	Laid, Hatch  int
}

// Nest: a real nest in the valley.
type Nest struct {
	ID      int32   `json:"i"`
	Sp      uint8   `json:"s"`
	Region  uint8   `json:"r"`
	Site    uint8   `json:"t"`
	TX      int16   `json:"x"`
	TY      int16   `json:"y"`
	Obj     int     `json:"o,omitempty"` // the tree or box it's in
	Built   int32   `json:"b"`
	Laid    int32   `json:"l,omitempty"`
	Eggs    uint8   `json:"e,omitempty"`
	Viable  uint8   `json:"v,omitempty"` // of the eggs, how many will hatch
	Hatched int32   `json:"h,omitempty"`
	Chicks  uint8   `json:"k,omitempty"`
	Fledged uint8   `json:"f,omitempty"`
	Done    int32   `json:"d,omitempty"` // the day it ended: fledged, lost or abandoned
	Fate    string  `json:"z,omitempty"`
	Brood   uint8   `json:"n,omitempty"`
	Fed     float32 `json:"c,omitempty"`
}

func (n *Nest) active() bool { return n.Done == 0 }

// stage of a nest, in words
func (n *Nest) stageWords(day int) string {
	sp := Birds[n.Sp]
	switch {
	case n.Done != 0 && n.Fledged > 0:
		return fmt.Sprintf("empty: %d young flew from it", n.Fledged)
	case n.Done != 0:
		return "empty: " + n.Fate
	case n.Chicks > 0:
		return fmt.Sprintf("%d %s in it, %s", n.Chicks, plural(int(n.Chicks), "chick", "chicks"), map[bool]string{true: "nearly grown", false: "calling to be fed"}[day-int(n.Hatched) >= sp.Fledge-1])
	case n.Eggs > 0:
		return fmt.Sprintf("%d %s, being sat on", n.Eggs, plural(int(n.Eggs), "egg", "eggs"))
	}
	return "being built"
}

// --------------------------------------------------------------------------
// Food

// bird foods in a region: seeds, flies (their own), and the shares they
// take of the land's worms, the waters' fish, the voles and the carrion.
// How much seed and how many flies a tile of meadow, wood, water, garden or
// crag yields is worked out from the birds that live in each: the land
// grows about what its birds need in a fair year, more in a good autumn,
// less in a hard winter or a drought.
var birdFoodPerTile [5][2]float64 // habitat x (seeds, flies)

const birdFoodMargin = 14 // standing food over a day's eating, at the regrowth rates below

func init() {
	for _, b := range Birds {
		hab := [5]float64{b.Meadow, b.Forest, b.Water, b.Garden, b.Cliff}
		for h, d := range hab {
			birds := d * 2.6 // birds a tile holds
			birdFoodPerTile[h][0] += birds * b.Need * b.Food[BFSeeds] * birdFoodMargin
			birdFoodPerTile[h][1] += birds * b.Need * b.Food[BFFlies] * birdFoodMargin
		}
	}
}

func (rg *EcoRegion) birdFoodK(f int) float64 {
	t := [5]float64{rg.Meadow, rg.Forest, rg.Water, rg.Garden, rg.Cliff}
	k := 0.0
	for h := range t {
		k += t[h] * birdFoodPerTile[h][f]
	}
	return k
}

func (rg *EcoRegion) seedsK(s int, mast bool) float64 {
	f := [4]float64{0.9, 1.2, 1.5, 0.85}[s]
	if mast && s >= 2 {
		f *= 1.25
	}
	return rg.birdFoodK(0) * f
}

// mice: wood mice and shrews in the woods, hedges and barns, counted as
// the owls' and hawks' food (the voles of the open meadow are counted with
// the land animals)
func (rg *EcoRegion) miceK(s int, mast bool) float64 {
	k := rg.Forest*0.06 + rg.Garden*0.04 + rg.Meadow*0.015
	f := [4]float64{1, 1.2, 1.4, 0.7}[s]
	if mast && s >= 2 {
		f *= 1.3
	}
	return k * f
}

func (rg *EcoRegion) fliesK(s int) float64 {
	return rg.birdFoodK(1) * [4]float64{1, 1.4, 0.9, 0.05}[s]
}

// birdHabitat: the pairs a region's land will hold of a kind: as many as
// its land suits them, but no more than their territories leave room for
// (birdTerritory). In the valley, a kind's pairs are reckoned over the
// whole valley and shared out among its parts (allotBirds): a crow's or a
// buzzard's territory is bigger than any one part, and a part that holds
// three quarters of a pair of them holds one pair or none, not a fraction
// that dwindles away.
func (rg *EcoRegion) birdHabitat(b *BirdDef) float64 {
	if rg.Valley && rg.birdAllot != nil {
		if bi := birdIndex[b]; bi < len(rg.birdAllot) {
			return rg.birdAllot[bi]
		}
	}
	return rg.birdLand(b)
}

var birdIndex = map[*BirdDef]int{}

func init() {
	for i, b := range Birds {
		birdIndex[b] = i
	}
}

// allotBirds: each kind's pairs over the whole valley, shared among its
// parts by how well each suits them (the largest shares first), whole pairs
// to each.
func (ec *Eco) allotBirds() {
	var vr []*EcoRegion
	for _, rg := range ec.Regions {
		if rg.Valley {
			vr = append(vr, rg)
			if len(rg.birdAllot) != len(Birds) {
				rg.birdAllot = make([]float64, len(Birds))
			}
		}
	}
	for bi, b := range Birds {
		total := 0.0
		land := make([]float64, len(vr))
		for i, rg := range vr {
			land[i] = rg.birdLand(b)
			total += land[i]
		}
		pairs := int(math.Round(total))
		type share struct {
			i    int
			rest float64
		}
		var rests []share
		given := 0
		for i := range vr {
			exact := 0.0
			if total > 0 {
				exact = land[i] / total * float64(pairs)
			}
			whole := math.Floor(exact)
			vr[i].birdAllot[bi] = whole
			given += int(whole)
			rests = append(rests, share{i, exact - whole})
		}
		sort.Slice(rests, func(a, c int) bool {
			if rests[a].rest != rests[c].rest {
				return rests[a].rest > rests[c].rest
			}
			return rests[a].i < rests[c].i
		})
		for k := 0; given < pairs && k < len(rests); k++ {
			vr[rests[k].i].birdAllot[bi]++
			given++
		}
	}
}

// birdLand: the pairs a part's own land would hold of a kind, by its
// suitability and the kind's territory.
func (rg *EcoRegion) birdLand(b *BirdDef) float64 {
	t := birdTerritory(b)
	if !rg.Valley {
		t = 0 // the lands beyond are measured in their own, larger terms
	}
	c := func(d float64) float64 {
		if t <= 0 {
			return d
		}
		return math.Min(d, 1/t)
	}
	return rg.Meadow*c(b.Meadow) + rg.Forest*c(b.Forest) + rg.Water*c(b.Water) + rg.Garden*c(b.Garden) + rg.Cliff*c(b.Cliff)
}

// birdTerritory: the fewest tiles a pair of a kind holds as its own, by
// its size (FIXES §61-67). The land's suitability (BirdDef's habitat
// figures) says where a kind lives; its territory says how close together.
// They were once one and the same, and a cottage garden held a pair of
// sparrows to every fourteen tiles, the valley 3,500 birds, one to every
// three square paces. Small birds now hold a few hundred tiles a pair (a
// colony of sparrows or swallows, nesting together, half that), thrushes
// more, pigeons and jays more again, crows and magpies most of a part of
// the valley, and the great birds (herons, buzzards, ravens) the valley
// and beyond. What the land feeds is unchanged: birds are held by their
// territories, as real ones are, not starved down.
func birdTerritory(b *BirdDef) float64 {
	switch b.Size {
	case 0:
		if b.Flock {
			return 1600
		}
		return 1200
	case 1:
		return 2500
	case 2:
		return 3500
	case 3:
		return 3500
	}
	return 9000 // the great birds: a pair to most of the valley
}

// outer lands' crags, in tiles
var outerCliffs = map[string]float64{"the High Fells": 700, "the Pine Hills": 260, "the Eastern Hills": 180, "the Western Moor": 60, "the North Woods": 40}

// --------------------------------------------------------------------------
// Founding

// stockBirds: every land gets the birds it would hold after long years.
func (ec *Eco) stockBirds(seed uint64) {
	r := e.NewRand(seed*0x2545f4914f6cdd1d + 7717)
	ec.BirdRng = *e.NewRand(seed*0x9e3779b97f4a7c15 + 5003)
	for _, rg := range ec.Regions {
		if !rg.Valley {
			rg.Cliff = outerCliffs[rg.Name]
		}
		rg.Birds = make([]BirdStock, len(Birds))
		rg.Seeds = rg.seedsK(1, false)
		rg.Flies = rg.fliesK(1)
		rg.Mice = rg.miceK(1, false)
		for bi, b := range Birds {
			h := rg.birdHabitat(b)
			if h <= 0 {
				continue
			}
			n := h * 2 * r.FRange(0.7, 1.1)
			if b.Migrant == WinterVisitor {
				rg.Birds[bi] = BirdStock{Away: n, Cond: 1}
				continue
			}
			rg.Birds[bi] = BirdStock{Adult: n, Young: n * 0.4, Cond: 1}
		}
	}
	// the birds' own years before the story (their effect on the other
	// creatures is held back while they settle)
	clim := ec.Clim
	ec.Clim = EcoClimate{Summer: 1, Winter: 1}
	ec.birdPrerun = true
	for d := 0; d < 12*DaysPerYear; d++ {
		day := ec.Day - 12*DaysPerYear + d
		ec.birdsDay(day, ec.season(day))
	}
	ec.birdPrerun = false
	ec.Clim = clim
	ec.Nests = nil
}

// --------------------------------------------------------------------------
// The day

func (ec *Eco) birdsDay(day, s int) {
	if len(ec.Regions) == 0 || len(ec.Regions[0].Birds) != len(Birds) {
		return
	}
	ds := emod(day, DaysPerSeason)
	newYear := emod(day, DaysPerYear) == 0
	r := &ec.BirdRng
	for _, rg := range ec.Regions {
		// their food grows back
		step := func(v, k, rate float64) float64 {
			if v < k {
				return v + rate*(k-v)
			}
			return v - 0.1*(v-k)
		}
		rg.Seeds = step(rg.Seeds, rg.seedsK(s, ec.Clim.Mast), 0.12)
		rg.Flies = step(rg.Flies, rg.fliesK(s)*math.Min(1.2, ec.Clim.Summer), 0.2)
		rg.Mice = step(rg.Mice, rg.miceK(s, ec.Clim.Mast), 0.06)
		ec.birdsEat(rg, day, s)
	}
	for _, rg := range ec.Regions {
		for bi, b := range Birds {
			st := &rg.Birds[bi]
			ec.birdMigrate(rg, bi, b, st, s, ds)
			ec.birdBreed(rg, bi, b, st, day, s, ds)
			ec.birdDie(rg, b, st, s, r)
			if newYear {
				st.Adult += st.Young
				st.Young = 0
			}
		}
	}
	ec.nestsDay(day, s)
	ec.birdsMove()
	if ds == 0 {
		ec.birdsDisperse(s)
	}
	if !ec.birdPrerun {
		ec.checkBirdsGone(day)
	}
}

// eaten: what a region's birds get of each food today, against what they
// want, shared out kind by kind.
func (ec *Eco) birdsEat(rg *EcoRegion, day, s int) {
	var want [nBirdFood]float64
	demand := make([]float64, len(Birds))
	for bi, b := range Birds {
		st := &rg.Birds[bi]
		n := st.count() + ec.chicksIn(rg, bi)*0.6
		if n <= 0 {
			continue
		}
		cold := 1.0
		if s == 3 {
			cold = 1 + 0.3*(ec.Clim.Winter-1+0.5)*(1-b.Hardy)
		}
		demand[bi] = n * b.Need * cold
		for f := 0; f < nBirdFood; f++ {
			want[f] += demand[bi] * b.Food[f]
		}
	}
	// what each food can give today
	var avail [nBirdFood]float64
	avail[BFSeeds] = rg.Seeds * 0.3
	avail[BFFlies] = rg.Flies * 0.3
	avail[BFWorms] = rg.Bugs * 0.08                       // the hedgehogs' worms: the birds get a little of them
	avail[BFCarrion] = rg.Carrion*0.015 + rg.Pickings*0.6 // what's left at the wolves' kills; a carcass is the wolves' and foxes'
	avail[BFWater] = rg.Pond*0.05 + rg.Grass*0.03
	avail[BFFish] = ec.fishForBirds(rg)
	avail[BFMeat] = want[BFMeat] * 1.5 // hunted below, prey by prey
	if rg.Frozen {
		avail[BFFish] *= 0.15
		avail[BFWater] *= 0.3
	}
	var frac [nBirdFood]float64
	for f := 0; f < nBirdFood; f++ {
		if want[f] > 0 {
			frac[f] = math.Min(1, avail[f]/want[f])
		}
	}
	// hunters: what they actually catch, each by its own luck
	meatFrac := make([]float64, len(Birds))
	ec.birdsHunt(rg, demand, day, s, meatFrac)
	// take it out of the country
	if !ec.birdPrerun {
		rg.Bugs = math.Max(0, rg.Bugs-want[BFWorms]*frac[BFWorms])
		ate := want[BFCarrion] * frac[BFCarrion]
		fromKills := math.Min(ate, rg.Pickings*0.6)
		rg.Pickings -= fromKills
		rg.Carrion = math.Max(0, rg.Carrion-(ate-fromKills))
		rg.Pond = math.Max(0, rg.Pond-want[BFWater]*frac[BFWater]*0.7)
		rg.Grass = math.Max(0, rg.Grass-want[BFWater]*frac[BFWater]*0.3)
		ec.birdsFish(rg, want[BFFish]*frac[BFFish])
	}
	rg.Seeds = math.Max(0, rg.Seeds-want[BFSeeds]*frac[BFSeeds])
	rg.Flies = math.Max(0, rg.Flies-want[BFFlies]*frac[BFFlies])
	// each kind: fed by its diet, making up a shortfall where it can
	for bi, b := range Birds {
		st := &rg.Birds[bi]
		if demand[bi] <= 0 {
			continue
		}
		got := 0.0
		best := 0.0
		for f := 0; f < nBirdFood; f++ {
			fr := frac[f]
			if f == BFMeat {
				fr = meatFrac[bi]
			}
			got += b.Food[f] * fr
			if b.Food[f] > 0 {
				best = math.Max(best, fr)
			}
		}
		// a bird with more than one food turns to whichever is plentiful
		if best > got {
			got += (best - got) * 0.5
		}
		got = math.Min(1, got)
		if st.Cond == 0 {
			st.Cond = 1
		}
		st.Cond = st.Cond*0.8 + 0.2*math.Min(1.2, got)
	}
}

func boolF(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// fishForBirds: small fish within reach of a heron's bill or a
// kingfisher's dive, in meals (a young fish, or a beakful of fry).
func (ec *Eco) fishForBirds(rg *EcoRegion) float64 {
	if len(rg.Fish) != len(Fishes) || rg.Water <= 0 {
		return 0
	}
	n := 0.0
	for fi, f := range Fishes {
		if f.AvgOz <= 8 {
			n += rg.Fish[fi].Young*0.03 + rg.Fish[fi].Fry*0.002
		}
	}
	return n
}

// birdsFish: the fish they ate come out of the water.
func (ec *Eco) birdsFish(rg *EcoRegion, meals float64) {
	tot := ec.fishForBirds(rg)
	if meals <= 0 || tot <= 0 {
		return
	}
	f := math.Min(1, meals/tot)
	for fi, fd := range Fishes {
		if fd.AvgOz > 8 {
			continue
		}
		st := &rg.Fish[fi]
		st.Young -= st.Young * 0.03 * f
		st.Fry -= st.Fry * 0.002 * f
	}
}

// birdsHunt: the hawks, falcons, owls and eagles hunt: voles out of the
// meadow, mice, young rabbits, ducks, and other birds out of their stocks.
// Each takes its prey in proportion to its taste and what's about, and
// makes up a shortfall from whatever prey is plentiful. Returns the meat
// caught.
func (ec *Eco) birdsHunt(rg *EcoRegion, demand []float64, day, s int, meatFrac []float64) float64 {
	vi := spIdx("vole")
	type prey struct{ want, frac float64 }
	var ps = map[string]*prey{}
	for _, k := range []string{"vole", "mouse", "smallbird", "pigeon", "rabbit", "duck"} {
		ps[k] = &prey{}
	}
	for bi, b := range Birds {
		if b.Food[BFMeat] <= 0 || demand[bi] <= 0 {
			continue
		}
		need := demand[bi] * b.Food[BFMeat]
		for k, w := range b.Prey {
			ps[k].want += need * w / prefSum(b.Prey)
		}
	}
	if ps["vole"].want == 0 && ps["mouse"].want == 0 && ps["smallbird"].want == 0 && ps["pigeon"].want == 0 && ps["rabbit"].want == 0 && ps["duck"].want == 0 {
		return 0
	}
	avail := func(k string) float64 {
		switch k {
		case "vole":
			return rg.Agg[vi] * 0.015 // what the voles can spare
		case "mouse":
			return rg.Mice * 0.03
		case "smallbird", "pigeon":
			n := 0.0
			for oi, o := range Birds {
				if k == "smallbird" && o.Size <= 1 || k == "pigeon" && o.Size == 2 {
					n += rg.Birds[oi].count()
				}
			}
			meal := 0.5
			if k == "pigeon" {
				meal = 1.5
			}
			return n * 0.004 * meal
		case "rabbit", "duck":
			pi := spIdx(k)
			if pi < 0 {
				return 0
			}
			n := 0.0
			if ec.birdPrerun {
				n = rg.habitat(Species[pi]) * 0.2
			} else if len(ec.cen.in) > rg.ID {
				n = float64(len(ec.cen.in[rg.ID][pi]))
			}
			return n * 0.003 * 4 // (a rabbit is four meals; the hawks take the young and the slow)
		}
		return 0
	}
	for k, p := range ps {
		if p.want > 0 {
			p.frac = math.Min(1, avail(k)/p.want)
		}
	}
	// each hunter: what it gets, shifting to plentiful prey (as far as
	// the prey will stand it)
	extra := map[string]float64{}
	type hunt struct {
		need, fr, shift float64
		best            string
	}
	hs := make([]hunt, len(Birds))
	for bi, b := range Birds {
		if b.Food[BFMeat] <= 0 || demand[bi] <= 0 {
			continue
		}
		need := demand[bi] * b.Food[BFMeat]
		W := prefSum(b.Prey)
		fr, best, bestK := 0.0, 0.0, ""
		for _, pr := range birdPrefs(b.Prey) {
			f := ps[pr.key].frac
			fr += pr.w / W * f
			if f > best {
				best, bestK = f, pr.key
			}
		}
		shift := math.Max(0, (best-fr)*0.6)
		if shift > 0 && bestK != "" {
			extra[bestK] += need * shift
		}
		hs[bi] = hunt{need, fr, shift, bestK}
	}
	extraOK := map[string]float64{}
	for k, x := range extra {
		room := math.Max(0, avail(k)-ps[k].want*ps[k].frac)
		extraOK[k] = math.Min(1, room/x)
		extra[k] = x * extraOK[k]
	}
	got := 0.0
	for bi, h := range hs {
		if h.need <= 0 {
			continue
		}
		f := h.fr + h.shift*extraOK[h.best]
		got += h.need * f
		meatFrac[bi] = math.Min(1, f)
	}
	if ec.birdPrerun {
		return got
	}
	// take the prey out of the country
	take := func(k string) float64 { return ps[k].want*ps[k].frac + extra[k] }
	rg.Agg[vi] = math.Max(0, rg.Agg[vi]-take("vole"))
	rg.Mice = math.Max(0, rg.Mice-take("mouse"))
	for _, k := range []string{"smallbird", "pigeon"} {
		meal := 0.5
		if k == "pigeon" {
			meal = 1.5
		}
		n := take(k) / meal
		tot := 0.0
		for oi, o := range Birds {
			if k == "smallbird" && o.Size <= 1 || k == "pigeon" && o.Size == 2 {
				tot += rg.Birds[oi].count()
			}
		}
		if tot <= 0 {
			continue
		}
		for oi, o := range Birds {
			if k == "smallbird" && o.Size <= 1 || k == "pigeon" && o.Size == 2 {
				ost := &rg.Birds[oi]
				kk := n * ost.count() / tot
				fy := math.Min(ost.Young, kk*0.6)
				ost.Young -= fy
				ost.Adult = math.Max(0, ost.Adult-(kk-fy))
			}
		}
	}
	// a young rabbit or a duck now and then: real animals, really killed
	r := &ec.BirdRng
	for _, k := range []string{"rabbit", "duck"} {
		kills := take(k) / 4
		pi := spIdx(k)
		if pi < 0 || len(ec.cen.in) <= rg.ID {
			continue
		}
		for kills > 0 {
			if kills < 1 && !r.Chance(kills) {
				break
			}
			kills--
			var cands []*Animal
			for _, a := range ec.cen.in[rg.ID][pi] {
				if a.alive() && (k == "duck" || a.ageYears(day) < Species[pi].Maturity) {
					cands = append(cands, a)
				}
			}
			if len(cands) == 0 {
				break
			}
			a := cands[r.Intn(len(cands))]
			ec.kill(a, day, "killed by "+ec.hunterOf(rg, k))
			if ec.year != nil {
				ec.year.Hunted[pi]++
			}
		}
	}
	return got
}

// hunterOf: which bird took a rabbit or a duck here.
func (ec *Eco) hunterOf(rg *EcoRegion, k string) string {
	best, bw := "a hawk", 0.0
	for bi, b := range Birds {
		if w := b.Prey[k]; w > 0 && rg.Birds[bi].count() > 0 {
			if v := w * rg.Birds[bi].count(); v > bw {
				best, bw = aOrAn(strings.ToLower(b.Name)), v
			}
		}
	}
	return best
}

// birdPrefs: a hunting bird's prey in a fixed order (not only the land
// animals: mice and other birds too).
var birdPreyKeys = []string{"vole", "mouse", "rabbit", "duck", "smallbird", "pigeon"}

func birdPrefs(m map[string]float64) []prefW {
	var out []prefW
	for _, k := range birdPreyKeys {
		if w, ok := m[k]; ok {
			out = append(out, prefW{k, w})
		}
	}
	return out
}

func prefSum(m map[string]float64) float64 {
	// in a fixed order: summed in the map's own (random) order, the last
	// digit of the total differed from run to run, and so did the world
	t := 0.0
	for _, k := range birdPreyKeys {
		t += m[k]
	}
	var rest []string // (none today; every key is listed above)
	for k := range m {
		if !hasStr(birdPreyKeys, k) {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	for _, k := range rest {
		t += m[k]
	}
	if t == 0 {
		return 1
	}
	return t
}

// --------------------------------------------------------------------------
// Coming and going

func (ec *Eco) birdMigrate(rg *EcoRegion, bi int, b *BirdDef, st *BirdStock, s, ds int) {
	r := &ec.BirdRng
	if rg.Frozen && b.Food[BFFish]+b.Food[BFWater] >= 0.5 && st.count() > 0 {
		// the water's iced over: off to open water
		if to := ec.towardOpenWater(rg); to >= 0 && to != rg.ID && len(ec.Regions[to].Birds) == len(Birds) {
			ns := &ec.Regions[to].Birds[bi]
			ns.Adult += st.Adult
			ns.Young += st.Young
			st.Adult, st.Young = 0, 0
			return
		}
	}
	switch b.Migrant {
	case SummerVisitor:
		if s == 2 && ds == 4 && st.count() > 0 {
			st.Away += st.count()
			st.Adult, st.Young = 0, 0
			ec.endNests(rg.ID, bi, "left for the south")
		}
		if s == 0 && ds == 3 && st.Away > 0 {
			// the long way there and back: not all come home
			surv := 1 - b.AdultMort*0.6
			back := st.Away * r.FRange(surv-0.06, surv+0.04)
			st.Adult += ec.wholeBirds(back)
			st.Away = 0
		}
	case WinterVisitor:
		if s == 2 && ds == 6 && st.Away > 0 {
			// back from the breeding grounds, with this year's young
			adults := st.Away * r.FRange(0.8, 0.9)
			young := adults * r.FRange(0.25, 0.55)
			st.Adult += ec.wholeBirds(adults)
			st.Young += ec.wholeBirds(young)
			st.Away = 0
		}
		if s == 0 && ds == 2 && st.count() > 0 {
			st.Away += st.count()
			st.Adult, st.Young = 0, 0
		}
	}
}

// wholeBirds: what's left of a small number is whole birds, by chance: a
// half bird is a bird or none, so a kind can die out.
func (ec *Eco) wholeBirds(x float64) float64 {
	if x >= 20 || x <= 0 {
		return math.Max(0, x)
	}
	n := math.Floor(x)
	if ec.BirdRng.Chance(x - n) {
		n++
	}
	return n
}

// birdDie: a day's deaths: age, accident, cold and hunger.
func (ec *Eco) birdDie(rg *EcoRegion, b *BirdDef, st *BirdStock, s int, r *e.Rand) {
	if st.count() <= 0 {
		return
	}
	adult := b.AdultMort / DaysPerYear
	young := b.JuvMort / DaysPerYear
	if s == 3 {
		chill := 0.012 * math.Max(0, ec.Clim.Winter-0.6) * (1 - b.Hardy) * (1 - b.Hardy)
		adult += chill
		young += chill * 1.5
		if rg.Frozen && (b.Food[BFFish] > 0.5) {
			adult += 0.006 // the water's iced over and there's nowhere open
			young += 0.01
		}
	}
	if st.Cond < 0.6 {
		h := (0.6 - st.Cond) * 0.12
		if b.Food[BFMeat] >= 0.5 {
			h *= fastK[b.Size] // a hawk goes days between kills
		}
		adult += h
		young += h * 1.5
	}
	st.Adult = ec.wholeBirds(st.Adult * (1 - math.Min(0.9, adult)))
	st.Young = ec.wholeBirds(st.Young * (1 - math.Min(0.9, young)))
}

// birdsMove: crowded young birds spread to the next lands, and lands
// with room draw them in.
func (ec *Eco) birdsMove() {
	for _, rg := range ec.Regions {
		for bi, b := range Birds {
			st := &rg.Birds[bi]
			cap := rg.birdHabitat(b) * 2.6
			over := st.count() - cap
			if over <= 0.5 || len(rg.Near) == 0 {
				continue
			}
			// the young move first, to the neighbour with the most room
			best, room := -1, 0.0
			for _, ni := range rg.Near {
				nr := ec.Regions[ni]
				if len(nr.Birds) != len(Birds) {
					continue
				}
				rm := nr.birdHabitat(b)*2.6 - nr.Birds[bi].count()
				if rm > room {
					best, room = ni, rm
				}
			}
			if best < 0 {
				continue
			}
			mv := math.Min(over*0.25, room)
			nb := &ec.Regions[best].Birds[bi]
			fy := math.Min(st.Young, mv)
			st.Young -= fy
			st.Adult -= mv - fy
			nb.Young += fy
			nb.Adult += mv - fy
		}
	}
}

// flightRange: the lands a bird can reach in a season's wandering: the
// neighbours and theirs.
func (ec *Eco) flightRange(rg *EcoRegion) []int {
	seen := map[int]bool{rg.ID: true}
	var out []int
	for _, a := range rg.Near {
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	for _, a := range rg.Near {
		for _, b := range ec.Regions[a].Near {
			if !seen[b] {
				seen[b] = true
				out = append(out, b)
			}
		}
	}
	sort.Ints(out)
	return out
}

// birdsDisperse, at the turn of each season. In autumn, a land within a
// season's flight that has lost every bird of a kind it could hold is
// found again by a few of that kind's young from the land nearby with the
// most of them (if it has young to spare), so that a land whose birds died
// out isn't empty for ever while its neighbours thrive. And before each
// breeding season, a lone grown bird with no mate where it is flies to
// the nearest land where others of its kind are. Nothing is added: every
// bird that arrives somewhere left somewhere else.
func (ec *Eco) birdsDisperse(s int) {
	for bi, b := range Birds {
		if s == 2 && b.Migrant != WinterVisitor {
			for _, rg := range ec.Regions {
				st := &rg.Birds[bi]
				if len(rg.Birds) != len(Birds) || st.count() >= 0.5 || rg.birdHabitat(b) < 1 {
					continue
				}
				best, most := -1, 0.0
				for _, d := range ec.flightRange(rg) {
					nr := ec.Regions[d]
					if len(nr.Birds) != len(Birds) {
						continue
					}
					if y := nr.Birds[bi].Young; y >= 2 && y > most {
						best, most = d, y
					}
				}
				if best < 0 {
					continue
				}
				mv := math.Max(1, math.Min(4, math.Floor(most*0.25)))
				ec.Regions[best].Birds[bi].Young -= mv
				st.Young += mv
			}
		}
		if b.Breed[s] {
			for _, rg := range ec.Regions {
				st := &rg.Birds[bi]
				if st.Adult <= 0 || st.Adult >= 1.5 || st.Young >= 1 {
					continue // (a pair, or none, or the young of the year for company)
				}
				best, most := -1, 0.0
				for _, d := range ec.flightRange(rg) {
					nr := ec.Regions[d]
					if len(nr.Birds) != len(Birds) || nr.birdHabitat(b) <= 0 {
						continue
					}
					if c := nr.Birds[bi].Adult; c >= 1 && c > most {
						best, most = d, c
					}
				}
				if best >= 0 {
					ec.Regions[best].Birds[bi].Adult += st.Adult
					st.Adult = 0
				}
			}
		}
	}
}

// --------------------------------------------------------------------------
// Breeding

// pairs: how many pairs can hold a territory and breed here.
func (st *BirdStock) pairs(b *BirdDef, rg *EcoRegion) float64 {
	return math.Min(st.Adult/2, rg.birdHabitat(b))
}

// fastK: how quickly hunger kills a hunter, by size: a kestrel's lean day
// is an eagle's lean week.
var fastK = [5]float64{1, 0.8, 0.6, 0.45, 0.35}

func (ec *Eco) birdBreed(rg *EcoRegion, bi int, b *BirdDef, st *BirdStock, day, s, ds int) {
	if b.Migrant == WinterVisitor || !b.Breed[s] && st.Brood == nil {
		return // (a brood under way carries on into the next season)
	}
	r := &ec.BirdRng
	if rg.Valley && !ec.birdPrerun && ec.nestSites != nil {
		if !b.Breed[s] {
			return
		}
		// in the valley: real nests, laid at the start of the season and,
		// for second broods, halfway through the summer
		if ds == 1 || (b.Broods > 1 && ds == 6 && s == 1) {
			ec.buildNests(rg, bi, b, st, day)
		}
		return
	}
	// outside the valley: the nesting as numbers
	br := st.Brood
	if b.Breed[s] && (ds == 1 || (b.Broods > 1 && ds == 6 && s == 1)) && br == nil {
		pairs := st.pairs(b, rg)
		if pairs < 0.5 {
			return
		}
		clutch := float64(b.Clutch[0]+b.Clutch[1]) / 2 * (0.7 + 0.3*math.Min(1, st.Cond))
		st.Brood = &Brood{Eggs: pairs * clutch * 0.85, Laid: day, Hatch: day + b.Incubate}
		return
	}
	if br == nil {
		return
	}
	pred := ec.raidPressure(rg, b)
	if br.Eggs > 0 {
		br.Eggs *= 1 - pred
		if day >= br.Hatch {
			br.Chicks, br.Eggs = br.Eggs, 0
		}
		return
	}
	// chicks: fed from what the parents can find
	br.Chicks *= 1 - pred*0.5 - math.Max(0, 0.8-st.Cond)*0.15
	if day >= br.Hatch+b.Fledge {
		st.Young += ec.wholeBirds(br.Chicks)
		st.Brood = nil
	}
	_ = r
}

// raidPressure: the daily chance a nest of this kind is robbed here.
func (ec *Eco) raidPressure(rg *EcoRegion, b *BirdDef) float64 {
	raiders := 0.0
	for oi, o := range Birds {
		if o.Raider > 0 && o != b {
			raiders += rg.Birds[oi].count() * o.Raider
		}
	}
	area := math.Max(50, rg.Meadow+rg.Forest+rg.Garden)
	p := raiders / area * 2
	switch b.Nest {
	case NestCavity, NestBox, NestBank, NestCliff:
		p *= 0.25 // hard to get into
	case NestGround:
		// foxes find ground nests
		if fi := spIdx("fox"); fi >= 0 && len(ec.cen.in) > rg.ID {
			p += float64(len(ec.cen.in[rg.ID][fi])) / area * 4
		}
	case NestEaves:
		p *= 0.5
	}
	return math.Min(0.12, p)
}

// chicksIn: chicks in a region's nests, to be fed.
func (ec *Eco) chicksIn(rg *EcoRegion, bi int) float64 {
	st := rg.Birds[bi]
	n := 0.0
	if st.Brood != nil {
		n += st.Brood.Chicks
	}
	if rg.Valley {
		for _, ns := range ec.Nests {
			if ns.active() && int(ns.Region) == rg.ID && int(ns.Sp) == bi {
				n += float64(ns.Chicks)
			}
		}
	}
	return n
}

func (ec *Eco) endNests(region, bi int, why string) {
	for _, n := range ec.Nests {
		if n.active() && int(n.Region) == region && int(n.Sp) == bi {
			n.Done, n.Fate = int32(ec.Day), why
		}
	}
}

// --------------------------------------------------------------------------
// Keeping count

// BirdCount: grown birds and young, here now (not counting those away).
func (ec *Eco) BirdCount(bi int, valleyOnly bool) int {
	n := 0.0
	for _, rg := range ec.Regions {
		if len(rg.Birds) != len(Birds) || valleyOnly && !rg.Valley {
			continue
		}
		n += rg.Birds[bi].count()
	}
	return int(math.Round(n))
}

// birdAlive: any of a kind left, here or away.
func (ec *Eco) birdAlive(bi int) bool {
	for _, rg := range ec.Regions {
		if len(rg.Birds) == len(Birds) && (rg.Birds[bi].count()+rg.Birds[bi].Away >= 0.5 || rg.Birds[bi].Brood != nil && rg.Birds[bi].Brood.Eggs+rg.Birds[bi].Brood.Chicks >= 0.5) {
			return true
		}
	}
	for _, n := range ec.Nests {
		if n.active() && int(n.Sp) == bi && n.Eggs+n.Chicks > 0 {
			return true
		}
	}
	return false
}

func (ec *Eco) checkBirdsGone(day int) {
	for bi, b := range Birds {
		k := "bird:" + b.Key
		if _, ok := ec.Extinct[k]; ok {
			continue
		}
		if !ec.birdAlive(bi) {
			ec.Extinct[k] = day
			ec.note(fmt.Sprintf("Day %d: the last of the %s is gone. There are none anywhere now.", ec.dayNo(day), b.Plural))
		}
	}
}

// BirdStatus: how a kind stands, for the bestiary.
func (ec *Eco) BirdStatus(bi int) string {
	if _, ok := ec.Extinct["bird:"+Birds[bi].Key]; ok {
		return "Extinct"
	}
	all := ec.BirdCount(bi, false)
	away := 0.0
	for _, rg := range ec.Regions {
		if len(rg.Birds) == len(Birds) {
			away += rg.Birds[bi].Away
		}
	}
	switch {
	case all == 0 && away > 0:
		return "Away for the season"
	case all+int(away) < 30:
		return "Very rare"
	case all+int(away) < 120:
		return "Uncommon"
	}
	return "Common"
}

// BirdLine: a kind's numbers, for SIN.
func (ec *Eco) BirdLine(bi int) string {
	away := 0.0
	nests := 0
	for _, rg := range ec.Regions {
		if len(rg.Birds) == len(Birds) {
			away += rg.Birds[bi].Away
		}
	}
	for _, n := range ec.Nests {
		if n.active() && int(n.Sp) == bi {
			nests++
		}
	}
	return fmt.Sprintf("%-26s %5d (%d in the valley, %d away, %d nests in the valley)  %s", Birds[bi].Name, ec.BirdCount(bi, false), ec.BirdCount(bi, true), int(away), nests, ec.BirdStatus(bi))
}

var _ = sort.Ints
