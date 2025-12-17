package interest

import "math"

// InterestRate returns the interest rate for the provided balance.
func InterestRate(balance float64) float32 {
	switch {
	case balance < 0:
		return 3.213
	case balance < 1000:
		return 0.5
	case balance < 5000:
		return 1.621
	}
	return 2.475
}

// Interest calculates the interest for the provided balance.
func Interest(balance float64) float64 {
	switch {
	case balance < 0:
		return 0.03213 * balance
	case balance < 1000:
		return 0.005 * balance
	case balance < 5000:
		return 0.01621 * balance
	}
	return 0.02475 * balance
}

// AnnualBalanceUpdate calculates the annual balance update, taking into account the interest rate.
func AnnualBalanceUpdate(balance float64) float64 {
	var rate float64

	switch {
	case balance < 0:
		rate = 0.03213
	case balance < 1000:
		rate = 0.005
	case balance < 5000:
		rate = 0.01621
	default:
		rate = 0.02475
	}

	return balance + balance*rate
}

// YearsBeforeDesiredBalance calculates the minimum number of years required to reach the desired balance.

func YearsBeforeDesiredBalance(balance, targetBalance float64) int {
	var years int
	const epsilon = 1e-12

	for balance < targetBalance && math.Abs(balance-targetBalance) > epsilon {
		var rate float64

		switch {
		case balance < 0:
			rate = 0.03213
		case balance < 1000:
			rate = 0.005
		case balance < 5000:
			rate = 0.01621
		default:
			rate = 0.02475
		}

		balance += balance * rate
		// balance = math.Round(balance*1e12) / 1e12

		years++
	}

	return years
}
