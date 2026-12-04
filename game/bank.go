package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Oswin keeps the village strongbox. Gold left with him is safe when you're
// knocked out (you lose a tenth of what you carry), earns a little every ten
// days, and he'll lend to people he trusts, at a price. A debt left unpaid
// sours him and, in the end, goes to the Wardens.

const (
	bankInterest = 0.01 // per ten days on deposits
	loanInterest = 0.10 // once, on the loan
	loanAmount   = 100
	loanDays     = 20
)

func (w *World) banker() *Actor {
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleMerchant && a != w.Caravan && !a.NPC.Dead && !a.Removed {
			return a
		}
	}
	return nil
}

func (w *World) Deposit(amount int) string {
	p := w.Player
	amount = min(amount, p.Coins)
	if amount <= 0 {
		return "You've nothing to deposit."
	}
	p.Coins -= amount
	p.P.Bank += amount
	return fmt.Sprintf("Deposited %d gold. Balance: %d.", amount, p.P.Bank)
}

func (w *World) Withdraw(amount int) string {
	p := w.Player
	amount = min(amount, p.P.Bank)
	if amount <= 0 {
		return "There's nothing in your account."
	}
	p.P.Bank -= amount
	p.Coins += amount
	return fmt.Sprintf("Withdrew %d gold. Balance: %d.", amount, p.P.Bank)
}

func (w *World) Borrow(banker *Actor) string {
	p := w.Player
	if p.P.Loan > 0 {
		return "Pay back what you owe first."
	}
	r := banker.NPC.R(p.ID)
	if r.Trust < 15 && r.Aff < 30 {
		return "Lend to you? I hardly know you. Earn my trust first."
	}
	if w.Crime.Stars() >= 1 {
		return "Not to someone the Wardens are looking for."
	}
	p.Coins += loanAmount
	p.P.Loan = int(math.Round(loanAmount * (1 + loanInterest)))
	p.P.LoanDue = w.dayIndex() + loanDays
	return fmt.Sprintf("A hundred gold. You'll owe me %d, due in %d days. Don't make me come looking.", p.P.Loan, loanDays)
}

func (w *World) Repay() string {
	p := w.Player
	if p.P.Loan <= 0 {
		return "You owe me nothing."
	}
	pay := min(p.Coins, p.P.Loan)
	if pay <= 0 {
		return "Come back when you have coin."
	}
	p.Coins -= pay
	p.P.Loan -= pay
	if p.P.Loan == 0 {
		if b := w.banker(); b != nil {
			b.NPC.R(p.ID).Trust = math.Min(100, b.NPC.R(p.ID).Trust+15)
		}
		return "Paid in full. A pleasure doing business."
	}
	return fmt.Sprintf("Paid %d. You still owe %d.", pay, p.P.Loan)
}

// bankDay: interest on savings, and debts falling due.
func (w *World) bankDay() {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	d := w.dayIndex()
	if d%10 == 0 && p.P.Bank > 0 {
		p.P.Bank += int(math.Max(1, math.Floor(float64(p.P.Bank)*bankInterest)))
	}
	if p.P.Loan > 0 && d > p.P.LoanDue {
		b := w.banker()
		if b != nil {
			b.NPC.R(p.ID).Aff -= 3
			b.NPC.R(p.ID).Trust = math.Max(0, b.NPC.R(p.ID).Trust-5)
		}
		if d == p.P.LoanDue+1 {
			w.Toast("Your loan from Oswin is overdue.", 0xffb080)
		}
		if d > p.P.LoanDue+10 {
			// the debt goes to the Wardens
			w.Crime.Bounty += p.P.Loan
			w.Crime.Level = math.Max(w.Crime.Level, 1)
			w.ChronicleKind(HCrime, 2, p.Name+" defaulted on a debt to "+b.Name+"; the Wardens will collect.", p.ID)
			w.Toast("Oswin has handed your debt to the Wardens.", 0xff8080)
			p.P.Loan = 0
		}
	}
}

// BankMenu: deposit, withdraw, borrow, repay.
type BankMenu struct {
	Banker *Actor
	l      list
	msg    string
}

func (m *BankMenu) Name() string { return "bank" }

func (m *BankMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	opts := []string{"Deposit 10", "Deposit 50", "Deposit everything", "Withdraw 10", "Withdraw 50", "Withdraw everything"}
	if p.P.Loan > 0 {
		opts = append(opts, fmt.Sprintf("Repay loan (%d owed)", p.P.Loan))
	} else {
		opts = append(opts, fmt.Sprintf("Borrow %d", loanAmount))
	}
	opts = append(opts, "Done")
	m.l.items, m.l.off = opts, nil
	m.l.x, m.l.y, m.l.w, m.l.rowH = 200, 110, 240, 14
	c := m.l.update(g)
	switch c {
	case -2, len(opts) - 1:
		return true
	case 0:
		m.msg = w.Deposit(10)
	case 1:
		m.msg = w.Deposit(50)
	case 2:
		m.msg = w.Deposit(p.Coins)
	case 3:
		m.msg = w.Withdraw(10)
	case 4:
		m.msg = w.Withdraw(50)
	case 5:
		m.msg = w.Withdraw(p.P.Bank)
	case 6:
		if p.P.Loan > 0 {
			m.msg = w.Repay()
		} else {
			m.msg = w.Borrow(m.Banker)
		}
	}
	if c >= 0 {
		w.Sound("coin", p)
	}
	return false
}

func (m *BankMenu) Draw(g *Game, fb *Img) {
	p := g.W.Player
	panel(fb, 180, 60, 280, 240)
	header(fb, 196, 66, "Oswin's strongbox")
	fb.Text(200, 88, fmt.Sprintf("Carrying %d gold   In the box %d gold", p.Coins, p.P.Bank), uiInk2, 1)
	m.l.draw(fb, uiInk)
	y := 236
	for _, l := range e.Wrap(m.msg, 250) {
		fb.Text(200, y, l, uiSel, 1)
		y += 10
	}
	fb.Text(200, 280, "1% every ten days. Safe if you're knocked out.", uiInk2, 1)
}
