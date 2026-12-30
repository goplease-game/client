package crawler

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// The timeline of the report has a stop for each level and each place to rest: up
	// to stopWidth wide, and less if they are many, so that all are not wider than
	// wayWidth. At both ends is the party, sideWidth wide.
	stopWidth = 52
	wayWidth  = 770
	mostStops = 40 // of a longer way only the end shows
	sideWidth = 62
	stopFace  = 24 // the portrait of a hero by a stop, if there is room
	sideFace  = 28 // and of one at an end
	faceGap   = 2
	faceRow   = 2 // how many portraits go side by side
	faceRows  = 2 // and how many rows of them there are at most by a stop
	// Over the line are the curves of what is measured, up to chartHeight high, and
	// chartGap over the marks of the stops.
	chartHeight = 40
	chartGap    = 4
	curveWidth  = 2
	curveDot    = 3 // the radius of a point of a curve
	stopDot     = 5 // the radius of the mark of a stop
	lineWidth   = 2
	stopText    = 13
	restRoom    = 34 // how wide a stop is to have "Rest" under it
	lineBelow   = 24 // how far the line is from the bottom of the numbers under it
	fellAlpha   = 0.45
)

// The colors of the timeline.
var (
	wayColor   = ui.RGBFromHex("e3e9ef")
	aheadColor = color.NRGBA{R: 255, G: 255, B: 255, A: 60}
	hurtColor  = foeBg
	timeColor  = ui.RGBFromHex("9fdcff")
)

// measure is something shown along the way as a curve.
type measure struct {
	name string
	clr  color.Color
	of   func(t *dungeon.Tally) int
	// rests is whether there is any of it at a place to rest.
	rests bool
}

// measures are the curves, from the one drawn first.
var measures = [...]measure{
	{"Time exploring", timeColor, func(t *dungeon.Tally) int { return int(t.Exploring.Seconds()) }, true},
	{"Enemies slain", hurtColor, (*dungeon.Tally).SlainAll, false},
	{"Gold income", tipTitleColor, (*dungeon.Tally).Income, true},
}

// scale is the most there is of each measure at one stop: a curve as high as can be.
type scale [len(measures)]int

// fate is what becomes of a hero on the way.
type fate int

const (
	fateJoined fate = iota // came along
	fateStayed             // stayed behind for another
	fateFell
	fateEnded // was there when the adventure ended short of the way out
	fateMore  // no hero: there are more than there is room for
)

// turn is what became of a hero, and on which level.
type turn struct {
	Hero

	fate  fate
	depth int
}

// tell keeps for the report what has become of h on this level.
func (s *Screen) tell(h Hero, f fate) {
	s.turns = append(s.turns, turn{Hero: h, fate: f, depth: s.run.Depth()})
}

// allTurns returns what became of the heroes, the end of the adventure counted.
func (s *Screen) allTurns() []turn {
	turns := append([]turn(nil), s.turns...)
	if s.run.Won() {
		return turns
	}
	for i, h := range s.heroes {
		f := fateEnded
		if s.run.Lost() && s.run.Stats(i).HP <= 0 {
			f = fateFell
		}
		turns = append(turns, turn{Hero: h, fate: f, depth: s.run.Depth()})
	}

	return turns
}

// stop is a place on the timeline: a level, or a place to rest.
type stop struct {
	depth int
	rest  bool
	leg   *dungeon.Leg // nil if the party has not been there
	// reached is set for a stop the party has come to or gone past, and last for
	// where it is.
	reached, last bool
	above, below  []turn // the heroes shown over the line, and under it
}

