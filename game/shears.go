package game

// Sheep shears (WORLD §152). Your own sheep can be shorn when they're in
// their fleece, with a pair of iron shears from the anvil (Gil shears his
// flock with his own). Each gives her fleece, two from a heavy-fleeced
// ewe, and she grows it back by the autumn as Gil's do.

func init() {
	Items[IShears] = &ItemDef{Name: "Sheep shears", Cat: CatTool, Price: 14, Desc: "Two iron blades on a sprung bow. Shear your own sheep with them, when they're in their fleece."}
	finishItems(IShears)
	Recipes = append(Recipes, Recipe{IShears, 1, StAnvil, map[ItemID]int{IIronIngot: 1}, 2})
}

// ShearOwn: shearing a sheep of yours.
func (w *World) ShearOwn(p, s *Actor) string {
	pt := s.Pet
	if pt == nil || pt.Kind != PetSheep || pt.Owner != p.ID {
		return ""
	}
	if pt.Shorn {
		return pt.PetName + "'s fleece hasn't grown back yet."
	}
	if p.Inv.Count(IShears) == 0 {
		return "You'll need shears for that. The smith can make a pair, or you can at the anvil."
	}
	s.HasGoal, s.Moving = false, false
	s.FaceToward(p.X, p.Y)
	p.PlayAnim(AnFarm, HNone, 2)
	w.shear(s)
	n := fleeceOf(pt)
	p.Inv.Add(IFleece, n)
	if n > 1 {
		return "You shear " + pt.PetName + " close and clean: a heavy fleece, enough for two."
	}
	return "You shear " + pt.PetName + ". She shakes herself and trots off, light as a lamb."
}
