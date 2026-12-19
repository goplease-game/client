package tutorial

// Basics is the first tutorial sequence covering core game mechanics.
var Basics = Chapter{
	ID:   "basics",
	Name: "Get to know the Basics",
	Steps: []Step{
		{
			Message:    "Welcome! This is a turn-based tactical game with deterministic gameplay.",
			ButtonText: "Next",
			Anchor:     AnchorCenter,
		},
		{
			Message:    "Each player commands 6 units, deployed in waves: 3 units in round 1, then 2, then last one.",
			ButtonText: "Next",
			Highlight:  HighlightUnitPanel,
			Anchor:     AnchorBottomCenter,
		},
		{
			Message:    "To deploy a unit, grab it from the panel below and drop it onto a highlighted zone. Go ahead and deploy any 3.",
			ButtonText: "Let's go!",
			Highlight:  HighlightUnitPanel,
			Anchor:     AnchorBottomCenter,
		},
		{
			Message:    "Units act in the order they were deployed — that order is shown in the queue at the top. It stays the same every round.",
			ButtonText: "Got it",
			Anchor:     AnchorTopCenter,
			WaitFor:    TriggerPlayUnit,
			Highlight:  HighlightQueue,
		},
		{
			Message:    "Every unit has 5 abilities: 1 basic attack, 3 unique active abilities, and 1 passive. [@pic:tutorial/abilities.png;394x171]",
			ButtonText: "Next",
			Highlight:  HighlightAbilityPanel,
			Anchor:     AnchorBottomCenter,
		},
		{
			Message:    "Active abilities cost 1 Action Point (AP) to use. Each unit gets 1 AP per turn — some abilities can grant more.",
			ButtonText: "Next",
			Anchor:     AnchorBottomCenter,
		},
		{
			Message:    "Active unit's AP is shown as blue dots at the top center of the unit card. [@pic:tutorial/ap.png;387x198]",
			ButtonText: "Next",
			Anchor:     AnchorBottomCenter,
		},
		{
			Message:    "Each unit also has Movement Points (MP) — how many tiles it can move per turn. Each step costs 1 MP.",
			ButtonText: "Next",
			Anchor:     AnchorBottomCenter,
		},
		{
			Message:    "This is the Move button, to the left of the abilities. The number in its corner is how many MP the active unit has left; when the unit can't move, the button is greyed out.",
			ButtonText: "Next",
			Highlight:  HighlightMoveButton,
			Anchor:     AnchorBottomCenter,
		},
		{
			Message:    "To move, click the Move button or your unit on the board, or press {key:move} — reachable cells will light up. Click any of them to move there. Try it now!",
			ButtonText: "Try it",
			Anchor:     AnchorBottomCenter,
		},
		{
			Message:    "Nice move! You can move and use abilities in any order, and split your MP across several moves.",
			ButtonText: "Next",
			Anchor:     AnchorBottomCenter,
			WaitFor:    TriggerUnitMoved,
		},
		{
			Message:    "When the unit is done, click the highlighted button or press {key:end_turn} to end its turn. You don't have to spend all of its MP and AP first.",
			ButtonText: "Next",
			Highlight:  HighlightEndTurn,
			Anchor:     AnchorBottomCenter,
		},
		{
			Message:    "That's the basics! Eliminate all enemy units to win.",
			ButtonText: "Let's go!",
			Anchor:     AnchorBottomCenter,
		},
	},
}