// stops lists all there is on the way through a dungeon of that many levels, and how
// the party went along it.
func stops(levels int, legs []dungeon.Leg, turns []turn) []stop {
	var all []stop
	for depth := 1; depth <= levels; depth++ {
		all = append(all, stop{depth: depth})
		if dungeon.HasRest(depth, levels) {
			all = append(all, stop{depth: depth, rest: true})
		}
	}
	last := -1
	for i := range all {
		for j := range legs {
			if legs[j].Depth == all[i].depth && legs[j].Rest == all[i].rest {
				all[i].leg, last = &legs[j], i
			}
		}
	}
	for i := range all {
		st := &all[i]
		st.reached, st.last = i <= last, i == last
		for _, t := range turns {
			switch {
			case t.fate == fateEnded:
				if st.last {
					st.above = append(st.above, t)
				}
			case t.depth != st.depth || st.rest:
			case t.fate == fateFell:
				st.above = append(st.above, t)
			case t.fate == fateJoined:
				st.below = append(st.below, t)
			}
		}
	}

	return all
}

// timeline shows the way of the party through the dungeon, level by level: what it
// did there, who joined it and who fell.
func (r *Record) timeline() *widget.Container {
	if r.Endless { // one more level always lies ahead
		return r.timelineOf(r.Depth + 1)
	}

	return r.timelineOf(r.Levels)
}

// timelineOf is the timeline of a dungeon of that many levels.
func (r *Record) timelineOf(levels int) *widget.Container {
	turns := make([]turn, 0, len(r.Turns))
	for _, t := range r.Turns {
		turns = append(turns, turn{Hero: t.hero(), fate: t.Fate, depth: t.Depth})
	}
	all := stops(levels, r.Legs, turns)
	all = all[max(0, len(all)-mostStops):]

	var most scale
	for _, st := range all {
		for i, m := range measures {
			if st.leg != nil {
				most[i] = max(most[i], m.of(&st.leg.Tally))
			}
		}
	}
	at := place{width: min(stopWidth, wayWidth/len(all))}
	at.face = min(stopFace, at.width-faceGap)
	curves := chartOf(all, most, at.width)
	above, below := 0, 0
	for i, st := range all {
		above = max(above, at.top(&curves, i)+at.facesHigh(len(st.above)))
		below = max(below, at.facesHigh(len(st.below)))
	}
	side := facesHigh(dungeon.PartySize, faceRow, sideFace) / 2 //nolint:mnd
	at.line = max(above+stopDot+chartGap+curveDot, side)
	at.high = at.line + max(lineBelow+below, side)

	path := row(0, timelineSide(r.Party, "Set out", at))
	for i, st := range all {
		path.AddChild(st.build(turns, &curves, i, at))
	}
	var out []Face
	if r.Won {
		out = r.Heroes
	}
	path.AddChild(timelineSide(out, "Made it out", at))

	return path
}

// timelineKey tells what the marks of the timeline are.
func timelineKey() *widget.Container {
	const size = 10
	key := row(2 * gearGap) //nolint:mnd
	add := func(name string, draw func(img *ebiten.Image)) {
		img := ebiten.NewImage(size, size)
		draw(img)
		key.AddChild(row(5, //nolint:mnd
			center(widget.NewGraphic(widget.GraphicOpts.Image(img))),
			center(label(name, reportSmall, gearMutedColor)),
		))
	}
	for _, m := range measures {
		add(m.name, func(img *ebiten.Image) {
			vector.FillRect(img, 0, (size-curveWidth)/2, size, curveWidth, m.clr, false)
			vector.FillCircle(img, size/2, size/2, curveDot, m.clr, true)
		})
	}
	add("Level cleared", func(img *ebiten.Image) {
		vector.FillCircle(img, size/2, size/2, size/2, wayColor, true)
		vector.FillCircle(img, size/2, size/2, size/2-1, heroBg, true)
	})

	return key
}

// place is how the stops of a timeline are laid out: how wide each is, how high all
// of it is, where the line is from the top, and the size of a portrait.
type place struct{ width, high, line, face int }

// top is how high the curves get over stop i.
func (at place) top(c *chart, i int) int {
	return c.top(float64(i*at.width), float64((i+1)*at.width))
}

// inRow is how many portraits go side by side at a stop.
func (at place) inRow() int { return max(1, min(faceRow, at.width/(at.face+faceGap))) }

// facesHigh is how high the portraits of n heroes at a stop are together.
func (at place) facesHigh(n int) int {
	return facesHigh(min(n, faceRows*at.inRow()), at.inRow(), at.face)
}

