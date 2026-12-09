package blackjack

var winOptions = map[string]string{
	"Stand": "S",
	"Hit":   "H",
	"Split": "P",
	"Win":   "W",
}

func main() {
	FirstTurn("ace", "jack", "ace")
}

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	switch card {
	case "ace":
		return 11
	case "two":
		return 2
	case "three":
		return 3
	case "four":
		return 4
	case "five":
		return 5
	case "six":
		return 6
	case "seven":
		return 7
	case "eight":
		return 8
	case "nine":
		return 9
	case "ten":
		return 10
	case "jack":
		return 10
	case "queen":
		return 10
	case "king":
		return 10

	default:
		return 0
	}
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {

	parsedCard1 := ParseCard(card1)
	parsedCard2 := ParseCard(card2)
	parsedDelaerCard := ParseCard(dealerCard)

	if parsedCard1 == 11 && parsedCard2 == 11 {
		return winOptions["Split"]
	}

	if (parsedCard1 + parsedCard2) == 21 {

		if parsedDelaerCard >= 10 {
			return winOptions["Stand"]
		}

		return winOptions["Win"]
	}

	if (parsedCard1+parsedCard2) >= 17 && (parsedCard1+parsedCard2) <= 20 {
		return winOptions["Stand"]
	}

	if (parsedCard1+parsedCard2) >= 12 && (parsedCard1+parsedCard2) <= 16 {

		if parsedDelaerCard >= 7 {
			return winOptions["Hit"]
		}

		return winOptions["Stand"]
	}

	if (parsedCard1 + parsedCard2) <= 11 {
		return winOptions["Hit"]
	}

	return ""
}
