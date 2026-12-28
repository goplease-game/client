package crawler

import (
	"strings"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestBetterLineIsAlwaysTheSame(t *testing.T) {
	h := &Hero{Unit: party.Unit{Name: "Fletch"}}
	sk := &dungeon.Skill{Name: "Bottomless Vial", Icon: "heart.png"} // the longest name there is
	for level := 2; level <= dungeon.MaxSkillLevel; level++ {
		want := "Fletch is now better at Bottomless Vial"
		if level == dungeon.MaxSkillLevel {
			want = "Fletch has mastered Bottomless Vial"
		}
		n := lootNote{parts: betterParts(h, sk, level)}
		got := said(n)
		if _, w := n.shown(); got != want || w > 700 {
			t.Errorf("at level %d: %q, %v pixels wide, want %q", level, got, w, want)
		}
	}
}

// said returns the words of n.
func said(n lootNote) string {
	var str strings.Builder
	parts, _ := n.shown()
	for _, p := range parts {
		str.WriteString(p.text)
	}

	return str.String()
}

func TestOnlyMasteryIsGold(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
		func() int64 { return 1 })
	s.TellBetter(0, Better{dungeon.SkillStab, 3})
	s.TellBetter(0, Better{dungeon.SkillStab, dungeon.MaxSkillLevel})
	s.TellBetter(1, Better{dungeon.SkillStab, 3}) // there is no such hero
	if len(s.loot) != 2 || s.loot[0].gold || !s.loot[1].gold {
		t.Fatalf("the player is told %+v", s.loot)
	}
	s.updateLoot(1)
	s.drawLoot(ebiten.NewImage(1000, 750), lootArea(1000, 750))
}
