package crawler

import (
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
)

// audience is what the one at the end of the dungeon says before the battle: greeting, then the
// list of those the king has sent, then why they are on it.
type audience struct {
	greeting, why string
}

var audiences = map[dungeon.FoeID]audience{
	dungeon.BossCinder: {
		"Visitors! Wait, I have a paper for this. I bought it for the seal. Look how it shines.",
		"It says that the king has borrowed, and that he pays in adventurers. I would have preferred gold. " +
			"You thought it was your own idea to come? They all do. That is not on the paper, I noticed it myself.",
	},
	dungeon.BossCount: {
		"Good evening. Stand still, please. I count everybody twice.",
		"The king's interest, almost on time. " +
			"You all think it was your own idea to come. I count that, too. I shall count you once more when you are lying down.",
	},
	dungeon.BossMorsel: {
		"Come in, dears, come in! Let me see who the king has sent me for supper.",
		"There is a debt behind it, a very old one. I never read that far. I only read the names, as one reads a menu. " +
			"And you all think it was your own idea to come! It keeps the meat tender.",
	},
	dungeon.BossNobody: {
		"Do not mind me, I am nobody important. I only keep the paper. Let me see who is on it.",
		"The king has borrowed, and you are what he pays with. Please do not read the small print. Everybody who does gets upset. " +
			"You thought it was your own idea to come, did you not? Somebody should have told you.",
	},
	dungeon.BossKing: {
		"You are late. I am late, too, but I have an excuse. My grandson was to send you on Tuesday.",
		"I borrowed the gold. Then I died, and bought my own debt. Now the boy pays me, in adventurers. The best deal I ever made. " +
			"And they always think it was their own idea to come! I taught him that.",
	},
}

// deepAudiences are what those below the last level say: the party has come by itself, and one
// note has burned already.
var deepAudiences = map[dungeon.FoeID]audience{
	dungeon.BossCinder: {
		"You are not on my paper! Nobody comes to me without a paper.",
		"The king has signed a whole stack of them. I took the one with the biggest seal.",
	},
	dungeon.BossCount: {
		"Good evening. You are not on my list. I have checked it twice.",
		"One of the king's notes has burned, I hear. There are more. I count mine every night.",
	},
	dungeon.BossMorsel: {
		"Guests, and nobody told me! Sit down, dears, you must be starving. I know I am.",
		"The king signs whatever is put before him. There is a note for every table down here.",
	},
	dungeon.BossNobody: {
		"Nobody has sent you. Those who come by themselves always want something.",
		"There are more notes where that one came from. I only keep this one. Please do not ask about the others.",
	},
	dungeon.BossKing: {
		"Down here already? In my day adventurers stopped at the way out.",
		"I borrowed more than once. A king has expenses. Now I buy my notes back, one at a time.",
	},
}

// deepAnswers are what the party may say to that.
var deepAnswers = []string{
	"One more for the fire",
	"We are burning them all",
	"We only wanted to stay a little",
}

// listed is what the list says of the built-in heroes, by name. Mist is not on it, nor is a
// hero of the player's own: they have come by themselves.
var listed = map[string]string{
	"Bas":    "Bas, Candle Row. Paid.",
	"Grit":   "Grit, Hogback. Paid.",
	"Fletch": "Fletch, King's Garden. Paid.",
	"Silver": "Silver, Saltyharb. Paid.",
	"July":   "July, Millbrook. Paid.",
}

// answers are what the party may say to that.
var answers = []string{
	"We are nobody's payment",
	"Cross us off the list",
	"We would like a refund",
	"This debt ends here",
}

// onList returns what the list says of h.
func onList(h *Hero) string {
	if line, ok := listed[h.Name]; ok {
		return line
	}

	return "And " + h.Name + " is... extra? How generous."
}

// meetPack begins the battle with the pack the party faces; a boss has something to say
// first, but only once.
func (s *Screen) meetPack() {
	p, _ := s.run.Facing()
	boss, ok := p.Boss()
	if !ok || s.heardBoss {
		s.fight()
		return
	}
	s.heardBoss = true

	end := s.newParting(farewell{})
	talk := func(said audience, answers []string, more ...widget.PreferredSizeLocateableWidget) {
		end.say(s.inPerson(oneOf(answers)), s.resume)
		why := label(said.why, talkText, gearLabelColor, widget.TextOpts.MaxWidth(talkWidth))
		s.openTalk(boss.Name(), ui.PortraitPath(boss.Portrait(), 1), said.greeting, end, append(more, why)...)
		s.afterTalk = s.fight // however it is closed
	}
	if s.run.Endless() {
		talk(deepAudiences[boss.Foe], deepAnswers)
		return
	}

	list := column(gearGap)
	for _, paid := range []bool{true, false} { // the extra ones are found out last
		for i := range s.heroes {
			if _, ok := listed[s.heroes[i].Name]; ok == paid {
				list.AddChild(label(onList(&s.heroes[i]), talkText, tipTitleColor))
			}
		}
	}
	talk(audiences[boss.Foe], answers, list, gearLine())
}

// shutOut tells that the exit does not open yet.
func (s *Screen) shutOut() {
	s.hoverPath = nil
	way := "The way out"
	if s.run.Endless() {
		way = "The way down"
	}
	s.addLoot(asset.Image(shutOutPic, lootIcon), way+" is shut. Somebody here keeps it so",
		func() { sfx.Play("select_error.ogg") })
}

// opened tells that the exit has opened, with the one who kept it shut beaten.
func (s *Screen) opened() {
	pic, str := wayOutPic, "The king's note burns to ash. The way out is open"
	if s.run.Endless() {
		pic, str = gatePic, "Another of the king's notes burns to ash. The way down is open"
	}
	s.addLoot(asset.Image(pic, lootIcon), str,
		func() { sfx.Play("shield_attack.ogg") })
}