// facesHigh is how high n portraits of size pixels are, inRow in a row.
func facesHigh(n, inRow, size int) int { return (n + inRow - 1) / inRow * (size + faceGap) }

// drawFaces draws the portraits of heroes, inRow in a row, the middle of the first
// row's top at (x, y), those who fell faint.
func drawFaces(img *ebiten.Image, heroes []turn, x, y, inRow, size int) {
	for i, h := range heroes {
		if h.fate == fateMore {
			continue
		}
		n := min(inRow, len(heroes)-i/inRow*inRow)
		left := x - (n*(size+faceGap)-faceGap)/2 + i%inRow*(size+faceGap) //nolint:mnd
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(left), float64(y+i/inRow*(size+faceGap)))
		if h.fate == fateFell {
			op.ColorScale.ScaleAlpha(fellAlpha)
		}
		img.DrawImage(facePicture(h.Portrait, size), op)
	}
}

// drawFaces draws the heroes of a stop with the top at y. If there is no room for
// all, the last place tells how many more there are.
func (at place) drawFaces(img *ebiten.Image, heroes []turn, y int) {
	inRow, room := at.inRow(), faceRows*at.inRow()
	if len(heroes) <= room {
		drawFaces(img, heroes, at.width/2, y, inRow, at.face) //nolint:mnd
		return
	}
	shown := room - 1
	drawFaces(img, append(slices.Clone(heroes[:shown]), turn{fate: fateMore}), at.width/2, y, inRow, at.face) //nolint:mnd
	face := ui.TextFace(stopText)
	op := &text.DrawOptions{}
	op.GeoM.Translate(
		float64(at.width+(inRow-1)*(at.face+faceGap))/2,              //nolint:mnd
		float64(y+(faceRows-1)*(at.face+faceGap))+float64(at.face)/2) //nolint:mnd
	op.PrimaryAlign, op.SecondaryAlign = text.AlignCenter, text.AlignCenter
	op.ColorScale.ScaleWithColor(gearLabelColor)
	text.Draw(img, "+"+strconv.Itoa(len(heroes)-shown), face, op)
}

// facePicture is a hero's portrait on a disc, size pixels wide.
func facePicture(portrait string, size int) *ebiten.Image {
	const inset = 2
	face := ebiten.NewImage(size, size)
	r := float32(size) / 2 //nolint:mnd
	vector.FillCircle(face, r, r, r, heroBg, true)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(inset, inset)
	face.DrawImage(ui.PortraitImage(portrait, size-2*inset), op)

	return face
}

// timelineSide is an end of the timeline: heroes, by its line, and who they are
// under the cursor.
func timelineSide(heroes []Face, title string, at place) *widget.Graphic {
	img := ebiten.NewImage(sideWidth, at.high)
	if len(heroes) == 0 {
		return widget.NewGraphic(widget.GraphicOpts.Image(img))
	}
	faces := make([]turn, len(heroes))
	card := cardBox()
	card.AddChild(label(title, reportText, tipTitleColor), tipLine())
	for i, h := range heroes {
		faces[i] = turn{Hero: h.hero(), fate: fateJoined}
		card.AddChild(label(h.Name, reportText, tipTextColor))
	}
	drawFaces(img, faces, sideWidth/2, at.line-facesHigh(len(heroes), faceRow, sideFace)/2, faceRow, sideFace) //nolint:mnd

	return widget.NewGraphic(
		widget.GraphicOpts.Image(img),
		widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.ToolTip(belowToolTip(card))),
	)
}

// build makes stop i of the way: its mark on the line and the curves over it, under the
// cursor a card.
func (st *stop) build(turns []turn, curves *chart, i int, at place) *widget.Container {
	img := ebiten.NewImage(at.width, at.high)
	st.draw(img, curves, i, at)

	var opts []widget.WidgetOpt
	if st.reached {
		opts = append(opts, widget.WidgetOpts.ToolTip(belowToolTip(st.card(turns))))
	}
	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(append(opts, widget.WidgetOpts.MinSize(at.width, at.high))...),
	)
	name, clr := strconv.Itoa(st.depth), gearLabelColor
	if st.rest {
		name = ""
		if at.width >= restRoom {
			name = "Rest"
		}
	}
	if st.leg == nil {
		clr = gearMutedColor
	}
	number := label(name, stopText, clr)
	number.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionCenter,
		VerticalPosition:   widget.AnchorLayoutPositionStart,
		Padding:            &widget.Insets{Top: at.line + stopDot + 1},
	}
	c.AddChild(widget.NewGraphic(widget.GraphicOpts.Image(img)), number)

	return c
}

