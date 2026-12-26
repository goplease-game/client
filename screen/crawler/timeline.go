package crawler

import (
	"image"
	"image/color"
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
	sideWidth = 62
	stopFace  = 24 // the portrait of a hero by a stop, if there is room
	sideFace  = 28 // and of one at an end
	faceGap   = 2
	faceRow   = 2 // how many portraits go side by side
	faceRows  = 2 // and how many rows of them there are at most by a stop
	// Over the line are the bars of what is measured, up to barHeight high and
	// barWidth wide.
	barHeight = 40
	barWidth  = 11
	barGap    = 1
	stopDot   = 5 // the radius of the mark of a stop
	lineWidth = 2
	stopText  = 13
	restRoom  = 34 // how wide a stop is to have "Rest" under it
	lineBelow = 24 // how far the line is from the bottom of the numbers under it
	fellAlpha = 0.45
)

// The colors of the timeline.
var (
	wayColor   = ui.RGBFromHex("e3e9ef")
	aheadColor = color.NRGBA{R: 255, G: 255, B: 255, A: 60}
	hurtColor  = foeBg
	timeColor  = ui.RGBFromHex("9fdcff")
)

// measure is something shown at every stop as a bar.
type measure struct {
	name string
	clr  color.Color
	of   func(t *dungeon.Tally) int
}

// measures are the bars of a stop, from the left.
var measures = [...]measure{
	{"Time exploring", timeColor, func(t *dungeon.Tally) int { return int(t.Exploring.Seconds()) }},
	{"Enemies slain", hurtColor, (*dungeon.Tally).SlainAll},
	{"Gold income", tipTitleColor, (*dungeon.Tally).Income},
}

// scale is the most there is of each measure at one stop: a bar as high as can be.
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
func (s *Screen) timeline() *widget.Container { return s.timelineOf(dungeon.MaxDepth) }

// timelineOf is the timeline of a dungeon of that many levels.
func (s *Screen) timelineOf(levels int) *widget.Container {
	turns := s.allTurns()
	all := stops(levels, s.run.Legs(), turns)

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
	above, below := 0, 0
	for _, st := range all {
		above = max(above, slices.Max(st.bars(most))+at.facesHigh(len(st.above)))
		below = max(below, at.facesHigh(len(st.below)))
	}
	side := facesHigh(dungeon.PartySize, faceRow, sideFace) / 2 //nolint:mnd
	at.line = max(above+stopDot, side)
	at.high = at.line + max(lineBelow+below, side)

	path := row(0, timelineSide(s.party, "Set out", at))
	for _, st := range all {
		path.AddChild(st.build(turns, most, at))
	}
	var out []Hero
	if s.run.Won() {
		out = s.heroes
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
		add(m.name, func(img *ebiten.Image) { img.Fill(m.clr) })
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
func timelineSide(heroes []Hero, title string, at place) *widget.Graphic {
	img := ebiten.NewImage(sideWidth, at.high)
	if len(heroes) == 0 {
		return widget.NewGraphic(widget.GraphicOpts.Image(img))
	}
	faces := make([]turn, len(heroes))
	card := cardBox()
	card.AddChild(label(title, reportText, tipTitleColor), tipLine())
	for i, h := range heroes {
		faces[i] = turn{Hero: h, fate: fateJoined}
		card.AddChild(label(h.Name, reportText, tipTextColor))
	}
	drawFaces(img, faces, sideWidth/2, at.line-facesHigh(len(heroes), faceRow, sideFace)/2, faceRow, sideFace) //nolint:mnd

	return widget.NewGraphic(
		widget.GraphicOpts.Image(img),
		widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.ToolTip(belowToolTip(card))),
	)
}

// build makes the stop: its mark on the line and its bars, under the cursor a card.
func (st *stop) build(turns []turn, most scale, at place) *widget.Container {
	img := ebiten.NewImage(at.width, at.high)
	st.draw(img, most, at)

	var opts []widget.WidgetOpt
	if st.reached {
		opts = append(opts, widget.WidgetOpts.ToolTip(belowToolTip(st.card(turns))))
	}
	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(append(opts, widget.WidgetOpts.MinSize(at.width, at.high))...),
	)
	name, clr := strconv.Itoa(st.depth), color.Color(gearLabelColor)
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

// bars are how high the bars of the stop are, most being as high as can be.
func (st *stop) bars(most scale) []int {
	high := make([]int, len(measures))
	if st.leg == nil {
		return high
	}
	for i, m := range measures {
		if n := m.of(&st.leg.Tally); n > 0 {
			high[i] = max(1, n*barHeight/most[i])
		}
	}

	return high
}

// draw puts on img all of the stop but its number.
func (st *stop) draw(img *ebiten.Image, most scale, at place) {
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

	bars := st.bars(most)
	wide := min(barWidth, (at.width-2*barGap)/len(bars)-barGap) //nolint:mnd
	x := (at.width - len(bars)*(wide+barGap) + barGap) / 2      //nolint:mnd
	for i, high := range bars {
		if high > 0 {
			vector.FillRect(img, float32(x+i*(wide+barGap)), y-stopDot-float32(high), float32(wide), float32(high),
				measures[i].clr, false)
		}
	}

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

	at.drawFaces(img, st.above, at.line-stopDot-slices.Max(bars)-at.facesHigh(len(st.above)))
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
		widget.ToolTipOpts.Content(shadowed(card)),
		widget.ToolTipOpts.Position(widget.TOOLTIP_POS_WIDGET),
		widget.ToolTipOpts.Offset(image.Point{}),
		widget.ToolTipOpts.AnchorOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
		widget.ToolTipOpts.AnchorOriginVertical(widget.TOOLTIP_ANCHOR_END),
		widget.ToolTipOpts.ContentOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
		widget.ToolTipOpts.ContentOriginVertical(widget.TOOLTIP_ANCHOR_START),
	)
}
