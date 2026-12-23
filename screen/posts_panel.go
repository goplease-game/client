package screen

import (
	"context"
	"log"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/posttext"
	"github.com/goplease-game/client/ui"
)

const (
	// postsPerPage is how many posts come at a time: first, and on each
	// Load more.
	postsPerPage = 10

	postsPanelWidth   = 400
	postsPanelPadding = 12
	// postsPanelPaddingRight is the room right of the scrollbar.
	postsPanelPaddingRight = 4
	postsPanelGap          = 10 // between the panel and the bars above and below
	postsCardPadding       = 10
	postsCardSpacing       = 10
	postsLoadTimeout       = 10 * time.Second

	postsTitleSize = 17
	postsBodySize  = 14
	postsMetaSize  = 12

	// postsViewWidth is the width of the posts list, and postsBodyWidth of
	// the text in a post.
	postsViewWidth = postsPanelWidth - postsPanelPadding - postsPanelPaddingRight - ui.ScrollSliderGap - ui.ScrollSliderWidth
	postsBodyWidth = postsViewWidth - 2*postsCardPadding
)

var (
	postsPanelBg       = ui.RGBFromHex("1c2833", 40)
	postsCardBg        = ui.RGBFromHex("3c5064", 85)
	postsHighlightLine = ui.RGBFromHex("e8c547")
	postsTextColor     = ui.RGBFromHex("e3e9ef")
	postsMutedColor    = ui.RGBFromHex("b8c7d6")
	postsRuleColor     = ui.RGBFromHex("b8c7d6", 40)
	postsChangelogClr  = ui.RGBFromHex("9fd89f")
	postsAnnounceClr   = ui.RGBFromHex("7fc4f0")
	postsErrorColor    = ui.RGBFromHex(badColor)
)

// postsResult is a page of posts loaded in the background.
type postsResult struct {
	page *contentclient.PostsPage
	err  error
}

// postsPanel is the column of posts on the right of the main screen: the
// latest few, and a Load more button under them while there are more.
type postsPanel struct {
	content *contentclient.Client

	root *widget.Container
	area *ui.ScrollArea
	list *widget.Container
	// footer is under the posts: Loading…, Load more, or why loading failed.
	footer *widget.Container

	results chan postsResult
	loading bool
	// page is the last page loaded; total how many posts there are.
	page  int
	total int
	seen  map[string]bool

	// placed is what the panel was last placed by: the screen's height, and
	// the heights of the bars above and below it.
	placed [3]int
	// contentH is how tall the list was last update, to keep it in place
	// as it grows.
	contentH int
}

func newPostsPanel(content *contentclient.Client) *postsPanel {
	p := &postsPanel{
		content: content,
		results: make(chan postsResult, 1),
		seen:    map[string]bool{},
	}

	p.list = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(postsCardSpacing),
		)),
	)
	p.footer = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	p.list.AddChild(p.footer)
	p.area = ui.NewScrollArea(p.list, postsViewWidth)

	p.root = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(postsPanelBg)),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(&widget.Insets{
				Top: postsPanelPadding, Bottom: postsPanelPadding, Left: postsPanelPadding, Right: postsPanelPaddingRight,
			}),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionEnd,
		})),
	)
	p.root.AddChild(p.area.Root)

	p.load()

	return p
}

// place anchors the panel to the right edge, its top topH pixels down and
// its bottom bottomH pixels up a screen h pixels tall. It reports whether
// that moved it; the UI must then be laid out again.
func (p *postsPanel) place(h, topH, bottomH int) bool {
	key := [3]int{h, topH, bottomH}
	if key == p.placed {
		return false
	}
	p.placed = key

	p.root.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionEnd,
		VerticalPosition:   widget.AnchorLayoutPositionStart,
		Padding:            &widget.Insets{Top: topH + postsPanelGap, Right: postsPanelGap},
	}
	p.area.SetMaxHeight(h - topH - bottomH - 2*postsPanelGap - 2*postsPanelPadding)

	return true
}

// update shows a page that has loaded. It reports whether the panel's size
// changed, after which the whole UI must be laid out again.
func (p *postsPanel) update() bool {
	select {
	case res := <-p.results:
		p.loading = false
		p.show(res)
	default:
	}

	if h := p.list.GetWidget().Rect.Dy(); h != p.contentH {
		if p.contentH > 0 {
			p.area.KeepOffset(p.contentH, h)
		}
		p.contentH = h
	}

	return p.area.Fill()
}

