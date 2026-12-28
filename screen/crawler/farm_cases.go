package crawler

import dungeon "github.com/goplease-game/client/crawler"

// farmCase is what has happened on the farm, as it is told.
type farmCase struct {
	// says is what each of the farm has to say of it, by dungeon.Farm: the farmer first.
	says [5]string
	// verdicts are what the party may find, by FarmCase.Judgements.
	verdicts []farmVerdict
}

// farmVerdict is a verdict and what is said to it, by who.
type farmVerdict struct {
	say    string
	who    dungeon.FoeID
	answer string
}

var farmTales = map[dungeon.FarmCase]farmCase{
	dungeon.CaseHat: {
		says: [5]string{
			"Somebody ate my Sunday hat. I was wearing it! And nobody saw a thing.",
			"I was asleep. Standing up, eyes open, right behind him. That is how I sleep.",
			"I always said a straw hat is just lunch that you carry around. Nobody listens to Don.",
			"What hat? The one with the blue ribbon? Never seen it. *burp*",
			"I know who did it. I was promised bread if I keep quiet. I have not seen the bread yet.",
		},
		verdicts: []farmVerdict{
			{"Billy ate the hat", dungeon.FoeFarmer,
				"The ribbon! I never said a word about a ribbon! Thank you. Here, I was saving this for a new hat."},
			{"Neighthan ate the hat", dungeon.FoeHorse,
				"Me? I have never eaten a hat in my life! Don, hold my oats."},
			{"It was a snack, not a hat", dungeon.FoeGoat,
				"Finally, somebody who understands fine dining. I am coming with you."},
		},
	},
	dungeon.CaseEgg: {
		says: [5]string{
			"This morning there was an egg under Neighthan. He says it is his. Please, talk to him.",
			"I felt something warm in the night, and there it was. I am going to call him Thunder.",
			"I told Neighthan that horses do not lay eggs. Now nobody sits with me at dinner.",
			"If nobody wants the egg, I have salt.",
			"I put it down for ONE minute. Somewhere warm. It was dark, and it was snoring.",
		},
		verdicts: []farmVerdict{
			{"Congratulations, it's a Thunder", dungeon.FoeHorse,
				"You see? A parent knows. I will fight for a better world for my little Thunder. Starting with you."},
			{"The egg belongs to Quackeline", dungeon.FoeHorse,
				"QUACKELINE? I kept him warm all night! I gave him a name! Nobody takes my Thunder from me!"},
			{"Let's make an omelette", dungeon.FoeDuck,
				"An omel... NEIGHTHAN! They want to eat Thunder!"},
			{"Raise it together", dungeon.FoeFarmer,
				"A horse and a duck with a baby. Fine. At least it is quiet again. Take this, before they ask you to babysit."},
		},
	},
	dungeon.CaseElection: {
		says: [5]string{
			"We had a vote on who runs the farm. There are five of us. Billy got eleven votes.",
			"I voted twice. Once with each side of my face.",
			"They told me the vote is tomorrow. They tell me that every year.",
			"The people have spoken! Some of them several times.",
			"I counted the votes myself. I can count to three.",
		},
		verdicts: []farmVerdict{
			{"Billy won, fair and square", dungeon.FoeFarmer,
				"Eleven votes, and now strangers with swords! Did Billy hire you? Neighthan, get them!"},
			{"It's Walter's farm", dungeon.FoeFarmer,
				"That is what I keep telling them! Here, that is from the election fund. Billy had one."},
			{"Nobody should run this farm", dungeon.FoeFarmer,
				"You know what? You are right. No cows, no votes, no Billy. Do you have room for one more?"},
		},
	},
	dungeon.CaseCards: {
		says: [5]string{
			"Don lost my barn to Quackeline. At cards. I have been sleeping outside ever since.",
			"I dealt the cards. With hooves. It took all night, so nobody was in a hurry to do it again.",
			"I had four kings! Then Quackeline showed five aces. Is that a lot? It sounded like a lot.",
			"There were two more aces under the table. I ate them. Not bad.",
			"It was skill. Pure skill. Please do not look under my wing.",
		},
		verdicts: []farmVerdict{
			{"A bet is a bet, the barn is Quackeline's", dungeon.FoeDuck,
				"A person of honor! The barn can wait. I would like to see how you do with real money."},
			{"Neighthan dealt it all wrong", dungeon.FoeHorse,
				"Wrong? With HOOVES! Do you know how hard that is? Come here, I will deal you something."},
			{"Quackeline cheated", dungeon.FoeFarmer,
				"I have my barn back! Here, take what Quackeline won last week. I do not want to know how."},
		},
	},
	dungeon.CaseGhost: {
		says: [5]string{
			"There is a ghost in the barn. It howls all night. We moved down here to get some sleep.",
			"It is my grandmother. She never liked how I gallop.",
			"What ghost? I practice my singing every night until dawn, and I have never heard any ghost.",
			"I ate the barn door, so that it cannot slam it. It did not help, but I am not hungry any more.",
			"It is always half a note too low. A real ghost would take lessons.",
		},
		verdicts: []farmVerdict{
			{"Burn the barn down, to be safe", dungeon.FoeFarmer,
				"Burn my... You are worse than the ghost! Billy, eat them!"},
			{"That voice belongs on a stage", dungeon.FoeDonkey,
				"You mean it? Nobody has ever... I will sing for you. In every battle. You cannot stop me."},
			{"The ghost is Don, singing", dungeon.FoeFarmer,
				"All this time... Take this. I am going to buy him a pillow. A big one."},
		},
	},
}
