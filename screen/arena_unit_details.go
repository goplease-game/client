package screen

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability/status"
)

const (
	arenaStatIconSize = 18
	arenaStatIconGap  = 5
	arenaStatGap      = 16 // between one stat and the next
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

	about := column(8, arenaUnitStatsRow(u)) //nolint:mnd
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

// unitStat is one of a unit's numbers, shown after its icon.
type unitStat struct {
	icon  string // the image the info panel shows for it
	value string
}

// arenaUnitStats lists the unit's current stats: HP, shield if it has
// any, ATK and MP.
func arenaUnitStats(u *ds.Unit) []unitStat {
	stats := []unitStat{{"heart.png", fmt.Sprintf("%d/%d", u.CurrentHP, u.BaseHP)}}
	if u.CurrentShield > 0 {
		stats = append(stats, unitStat{"shield.png", strconv.Itoa(u.CurrentShield)})
	}

	return append(stats,
		unitStat{"hit.png", strconv.Itoa(u.CurrentAtk)},
		unitStat{"walk.png", fmt.Sprintf("%d/%d", u.CurrentMP, u.BaseMP)},
	)
}

// arenaUnitStatsRow shows the unit's stats in one line, each an icon and
// its number.
func arenaUnitStatsRow(u *ds.Unit) *widget.Container {
	line := row(arenaStatGap)
	for _, st := range arenaUnitStats(u) {
		line.AddChild(row(arenaStatIconGap,
			centered(widget.NewGraphic(widget.GraphicOpts.Image(asset.Image(st.icon, arenaStatIconSize)))),
			centered(rosterText(st.value, 16, leaderboardTextColor)), //nolint:mnd
		))
	}

	return line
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