// heights are how high over the line each measure of the stop is, most being as high as can be.
// ok is false for those with nothing to tell there.
func (st *stop) heights(most scale) (high [len(measures)]float64, ok [len(measures)]bool) {
	if st.leg == nil {
		return high, ok
	}
	for i, m := range measures {
		ok[i] = !st.rest || m.rests
		if n := m.of(&st.leg.Tally); n > 0 {
			high[i] = float64(n*chartHeight) / float64(most[i])
		}
	}

	return high, ok
}

// point is a point of a curve: how far it is from the left end of the way, and how high.
type point struct{ x, y float64 }

// chart is the curve of each measure along the way. One with nothing to tell at a stop goes
// straight past it.
type chart [len(measures)][]point

// chartOf returns the curves over all stops, each width wide.
func chartOf(all []stop, most scale, width int) chart {
	var c chart
	for n := range all {
		high, ok := all[n].heights(most)
		for i := range c {
			if ok[i] {
				c[i] = append(c[i], point{(float64(n) + 0.5) * float64(width), high[i]}) //nolint:mnd // the middle
			}
		}
	}

	return c
}

// top is how high the curves get from x0 to x1.
func (c *chart) top(x0, x1 float64) int {
	most := 0.0
	for _, curve := range c {
		for i, p := range curve {
			if p.x >= x0 && p.x <= x1 {
				most = max(most, p.y)
			}
			if i == 0 {
				continue
			}
			from := curve[i-1]
			for _, x := range [2]float64{x0, x1} {
				if x > from.x && x < p.x {
					most = max(most, from.y+(p.y-from.y)*(x-from.x)/(p.x-from.x))
				}
			}
		}
	}

	return int(math.Ceil(most))
}

// draw draws the part of the curves over img, the left of which is x0 along the way, from the
// height of base up.
func (c *chart) draw(img *ebiten.Image, x0, base float64) {
	for i, curve := range c {
		var p vector.Path
		for n, at := range curve {
			x, y := float32(at.x-x0), float32(base-at.y)
			if n == 0 {
				p.MoveTo(x, y)
			} else {
				p.LineTo(x, y)
			}
		}
		var opts vector.DrawPathOptions
		opts.AntiAlias = true
		opts.ColorScale.ScaleWithColor(measures[i].clr)
		vector.StrokePath(img, &p, &vector.StrokeOptions{Width: curveWidth, LineJoin: vector.LineJoinRound}, &opts)
		for _, at := range curve {
			vector.FillCircle(img, float32(at.x-x0), float32(base-at.y), curveDot, measures[i].clr, true)
		}
	}
}

// draw puts on img all of the stop but its number.
func (st *stop) draw(img *ebiten.Image, curves *chart, i int, at place) {
	mid, y := float32(at.width)/2, float32(at.line) //nolint:mnd
	left, right := color.Color(aheadColor), color.Color(aheadColor)
	if st.reached {
		left = wayColor
	}
	if st.reached && !st.last || st.last && !st.rest && st.leg.Tally.Passed > 0 {
		right = wayColor
	}
	vector.FillRect(img, 0, y-lineWidth/2, mid, lineWidth, left, false)
	vector.FillRect(img, mid, y-lineWidth/2, mid, lineWidth, right, false)

	curves.draw(img, float64(i*at.width), float64(at.line-stopDot-chartGap))

	switch {
	case !st.reached:
		vector.FillCircle(img, mid, y, stopDot/2, gearMutedColor, true)
	case st.leg == nil: // gone past
		vector.FillCircle(img, mid, y, stopDot/2, wayColor, true)
	default:
		vector.FillCircle(img, mid, y, stopDot, wayColor, true)
		switch {
		case st.rest:
		case st.leg.Tally.Cleared > 0:
			vector.FillCircle(img, mid, y, stopDot-1, heroBg, true)
		default:
			vector.FillCircle(img, mid, y, stopDot-2, tipBgColor, true)
		}
	}

	at.drawFaces(img, st.above, at.line-stopDot-chartGap-curveDot-at.top(curves, i)-at.facesHigh(len(st.above)))
	at.drawFaces(img, st.below, at.line+lineBelow)
}

