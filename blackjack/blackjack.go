package blackjack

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
	case "ten", "jack", "queen", "king":
		return 10
	default:
		return 0
	}
}

func isBlackjack(card1, card2 string) bool {
	return (ParseCard(card1) + ParseCard(card2)) == 21
}

func isFaceOrAce(card string) bool {
	return card == "ace" || card == "ten" || card == "jack" || card == "queen" || card == "king"
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealer string) string {
	switch true {
	case card1 == "ace" && card2 == "ace":
		return "P"

	case isBlackjack(card1, card2):
		if isFaceOrAce(dealer) {
			return "S"
		}
		return "W"

	case (ParseCard(card1)+ParseCard(card2)) >= 17 && (ParseCard(card1)+ParseCard(card2)) <= 20:
		return "S"

	case (ParseCard(card1)+ParseCard(card2)) >= 12 && (ParseCard(card1)+ParseCard(card2)) <= 16:
		if ParseCard(dealer) >= 7 {
			return "H"
		}
		return "S"

	case (ParseCard(card1) + ParseCard(card2)) <= 11:
		return "H"
	}

	return "S" // fallback
}
