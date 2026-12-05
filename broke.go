package main

import (
	"math/rand"
	"strings"
)

var brokeLines = []string{
	"You found a 500 on the floor.",
	"Your grandma wire transferred 500 to feed your gambling addiction.",
	"A pigeon dropped a 500 chip on your head. Lucky bird.",
	"You shook the couch cushions and 500 buckaroos fell out.",
	"The dealer felt bad and slid you 500 under the table.",
	"You sold your lucky socks for 500. They weren't that lucky anyway.",
	"A mysterious stranger in a trench coat handed you 500 and vanished.",
	"You won 500 in a staring contest with the pit boss.",
	"Your piggy bank finally cracked. 500 buckaroos inside.",
	"The tooth fairy overpaid. 500 under your pillow.",
	"You returned 5,000 empty soda cans. That's 500.",
	"A vending machine malfunctioned and spat out 500 buckaroos.",
	"Your dog dug up a buried chip stack worth 500.",
	"You found 500 in a jacket you haven't worn since last winter.",
	"The casino's loyalty program kicked in: 500 for losing so reliably.",
	"Your mom gave you 500 for lunch money. Lunch can wait.",
	"You mowed every lawn on the block. 500 earned the hard way.",
	"A wizard owed you a favor. He paid in buckaroos. 500 of them.",
	"You sold a 'slightly used' deck of cards online for 500.",
	"Someone left 500 in the ATM tray. Finders keepers.",
	"Your uncle lost a bet to you in 2019 and finally paid up. 500.",
	"You won 500 on a scratch ticket you found in a parking lot.",
	"The slot machine next to you paid out to the wrong person. 500.",
	"You taught the bartender a card trick. He tipped you 500.",
	"A seagull traded you 500 buckaroos for half a sandwich.",
	"You found a wallet, returned it, and got a 500 reward.",
	"The house rounds your balance up to the nearest 500. From zero.",
	"You pawned your watch for 500. Time is fake anyway.",
	"Your lemonade stand had a record day. 500 in pure profit.",
	"A cowboy tipped his hat and tossed you a sack of 500 buckaroos.",
	"You sold your seat at the table to a tourist for 500.",
	"The claw machine finally grabbed something: a roll of 500.",
	"You babysat the dealer's goldfish. 500, cash.",
	"A fortune cookie said 'check your left pocket.' 500 in there.",
	"You filed a complaint with the universe. It refunded 500.",
	"Your little cousin broke open his college fund for you. 500.",
	"You found 500 taped under the blackjack table. Don't ask.",
	"A raccoon in a tiny vest loaned you 500 at zero interest.",
	"You sold the plot of your life story for 500. It's a tragedy.",
	"The valet mistook you for a high roller and handed you 500.",
	"You donated blood. Apparently it pays 500 here.",
	"Your high school friend finally paid you back for that pizza. 500, with interest.",
	"The fountain out front had exactly 500 in wishes. You went swimming.",
	"You won 500 arm wrestling a guy named Tiny. He was not tiny.",
	"A glitch in the matrix duplicated your last 500.",
	"You sold your parking spot for 500. You walked here anyway.",
	"The magician pulled 500 buckaroos out from behind your ear.",
	"You redeemed 14 years of arcade tickets. 500 buckaroos.",
	"Your horoscope said 'unexpected money.' It was right. 500.",
	"You told the casino it was your birthday. 500 on the house.",
	"A guy bet you 500 you couldn't lose it all. You won that one.",
	"You found a treasure map on a napkin. X marked 500.",
	"The janitor swept up 500 in loose chips and split it with... just you.",
	"You sold your lucky rabbit's foot for 500. The rabbit wants it back.",
	"Your grandpa mailed you a birthday card with 500 in it. Four months late.",
	"You won 500 in the casino's 'worst luck of the night' raffle.",
	"A kid outside paid you 500 to buy him a pretzel. Keep the change.",
	"You discovered 500 buckaroos growing on a small tree. Suspicious.",
	"The bank made an error in your favor. Collect 500.",
	"You sold a blurry photo of Bigfoot to a tabloid for 500.",
	"Your cat knocked a jar of 500 buckaroos off the shelf. Good kitty.",
	"A time traveler handed you 500 and said 'not on red this time.'",
	"You won a hot dog eating contest. First prize: 500.",
	"The dealer dropped a chip stack. 500 rolled right into your shoe.",
	"You wrote a strongly worded letter to Lady Luck. She sent 500.",
	"You cashed in your frequent loser miles. 500 buckaroos.",
	"A leprechaun got lost on the casino floor. You charged 500 for directions.",
	"You sold your shadow to a shady guy for 500. You'll miss it at noon.",
	"Your neighbor paid 500 for you to stop practicing the trumpet.",
	"You found 500 inside a hollowed-out book called 'How to Quit Gambling.'",
	"The pit boss lost a coin flip to you. 500.",
	"You taught a parrot to say 'hit me.' The owner paid 500 for the show.",
	"An old prospector split his claim with you. 500 in shiny buckaroos.",
	"You returned a shopping cart and found 500 in the coin slot. Big cart.",
	"Your sibling paid 500 for you to keep a secret. You'll tell later.",
	"You won 500 at bingo. The other players were furious.",
	"A street performer was so bad people paid you 500 to make him stop.",
	"You found a genie. Wish one: 500 buckaroos. Wishes two and three: pending.",
	"The casino carpet is so ugly they paid you 500 to keep looking at it.",
	"You sold your spot in the buffet line for 500.",
	"Your reflection in the slot machine winked and handed you 500.",
	"You cleaned out the lost and found. One sock, one umbrella, 500 buckaroos.",
	"A crow you fed once came back with interest: 500.",
	"You guessed the number of jellybeans in the jar. 500 exactly.",
	"The roulette ball bounced out and landed in a cup of 500 chips. Yours now.",
	"You invented a new card game on a napkin and sold the rights for 500.",
	"Your future self sent back 500 with a note: 'you're welcome.'",
	"You helped an old lady cross the casino floor. She tipped 500.",
	"You sold a single golden nugget from your chicken dinner for 500.",
	"The house lost your coat and paid 500 in apology. You weren't wearing a coat.",
	"A scarecrow came to life just to hand you 500 buckaroos.",
	"You won 500 for being the 1,000,000th person to lose everything here.",
	"You found 500 in the pocket of pants you swear aren't yours.",
	"Your imaginary friend finally chipped in. 500, somehow real.",
	"You sold your autograph to someone who thought you were famous. 500.",
	"The security guard bet 500 you'd be back. He paid in advance.",
	"You tripped over a sack labeled 'BUCKAROOS.' 500 inside.",
	"A fish at the buffet had 500 in its mouth. Old casino legend.",
	"You rented out your lucky chair for 500 while you were in the bathroom.",
	"Santa came early. One present: 500 buckaroos and a note that says 'stop.'",
}

var brokeThanks = []string{"Thanks!", "Sweet.", "Back in!", "Don't mind if I do", "Deal me in", "Let's go"}

type brokeState struct {
	order []int
	line  []string
	btn   string
}

func wrapText(s string, size, maxW float64) []string {
	var out []string
	cur := ""
	for _, w := range strings.Fields(s) {
		t := w
		if cur != "" {
			t = cur + " " + w
		}
		if cur != "" && txtW(t, size) > maxW {
			out = append(out, cur)
			cur = w
		} else {
			cur = t
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// next picks a line without repeating until all of them have been used.
func (b *brokeState) next(amt int64) {
	if len(b.order) == 0 {
		b.order = rand.Perm(len(brokeLines))
	}
	b.line = wrapText(strings.ReplaceAll(brokeLines[b.order[0]], "500", fmtN(amt)), 22, 520)
	b.order = b.order[1:]
	b.btn = brokeThanks[rand.Intn(len(brokeThanks))]
}
