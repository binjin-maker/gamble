package main

import "fmt"

var helpText = map[string][]string{
	"Texas Hold'em": {
		"Make the best five-card hand from your 2 cards plus the 5 on the board.",
		"Blinds are 5 / 10. On your turn: Fold, Check / Call, or Raise.",
		"The - + 1/2 Pot, Pot and Max buttons size your raise.",
		"Your stack is your buckaroos. Bots rebuy when they bust.",
	},
	"Blackjack": {
		"Get closer to 21 than the dealer without going over.",
		"Face cards count 10, aces count 1 or 11.",
		"Hit takes a card, Stand ends your turn.",
		"Double doubles your bet for exactly one more card. Split splits a pair.",
		"Blackjack pays 3 to 2. Dealer stands on 17.",
	},
	"Blackjack+": {
		"Blackjack at a full table with Mabel, Duke and Lucky. Pick a mode when you sit down.",
		"Classic: everyone plays their own hand against the dealer. Blackjack pays 3 to 2.",
		"Competitive: no dealer. Everyone antes into one pot and the closest to 21 without busting takes it all. Ties split.",
		"Hit, Stand or Double on your turn. No splits at this table.",
		"Royalty: competitive, but every hand stays face down until the reveal (you only see your own). On a tie the hand with more Jacks, Queens and Kings wins, then whoever wears the crown from the last round. Ace + King is a Royal 21: it beats everything and every other player pays one more ante.",
		"The Mode button switches modes between hands.",
	},
	"Video Poker": {
		"Jacks or Better. Set a bet and Deal to get five cards.",
		"Click the cards you want to keep, then Draw to replace the rest.",
		"A pair of jacks or better pays. The table up top shows every payout.",
	},
	"Three Card Poker": {
		"Use Bots - / + to pick how many bots sit down (up to 6). Everyone antes and gets three cards.",
		"On your turn, Fold or Play by matching your ante. Best hand among those who played takes the pot.",
		"Ranks: straight flush, three of a kind, straight, flush, pair, high card.",
		"Pair Plus is a side bet that pays whenever you hold a pair or better.",
		"Set Bots to 0 for the classic casino version against the dealer (needs queen high to qualify).",
	},
	"Five Card Draw": {
		"Regular poker. Pick 1 to 5 bots, everyone antes and gets five cards.",
		"First bets: Fold, Check / Call, or Bet / Raise (up to three raises a round).",
		"The draw: click up to three cards to swap them for new ones, or stand pat.",
		"Final bets, then the best hand takes the pot.",
		"Hands, best to worst: straight flush, four of a kind, full house, flush, straight, three of a kind, two pair, pair, high card.",
		"Ties split the pot evenly and odd chips are voided.",
	},
	"Baccarat": {
		"Bet on Player, Banker or Tie. The hand closest to 9 wins.",
		"Tens and faces count 0, aces 1. Only the last digit of the total counts.",
		"Third cards are drawn automatically by the house rules.",
	},
	"Casino War": {
		"One card each. High card wins even money, aces are high.",
		"On a tie, Surrender for half your bet back or Go to War by doubling it.",
		"Win or tie the war and the raise pays 1 to 1.",
	},
	"Hi-Lo": {
		"Guess whether the next card is higher or lower. Aces are high.",
		"Each right guess multiplies the pot by the number on the button.",
		"Cash out any time after your first win. A wrong guess loses the pot.",
		"Same rank is a push and you go again.",
	},
	"Red Dog": {
		"Two cards are dealt. You win if the third lands between them.",
		"The tighter the spread, the bigger the payout. Raise to double up.",
		"Consecutive cards push. A pair pays 11 to 1 if the third makes trips.",
	},
	"Watattac": {
		"Three players. Everyone antes, gets two hidden cards, and one card goes in the middle.",
		"Your cards plus the middle card should total exactly 20. Closest takes the pot.",
		"On your turn: Pull a card, Stay, Raise the pot, or Fold. No discards, five cards max.",
		"Every pull costs one ante into the pot. If two hands are equally close, fewer cards wins.",
		"If someone raises, you have to call it to stay in. Use - and + to size your raise.",
		"Number cards are face value, J Q K are 10.",
		"Every card in your hand can be added or subtracted: flip the + / - toggle on it.",
		"An ace counts as 1 or 11, your choice. The middle card always adds.",
		"Your first two cards stay hidden. Every card you pull lands face up for all to see.",
		"Still tied? The pot splits evenly and any chip that can't be split is voided.",
	},
	"Crazy 8s": {
		"You, Mabel and Duke each ante and get five cards. First to empty their hand takes the pot.",
		"On your turn, click a card that matches the top card's suit or rank.",
		"8s are wild: play one any time and pick the suit everyone has to follow.",
		"Nothing fits? Draw one. You can play it if it fits, otherwise pass.",
		"If nobody can move, fewest cards wins. Ties split and odd chips are voided.",
	},
	"Scratch Tickets": {
		"Set the ticket price with the chips and hit Buy Ticket.",
		"Hold the mouse button and rub the nine silver panels to scratch them off.",
		"Find the same amount three times and you win that amount.",
		"Prizes go from your money back up to 1,000 times the ticket price.",
		"Reveal All scratches the rest for you.",
	},
	"Roulette": {
		"Pick a chip, then click numbers or outside bets to place it.",
		"A single number pays 35 to 1. Dozens and columns pay 2 to 1.",
		"Red / Black, Odd / Even and 1-18 / 19-36 pay 1 to 1.",
		"Hit Spin when your bets are down. Rebet repeats your last layout.",
	},
	"Slots": {
		"Set a bet and Spin. Only the center line counts.",
		"Three of a kind pays the amount on the pay table.",
		"Cherries also pay with just one or two on the line.",
	},
	"Craps": {
		"Pass Line: on the first roll 7 or 11 wins, 2, 3 or 12 loses.",
		"Any other number becomes the point. Roll it again before a 7 to win.",
		"Don't Pass is the opposite bet (12 pushes).",
		"Field, Any 7 and Any Craps are one-roll bets.",
	},
	"Online": {
		"Play real people. Join a table from the list, or host your own.",
		"Online games: Texas Hold'em, Five Card Draw, Three Card Poker, and Blackjack+ in Competitive or Royalty mode.",
		"The host starts the game and can change settings or remove players between hands. Everyone seated votes on the blind or ante; the middle vote is played.",
		"The host picks the game, the stakes, the seats and an optional entrance fee, which is paid to the host.",
		"Chips are your own buckaroos, and your card skin and move effect show to everyone.",
		"Luck and upgrades don't work online. If the table is full you wait in line and rotate in between rounds.",
		"Set your name in the Shop. Leaving in the middle of a hand loses what you've put in.",
	},
	"Keno": {
		"Pick 1 to 10 numbers, or use Quick Pick.",
		"20 of the 80 numbers are drawn. The more of yours that hit, the more you win.",
		"The table on the right shows the payouts for your number of picks.",
	},
}

