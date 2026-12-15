package arena

import (
	"image/color"

	"github.com/goplease-game/client/ui"
	"golang.org/x/image/colornames"
)

const (
	unitStunnedPic = "knockout.png"
	unitKilledPic  = "dead-head.png"
)

var (
	// Layout colours.
	bodyBgColor      = color.NRGBA{0x13, 0x1a, 0x22, 0xff}
	footerBgColor    = ui.RGBFromHex("5682B1")
	headerBgColor    = ui.RGBFromHex("5682B1")
	statusBarBgColor = ui.DarkenRGB(footerBgColor, 5)

	// Unit panel and card colours.
	unitPanelBgColor       = ui.DarkenRGB(footerBgColor, 5)
	unitCardBgColor        = ui.DarkenRGB(unitPanelBgColor, 20)
	unitCardHoverBgColor   = ui.DarkenRGB(unitCardBgColor, 15)
	unitCardHoverFgColor   = ui.RGBFromHex("f5df4d")
	unitCardHighlightColor = colornames.Gold
	unitDragBgColor        = ui.RGBFromHex("78B3CE")
	unitFriendlyBgColor    = ui.SubtleGreenColor
	unitEnemyBgColor       = ui.RGBFromHex("EA7B7B")
	unitMoveToCellColor    = ui.RGBFromHex("6e8596")
	unitPulseColor1        = ui.RGBFromHex("FFC700")
	unitPulseColor2        = ui.DarkenRGB(unitPulseColor1, 80)

	// Tooltip colours.
	ttBgColor     = ui.RGBFromHex("42668d")
	ttBorderColor = ui.LightenRGB(ttBgColor, 50)
	ttTitleColor  = ui.RGBFromHex("f5df4d")
	ttTextColor   = colornames.Ghostwhite
	ttHintColor   = ui.RGBFromHex("b8c7d6")

	// HUD colours.
	hpColor                 = colornames.Tomato
	atkColor                = colornames.Orange
	mpColor                 = colornames.Skyblue
	shieldColor             = ui.RGBFromHex("50b9e4")
	statusBarTextColor      = colornames.Gold
	increasedStatValueColor = ui.RGBFromHex("08CB00")
	decreasedStatValueColor = ui.RGBFromHex("D70654")
	negativeStatusIconColor = ui.RGBFromHex("D51C39")
	positiveStatusIconColor = ui.RGBFromHex("059212") // + neutral

	// Board colours.
	boardBgColor           = ui.RGBFromHex("607B8F")
	boardCellBgColor       = ui.DarkenRGB(boardBgColor, 10)
	boardGridColor         = ui.DarkenRGB(boardBgColor, 20)
	unitDropZoneColor      = ui.RGBFromHex("A7E399")
	unitDropZoneHoverColor = ui.DarkenRGB(unitDropZoneColor, 50)
	unitKilledBgColor      = ui.RGBFromHex("BFA28C")

	// Ability colours.
	abilitiesPanelBgColor       = ui.DarkenRGB(footerBgColor, 5)
	basicAttackBgColor          = ui.RGBFromHex("E97F4A")
	abilityBgColor              = ui.RGBFromHex("8CA9FF")
	passiveAbilityBgColor       = ui.RGBFromHex("9B8EC7")
	abilityEnemyTargetCellColor = ui.RGBFromHex("D70654")
	abilityAllyTargetCellColor  = ui.RGBFromHex("08CB00")
	abilityRangeCellColor       = ui.RGBFromHex("7c9493")
	abilityBlastCellColor       = ui.RGBFromHex("FF8C00") // cells an area ability would hit
	// pulse colors for selected ability card.
	activeAbilityBgColor        = ui.RGBFromHex("48A111")
	activeAbilityFgColor        = ui.RGBFromHex("f5df4d")
	abilitySelectedPulseColor1  = activeAbilityFgColor
	abilitySelectedPulseColor2  = activeAbilityBgColor
	abilityCooldownCounterColor = colornames.White

	// Unit status tooltip.
	neutralStatusNameColor  = "f8f8ff"
	positiveStatusNameColor = "98fb98"
	negativeStatusNameColor = "ff6347"
	statusDurationColor     = "87ceeb"

	// game menu.
	nameColor = ui.RGBFromHex("#00a8e8")

	gameOverLoseColor = ui.RGBFromHex("CF4A5F")
	gameOverWinColor  = ui.RGBFromHex("F9E400")

	// tutorial: a window like the game's others (see ui.Panel): steel blue
	// with a white frame, the step's button in the primary green, Skip a
	// secondary button.
	tutorialTitleTextColor = ui.RGBFromHex("244463") // as a panel's title
	tutorialTextColor      = ui.RGBFromHex("e3e9ef") // as a dialog's text
	tutorialTextBgColor    = ui.RGBFromHex("5d7b9b") // as a panel's content
	tutorialTitleBgColor   = ui.RGBFromHex("547292") // as a panel's title bar
	// tutorialHighlightColor is the gold the tutorial frames what it points
	// at with.
	tutorialHighlightColor = ui.RGBFromHex("ffd24a")
	// tutorialBorderColor frames the window in its body's colour, so the
	// title bar and footer sit inset.
	tutorialBorderColor          = tutorialTextBgColor
	tutorialBtnTextColor         = ui.PrimaryButtonTextColor
	tutorialBtnDisabledTextColor = ui.DisabledButtonTextColor
	tutorialBtnBgColor           = ui.PrimaryButtonBgColor
	tutorialBtnHoverBgColor      = ui.LightenRGB(ui.PrimaryButtonBgColor, 15)
	tutorialBtnPressedBgColor    = ui.DarkenRGB(ui.PrimaryButtonBgColor, 10)
	tutorialBtnDisabledBgColor   = ui.DisabledButtonBgColor
	tutorialSkipBtnTextColor     = ui.MenuButtonTextColor
	tutorialSkipBtnHoverColor    = ui.MenuButtonHoverTextColor

	// game log.
	logAbilityTextColor = "#87CEEB"
	logDamageColor      = "#FF6347"
	logShieldColor      = "#8CA9FF"
	logRoundColor       = "#FFDD44"
	logHPColor          = "#44FF88"
	logAPColor          = "#FFAA44"

	logFriendlyColor = "#08CB00"
	logEnemyColor    = "#D70654"

	logActionPrefixColor = "#666688"
	logSystemPrefixColor = "#888888"
	logErrorPrefixColor  = "#FF4444"
	logChatPrefixColor   = "#AAAAFF"
	logTimestampColor    = "#555566"

	logPanelBgColor              = ui.RGBFromHex("14354e")
	logTextColor                 = color.NRGBA{0xDD, 0xDD, 0xDD, 0xFF}
	logScrollbarTrackColor       = ui.RGBFromHex("14354e")
	logScrollbarHoverColor       = ui.RGBFromHex("14354e")
	logScrollbarIdleColor        = ui.LightenRGB(logPanelBgColor, 20)
	logScrollbarHandleHoverColor = ui.LightenRGB(logPanelBgColor, 20)
	logScrollbarPressedColor     = ui.LightenRGB(logPanelBgColor, 40)

	// move button.
	moveButtonBgColor       = ui.RGBFromHex("3baaff")
	moveButtonActiveBgColor = ui.RGBFromHex("6abf45")

	// info panel.
	infoDimColor            = color.NRGBA{R: 140, G: 140, B: 140, A: 255}
	infoBonusPositiveColor  = color.NRGBA{R: 100, G: 210, B: 100, A: 255}
	infoBonusNegativeColor  = color.NRGBA{R: 210, G: 90, B: 90, A: 255}
	infoReadyColor          = color.NRGBA{R: 100, G: 200, B: 100, A: 255}
	infoCooldownColor       = color.NRGBA{R: 220, G: 150, B: 60, A: 255}
	infoStatusPositiveColor = color.NRGBA{R: 100, G: 200, B: 100, A: 255}
	infoStatusNegativeColor = color.NRGBA{R: 210, G: 80, B: 80, A: 255}
	infoStatusNeutralColor  = color.NRGBA{R: 180, G: 180, B: 70, A: 255}
)

// Font faces used across the arena package.
var (
	toolTipTitleTF           = ui.TextFace(20)
	toolTipTextTF            = ui.TextFace(16)
	abilityCooldownCounterTF = ui.TextFace(40)

	// tutorial.
	tutorialTitleTF = ui.TextFaceBold(14)
	tutorialTextTF  = ui.TextFace(16)
)
