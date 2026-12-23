package crawler

import (
	"fmt"
	"slices"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
)

// stayText is the size of the stats of those who may stay behind.
const stayText = 14

// strangerReasons are what a hero met in the dungeon may say of how they came to
// be there.
var strangerReasons = []string{
	"I came down for the treasure. So far I have found the dungeon.",
	"My party said they would be right back. That was three days ago.",
	"The map said there was a tavern here. I should not have bought it from a goblin.",
	"I followed a rat that looked like it knew the way out. It did not.",
	"I made a bet that I could spend a night here. Nobody told me how to tell when it is over.",
	"I fell through the floor. It was somebody's kitchen up there.",
	"I am hiding. From whom? How many of them did you see on the way?",
	"They told me the exit was behind the next door. There were many next doors.",
	"Someone stole my boots, and I tracked them down here. These are not even my size.",
	"I read the sign \"Do not enter\". I thought it was meant for the others.",
	"I wanted some peace and quiet. It was quiet until you came.",
	"I was sent to find the last hero who was sent here. Is that you?",
	"I took the stairs down, and then I could not remember which stairs.",
	"My horoscope said I would meet interesting people in a dark place.",
	"I only came in to get out of the rain.",
}

// backReasons are what one who stayed behind may say when the party comes back.
var backReasons = []string{
	"You are back. I have counted every stone in here. Twice.",
	"I guarded this spot with my life. Nothing came.",
	"I was just about to start talking to the walls.",
	"So the new one did not work out?",
	"I knew you would miss me.",
	"I was not asleep. I was guarding with my eyes closed.",
}

// crowdLines are what the party is told when one more is too many.
var crowdLines = []string{
	"Four is a party, five is a crowd. Who stays here?",
	"There is only room for four. Who stays here?",
	"One of you will have to stay here. Do not look at me.",
}

// changedMind are what the party may say to leave everything as it was.
var changedMind = []string{
	"Never mind",
	"We changed our mind",
	"Nobody stays behind",
}

// inviteLines are what the party may say to have the hero join, and waitLines to
// have them stay where they are. What a hero alone says instead is in alone.
var (
	inviteLines = []string{
		"Join us",
		"Come with us, there is safety in numbers",
		"We could use another pair of hands",
		"Grab your things, we are leaving",
		"Stay close and try not to die",
		"Come along, we know the way. Almost",
	}
	waitLines = []string{
		"Wait here",
		"Stay here, we will be back",
		"Not now. Do not go anywhere",
		"Hold this spot for us",
		"Let us look around first",
		"Guard this room. It is very important",
	}
)

// meet opens the talk with the hero met on this level: they join the party or
// wait where they are. To join a full party, one of it has to stay instead. As long as they wait their story stays the same.
func (s *Screen) meet() {
	if len(s.strangers) == 0 {
		return
	}
	h := s.strangers[0]
	if s.reasons[h.Name] == "" {
		s.reasons[h.Name] = oneOf(strangerReasons)
		if h.back != nil {
			s.reasons[h.Name] = oneOf(backReasons)
		}
	}
	join := func() {
		s.resume()
		s.takeAlong()
	}
	if s.run.Heroes() >= dungeon.PartySize {
		join = s.askWhoStays
	}
	s.openTalk(h.Name, ui.PortraitPath(h.Portrait, 1), s.reasons[h.Name], gearLine(), column(gearGap,
		primaryOption(asset.IconUserPlus, s.inPerson(oneOf(inviteLines)), join),
		talkOption(nil, s.inPerson(oneOf(waitLines)), s.resume),
	))
}

// askWhoStays asks which of the party is to stay here for the hero met to come
// along. The one the player set out with is not among them.
func (s *Screen) askWhoStays() {
	h := s.strangers[0]
	faces := row(3 * gearGap) //nolint:mnd
	for i, c := range s.heroCards() {
		if s.heroes[i].own {
			continue
		}
		face := ui.PortraitImage(c.portrait, talkPortrait)
		faces.AddChild(column(gearGap/2, //nolint:mnd
			center(thingButton(face, talkPortrait+2*talkPad, eimage.NewNineSliceColor(gearSlotColor), //nolint:mnd
				eimage.NewNineSliceColor(gearSlotHover), func() {
					s.resume()
					s.swap(i)
				}, nil)),
			center(label(shortened(c.name, talkText, talkPortrait+4*talkPad), talkText, tipTitleColor)), //nolint:mnd
			center(label(fmt.Sprintf("HP %d/%d", c.hp, c.maxHP), stayText, gearLabelColor)),
			center(label(fmt.Sprintf("ATK %d  MP %d", c.atk, c.mp), stayText, gearLabelColor)),
		))
	}
	end := s.newParting(farewell{declined: changedMind})
	end.say(end.declined, s.meet)

	s.openTalk(h.Name, ui.PortraitPath(h.Portrait, 1), oneOf(crowdLines), gearLine(), center(faces),
		center(label("They keep what they wear.", stayText, gearMutedColor)), end.box)
}

// joining returns how the hero met on this level joins the party.
func (s *Screen) joining() func() (hero int, ok bool) {
	h := s.strangers[0]
	if h.back != nil {
		return func() (int, bool) { return s.run.Rejoin(h.back) }
	}

	return func() (int, bool) {
		return s.run.Join(h.Weapon, dungeon.Stats{HP: h.HP, MaxHP: h.HP, ATK: h.ATK, MP: h.MP})
	}
}

// takeAlong has the hero met on this level join the party.
func (s *Screen) takeAlong() {
	if len(s.strangers) == 0 {
		return
	}
	if _, ok := s.joining()(); !ok {
		return
	}
	h := s.strangers[0]
	s.strangers = s.strangers[1:]
	s.heroes = append(s.heroes, h)
	s.tell(h, fateJoined)
	s.joined(h)
}

// swap has the hero met on this level join the party in place of hero i, who
// stays here and may be talked to in turn.
func (s *Screen) swap(i int) {
	if len(s.strangers) == 0 || i >= len(s.heroes) {
		return
	}
	left, ok := s.run.Swap(i, s.joining())
	if !ok {
		return
	}
	h, stays := s.strangers[0], s.heroes[i]
	stays.back = left
	s.strangers[0] = stays
	s.heroes = append(slices.Delete(s.heroes, i, i+1), h)
	delete(s.reasons, stays.Name)
	s.tell(stays, fateStayed)
	s.tell(h, fateJoined)

	s.joined(h)
	s.addLoot(ui.PortraitImage(stays.Portrait, lootIcon), stays.Name+" stays here", nil)
}

// joined tells that h has joined the party.
func (s *Screen) joined(h Hero) {
	s.hoverPath = nil
	sfx.Play("unit_placed.ogg")
	s.addLoot(ui.PortraitImage(h.Portrait, lootIcon), h.Name+" joins the party", nil)
}