// modal draws a dimmed panel; returns the panel's top y.
func modalPanel(key string, h float64, title string, lines []string) float64 {
	y := (H - h) / 2
	rect(-2000, -2000, 6000, 6000, rgba(0, 0, 0, 150))
	spriteAbs(key, 250, y-6, 780, h+12, func() {
		rrect(256, y, 768, h, 20, rgb(20, 60, 28))
		rrectS(256, y, 768, h, 20, 4, cGold)
		otxtRaw(title, 640, y+50, 44, cGold, 0)
		for i, l := range lines {
			txt(l, 640, y+108+float64(i)*32, 20, cWhite, 0)
		}
	})
	return y
}

func (a *App) drawHelp() {
	var lines []string
	for _, l := range helpText[a.helpOpen] {
		lines = append(lines, wrapText(l, 20, 700)...)
	}
	lines = append(lines, "", "Heads up: leaving for the lobby mid-game forfeits your current bet.")
	h := 190 + float64(len(lines))*32
	y := modalPanel("help|"+a.helpOpen, h, a.helpOpen, lines)
	if a.button("Got it", 540, y+h-84, 200, 58, true) {
		a.helpOpen = ""
	}
}

func (a *App) drawConfirm() {
	if a.wipeAsk {
		y := modalPanel("wipe", 250, "Wipe all data?", []string{"Buckaroos, skins, effects and upgrades all get erased.", "You start over with 500. This can't be undone."})
		if a.button("Cancel", 420, y+170, 200, 58, true) {
			a.confirm, a.wipeAsk = false, false
		} else if a.button("Wipe", 660, y+170, 200, 58, true) {
			a.confirm, a.wipeAsk = false, false
			a.wipe()
		}
		return
	}
	title, key, leave := "Leave the table?", "leave", "Leave"
	if a.quitAsk {
		title, key, leave = "Quit Gamblr?", "quit", "Quit"
	}
	y := modalPanel(key, 250, title, []string{"You're in the middle of a game.", "If you leave now you lose your current bet."})
	if a.button("Stay", 420, y+170, 200, 58, true) {
		a.confirm, a.quitAsk = false, false
	} else if a.button(leave, 660, y+170, 200, 58, true) {
		a.confirm = false
		if a.quitAsk {
			a.save()
			a.quit = true
			return
		}
		a.setScene(a.menu)
	}
}

func (a *App) tryLeave() bool {
	if a.scene.Idle() && !a.busy() {
		return true
	}
	a.confirm, a.quitAsk = true, false
	return false
}

func (a *App) helpButton(title string) {
	if _, ok := helpText[title]; !ok {
		return
	}
	if !a.seen[title] {
		a.seen[title] = true
		a.helpOpen = title
		a.save()
	}
	x := 100 + txtW(title, 32) + 18
	hov := a.hot(x, 26, 36, 36)
	sprite(fmt.Sprint("helpbtn|", hov), x, 26, 36, 36, func() {
		c := rgb(14, 14, 14)
		if hov {
			c = rgb(70, 70, 70)
		}
		circle(18, 18, 17, c)
		ring(18, 18, 16, 2, cWhite)
		txt("?", 18, 18, 22, cWhite, 0)
	})
	if hov && a.click {
		a.helpOpen = title
		sfx("click")
	}
}

// wipe resets the save to a brand-new player. Sound setting is kept.
func (a *App) wipe() {
	a.bal, a.blue, a.lastBal = 500, 500, 500
	a.rsb, a.rsg, a.rret = 0, 0, 0
	a.skin, a.fx, a.luckLv, a.grace = 0, 0, 0, 0
	curSkin, curTable = 0, 0
	a.owned = map[int]bool{0: true}
	a.aug, a.slots, a.pulse, a.goldN, a.crate = [4]int{}, [2]int{-1, -1}, 0, 0, nil
	a.ownedFx = map[int]bool{0: true, 1: true}
	a.seen = map[string]bool{}
	a.parts = nil
	a.save()
	a.say("Data wiped - fresh start")
}
