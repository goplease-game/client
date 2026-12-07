package screen

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability/status"
)

// openArenaUnitDetails shows unit u of a match like the roster shows a
// hero, with the unit's current numbers: HP, shield, ATK and MP as they are
// now, its statuses and how long each ability still waits.
func openArenaUnitDetails(u *ds.Unit, gameUI *ebitenui.UI, screenW, screenH int, onClose func()) *modal {
	lines := make([]widget.PreferredSizeLocateableWidget, 0, len(u.Abilities))
	for _, id := range u.Abilities {
		lines = append(lines, abilityLine(u.CurrentAtk, id, nil, u.Cooldowns[id]))
	}

	return openDetails(u.Name, arenaUnitSummary(u), lines, gameUI, screenW, screenH, onClose)
}

// arenaUnitSummary is the portrait beside the unit's current stats, its
// statuses and its description.
func arenaUnitSummary(u *ds.Unit) *widget.Container {
	textW := heroDetailsWidth - heroDetailsPortrait - rosterRowGap

	about := column(8, rosterText(arenaUnitStats(u), 16, leaderboardTextColor)) //nolint:mnd
	if s := arenaUnitStatuses(u); s != "" {
		about.AddChild(rosterText(s, 14, leaderboardTextColor, widget.TextOpts.MaxWidth(float64(textW)))) //nolint:mnd
	}
	if u.Description != "" {
		about.AddChild(rosterText(u.Description, 14, leaderboardMutedColor, widget.TextOpts.MaxWidth(float64(textW)))) //nolint:mnd
	}

	return row(rosterRowGap,
		widget.NewGraphic(widget.GraphicOpts.Image(ui.PortraitImage(u.Portrait, heroDetailsPortrait))),
		about,
	)
}

// arenaUnitStats lists the unit's current stats in one line.
func arenaUnitStats(u *ds.Unit) string {
	parts := []string{fmt.Sprintf("HP %d/%d", u.CurrentHP, u.BaseHP)}
	if u.CurrentShield > 0 {
		parts = append(parts, fmt.Sprintf("Shield %d", u.CurrentShield))
	}
	parts = append(parts,
		fmt.Sprintf("ATK %d", u.CurrentAtk),
		fmt.Sprintf("MP %d/%d", u.CurrentMP, u.BaseMP),
	)

	return strings.Join(parts, " · ")
}

// arenaUnitStatuses names the statuses on the unit, sorted, or "" if it has
// none.
func arenaUnitStatuses(u *ds.Unit) string {
	names := make([]string, 0, len(u.Statuses))
	for t := range u.Statuses {
		if st := status.ByType(t); st != nil && st.Name != "" {
			names = append(names, st.Name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	slices.Sort(names)

	return "Statuses: " + strings.Join(names, ", ")
}
