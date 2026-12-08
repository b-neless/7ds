package game

import "fmt"

// A young child's clothes are chosen for them (BIRTH §30). Each birthday
// until they're ten, a parent makes or finds them something new to wear,
// in a colour of their own people's cloth (the dyes their place has); the
// child is seen in it from then on, and remembers it. From ten, a child
// chooses for themselves, as anyone does (the tailor, the dyer).

// newClothesFor: a birthday's new clothes, for a child under ten.
func (w *World) newClothesFor(p *Actor, age int) {
	if p == nil || p.P == nil || age <= 0 || age >= 10 {
		return
	}
	pars := w.playerParents()
	if len(pars) == 0 {
		return
	}
	par := pars[age%len(pars)]
	k := ""
	if lp := w.familyPlace(p); lp != nil && lp.Facts != nil {
		k = lp.Facts.S.Kingdom
	}
	dyes := w.cultureOf(k).Dress
	if len(dyes) == 0 {
		dyes = ClothColors
	}
	col := dyes[int(hash01(fmt.Sprintf("newclothes:%d:%d", p.ID, age))*float64(len(dyes)))%len(dyes)]
	if col == p.P.Look.C1 {
		col = dyes[(int(hash01(fmt.Sprintf("newclothes2:%d:%d", p.ID, age))*float64(len(dyes)))+1)%len(dyes)]
	}
	p.P.Look.C1 = col
	w.refreshBabyLook(p)
	what := "a new smock"
	if age >= 4 {
		what = "a new tunic"
	}
	w.Toast(fmt.Sprintf("%s has made you %s for your birthday.", firstName(par.Name), what), 0xffe0a0)
	w.rememberChildhood(p, par.ID, "was given "+what+" for my birthday, made by")
}
