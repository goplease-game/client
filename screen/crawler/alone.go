package crawler

// alone is what is said in talks when there is one hero in the party, by what is
// said when there are more. A line that is right for both is not here.
var alone = map[string]string{
	// To the one who may join.
	"Join us": "Join me",
	"Come with us, there is safety in numbers": "Come with me, there is safety in numbers",
	"We could use another pair of hands":       "I could use another pair of hands",
	"Come along, we know the way. Almost":      "Come along, I know the way. Almost",
	"Stay here, we will be back":               "Stay here, I will be back",
	"Hold this spot for us":                    "Hold this spot for me",
	"Let us look around first":                 "Let me look around first",

	// To the merchant.
	"We've seen better in a goblin's pocket": "I've seen better in a goblin's pocket",
	"Too rich for our blood":                 "Too rich for my blood",
	"We'll think about it":                   "I'll think about it",
	"We were never here":                     "I was never here",

	// To the smith.
	"We like it the way it is":              "I like it the way it is",
	"We'll come back with something to hit": "I'll come back with something to hit",

	// To the teacher, and by them.
	"We'll learn the hard way":                             "I'll learn the hard way",
	"We need to think about it":                            "I need to think about it",
	"Too deep for us":                                      "Too deep for me",
	"We'll meditate on that":                               "I'll meditate on that",
	"I can teach one of you one thing. I only know three.": "I can teach you one thing. I only know three.",
	teachWhom: "Choose one stat to raise:",

	// To the healer.
	"We'll handle it ourselves":      "I'll handle it myself",
	"We'll walk it off":              "I'll walk it off",
	"We'll ask for a second opinion": "I'll ask for a second opinion",
	"We owe you one":                 "I owe you one",
	"What would we do without you":   "What would I do without you",
	healAll:                          "Heal me",
	nobodyHurt:                       "I am not hurt",

	// To the one who sells secrets.
	"We'll find out ourselves":          "I'll find out myself",
	"We don't pay for rumors":           "I don't pay for rumors",
	"Your secret is safe with us":       "Your secret is safe with me",
	"You were not quite honest with us": "You were not quite honest with me",
	"We have been everywhere. Almost":   "I have been everywhere. Almost",
	"What are you not telling us?":      "What are you not telling me?",

	// To the one at the end of the dungeon.
	"We are nobody's payment":         "I am nobody's payment",
	"Cross us off the list":           "Cross me off the list",
	"We would like a refund":          "I would like a refund",
	"We are burning them all":         "I am burning them all",
	"We only wanted to stay a little": "I only wanted to stay a little",

	// To whoever offers the way out.
	stayBelow: "I would like to stay",
}

// Lines of talks that are not picked from a list.
const (
	teachWhom  = "Choose one hero and one stat to raise:"
	healAll    = "Heal us all"
	nobodyHurt = "Nobody is hurt"
	stayBelow  = "We would like to stay"
)

// inPerson returns line as it is said with as many heroes as there are in the
// party.
func (s *Screen) inPerson(line string) string {
	if s.run == nil || s.run.Heroes() != 1 {
		return line
	}
	if one, ok := alone[line]; ok {
		return one
	}

	return line
}