// card tells what the party did at the stop.
func (st *stop) card(turns []turn) *widget.Container {
	card := cardBox()
	wide := widget.TextOpts.MaxWidth(reportColumn)
	if st.leg == nil {
		name := "Level " + strconv.Itoa(st.depth)
		if st.rest {
			name = "A place to rest"
		}
		card.AddChild(
			label(name, reportText, tipTitleColor),
			label("Never seen: a shortcut led past it.", reportSmall, tipTextColor, wide),
		)

		return card
	}
	name := st.leg.Name
	if !st.rest {
		name = "Level " + strconv.Itoa(st.depth) + ": " + name
	}
	card.AddChild(label(name, reportText, tipTitleColor, wide), tipLine())
	for _, r := range st.rows() {
		card.AddChild(r.build())
	}
	for _, t := range turns {
		if t.depth != st.depth || st.rest {
			continue
		}
		switch t.fate {
		case fateJoined:
			card.AddChild(label(t.Name+" joined the party", reportText, heroBg, wide))
		case fateStayed:
			card.AddChild(label(t.Name+" stayed here", reportText, tipMutedColor, wide))
		case fateFell:
			card.AddChild(label(t.Name+" fell here", reportText, hurtColor, wide))
		case fateEnded, fateMore:
		}
	}

	return card
}

// rows are the numbers of the stop's card. Those of what did not happen there are
// left out.
func (st *stop) rows() []reportRow {
	t := st.leg.Tally
	rows := []reportRow{{name: "Time exploring", value: playTime(t.Exploring)}}
	if fought := t.Time - t.Exploring; fought > 0 {
		rows = append(rows, reportRow{name: "Time in battle", value: playTime(fought)})
	}
	add := func(name string, n int) {
		if n > 0 {
			rows = append(rows, count(name, n))
		}
	}
	if !st.rest {
		rows = append(rows, countOf("Enemies slain", t.SlainAll(), t.Foes))
	}
	add("Damage dealt", t.Dealt)
	add("Damage taken", t.Taken)
	if t.Chests > 0 {
		rows = append(rows, countOf("Chests opened", t.ChestsOpened, t.Chests))
	}
	add("Locked doors opened", t.DoorsOpened)
	if t.Hideouts > 0 {
		found := reportRow{name: "Secret room", value: "Missed"}
		if t.HideoutsFound > 0 {
			found.value, found.full = "Found", true
		}
		rows = append(rows, found)
	}
	add("Gold found", t.CoinsFound)
	add("Gold from sales", t.CoinsEarned)
	add("Gold spent", t.CoinsSpent)
	add("Gold won by gambling", t.Winnings)
	add("Gold lost by gambling", -t.Winnings)

	return rows
}

// belowToolTip shows card under the widget it is for.
func belowToolTip(card *widget.Container) *widget.ToolTip {
	return widget.NewToolTip(
		widget.ToolTipOpts.Content(ui.Shadowed(card)),
		widget.ToolTipOpts.Position(widget.TOOLTIP_POS_WIDGET),
		widget.ToolTipOpts.Offset(image.Point{Y: 3}), //nolint:mnd
		widget.ToolTipOpts.AnchorOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
		widget.ToolTipOpts.AnchorOriginVertical(widget.TOOLTIP_ANCHOR_END),
		widget.ToolTipOpts.ContentOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
		widget.ToolTipOpts.ContentOriginVertical(widget.TOOLTIP_ANCHOR_START),
	)
}
