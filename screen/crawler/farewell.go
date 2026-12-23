package crawler

import (
	"math/rand/v2"

	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
)

// farewell is what the party may say on ending a talk: declined if nothing
// came of it, served if they got what they came for. What a hero alone
// says instead is in alone.
type farewell struct {
	declined, served []string
}

// farewells are said to those in the vaults. The gambler is not here: to him
// it depends on who has won, see leaveGambler.
var farewells = map[dungeon.Keeper]farewell{
	dungeon.KeeperMerchant: {
		declined: []string{
			"Just looking",
			"We've seen better in a goblin's pocket",
			"Too rich for our blood",
			"We'll think about it",
		},
		served: []string{
			"A pleasure doing business",
			"Keep the change",
			"Don't spend it all at once",
			"We were never here",
		},
	},
	dungeon.KeeperSmith: {
		declined: []string{
			"It's sharp enough",
			"We like it the way it is",
			"We'll come back with something to hit",
			"Too loud in here",
		},
		served: []string{
			"Nice hammering",
			"Now that's what I call sharp",
			"The goblins will hate it",
			"Fine work, thank you",
		},
	},
	dungeon.KeeperTeacher: {
		declined: []string{
			"We'll learn the hard way",
			"Enlightenment can wait",
			"We need to think about it",
			"Too deep for us",
		},
		served: []string{
			"Thank you, master",
			"I feel wiser already",
			"Kinda enlightened now, too",
			"We'll meditate on that",
		},
	},
	dungeon.KeeperHealer: {
		declined: []string{
			"We'll handle it ourselves",
			"It's just a scratch",
			"We'll walk it off",
			"Pain builds character",
			"We'll ask for a second opinion",
		},
		served: []string{
			"Thanks for being around",
			"We owe you one",
			"What would we do without you",
			"Good as new, thank you",
			"You're a lifesaver",
		},
	},
}

// whispererFarewell is said to the one who sells secrets.
var whispererFarewell = farewell{
	declined: []string{
		"We'll find out ourselves",
		"We don't pay for rumors",
		"Some things are better left unknown",
	},
	served: []string{
		"This talk never happened",
		"Your secret is safe with us",
		"Good to know",
	},
}

// parting is the end of a talk's window: a narrow button in the middle that
// ends the talk, with what the party says on it, and sometimes another under it.
type parting struct {
	s   *Screen
	box *widget.Container
	// declined and served are picked once for a talk, so that the button
	// does not change under the cursor for no reason.
	declined, served string
}

func (s *Screen) newParting(f farewell) *parting {
	p := &parting{s: s, box: column(0), declined: s.inPerson(oneOf(f.declined)), served: s.inPerson(oneOf(f.served))}
	ui.StretchWidget(p.box.GetWidget())
	p.show(false)

	return p
}

// show has the party say that they were served, or that they were not.
func (p *parting) show(served bool) {
	str := p.declined
	if served {
		str = p.served
	}
	p.say(str, p.s.resume)
}

// say puts str on the button, a click on it running onClick.
func (p *parting) say(str string, onClick func()) {
	p.box.RemoveChildren()
	p.also(str, onClick)
}

// also adds one more button under those there are, with str on it.
func (p *parting) also(str string, onClick func()) {
	p.box.AddChild(
		// A little lower than what is above it.
		widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(0, gearGap))),
		center(ui.FlatButton(str, talkText, func(_ *widget.ButtonClickedEventArgs) { onClick() })),
	)
}

// oneOf returns one of lines at random; none of none.
func oneOf(lines []string) string {
	if len(lines) == 0 {
		return ""
	}

	return lines[rand.IntN(len(lines))] //nolint:gosec // a line to say, not a secret
}