// load fetches the next page in the background.
func (p *postsPanel) load() {
	if p.loading {
		return
	}
	p.loading = true
	p.setFooter(rosterText("Loading…", postsBodySize, postsMutedColor))

	page := p.page + 1
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), postsLoadTimeout)
		defer cancel()

		res, err := p.content.Posts(ctx, page, postsPerPage)
		p.results <- postsResult{page: res, err: err}
	}()
}

// show adds the posts of a loaded page, and offers the next one.
func (p *postsPanel) show(res postsResult) {
	if res.err != nil {
		log.Printf("[posts] load page %d: %v", p.page+1, res.err)
		msg := rosterText("Could not load the news.", postsBodySize, postsErrorColor)
		retry := ui.FlatButton("Try again", postsBodySize, func(_ *widget.ButtonClickedEventArgs) { p.load() })
		p.setFooter(column(8, msg, retry)) //nolint:mnd
		return
	}

	p.page++
	p.total = res.page.Count
	for _, post := range res.page.Data {
		// A post published between two pages moves the rest down one, so
		// the next page starts with one already shown.
		if p.seen[post.ID] {
			continue
		}
		p.seen[post.ID] = true
		p.list.RemoveChild(p.footer)
		p.list.AddChild(postCard(post), p.footer)
	}

	switch {
	case len(p.seen) == 0:
		p.setFooter(rosterText("Nothing here yet.", postsBodySize, postsMutedColor))
	case len(p.seen) >= p.total || len(res.page.Data) < postsPerPage:
		p.setFooter(nil)
	default:
		more := ui.FlatButton("Load more", postsBodySize, func(_ *widget.ButtonClickedEventArgs) { p.load() })
		ui.StretchButton(more)
		p.setFooter(more)
	}
}

// setFooter puts w under the posts, or nothing.
func (p *postsPanel) setFooter(w widget.PreferredSizeLocateableWidget) {
	p.footer.RemoveChildren()
	if w == nil {
		return
	}
	w.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionCenter,
		StretchHorizontal:  true,
	}
	p.footer.AddChild(w)
}

// postCard shows one post: what it is and when, its title and its body.
// A highlighted post has a line down its left.
func postCard(post contentclient.Post) *widget.Container {
	bg := image.NewNineSliceColor(postsCardBg)
	if post.Highlight {
		bg = image.NewAdvancedNineSliceColor(postsCardBg, image.NewBorder(0, 0, 0, 3, postsHighlightLine)) //nolint:mnd
	}

	card := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(bg),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(6), //nolint:mnd
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(postsCardPadding)),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)

	kind, kindClr := "Announcement", postsAnnounceClr
	if post.Kind == contentclient.PostChangelog {
		kind, kindClr = "Changelog", postsChangelogClr
		if post.Version != "" {
			kind += " " + post.Version
		}
	}
	meta := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	kindText := rosterText(kind, postsMetaSize, kindClr)
	// In the player's own time zone.
	date := rosterText(post.Published.Local().Format("Jan 2, 2006"), postsMetaSize, postsMutedColor) //nolint:gosmopolitan
	date.GetWidget().LayoutData = widget.AnchorLayoutData{HorizontalPosition: widget.AnchorLayoutPositionEnd}
	meta.AddChild(kindText, date)

	titleTF := ui.TextFaceBold(postsTitleSize)
	title := widget.NewText(
		widget.TextOpts.Text(post.Title, &titleTF, postsTextColor),
		widget.TextOpts.MaxWidth(postsBodyWidth),
	)

	body := ui.NewRichText(posttext.Parse(post.BodyHTML), postsBodyWidth, ui.RichTextStyle{
		Size:           postsBodySize,
		Color:          postsTextColor,
		LinkColor:      game.LinkColor,
		LinkHoverColor: game.LinkHoverColor,
		RuleColor:      postsRuleColor,
	})
	body.OnLink = func(url string) {
		err := game.OpenURL(url)
		if err != nil {
			log.Printf("[posts] open %s: %v", url, err)
		}
	}

	card.AddChild(meta, title, body)

	return card
}
