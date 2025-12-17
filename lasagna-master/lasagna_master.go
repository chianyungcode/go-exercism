package lasagna

// TODO: define the 'PreparationTime()' function
func PreparationTime(ingredients []string, preparationTimePerLayer int) int {
	if preparationTimePerLayer > 0 {
		return len(ingredients) * preparationTimePerLayer
	} else {
		return len(ingredients) * 2
	}
}

// TODO: define the 'Quantities()' function
func Quantities(layers []string) (noodles int, sauce float64) {
	noodleCount := 0
	sauceCount := 0

	for _, n := range layers {
		if n == "noodles" {
			noodleCount++
		}
	}

	for _, s := range layers {
		if s == "sauce" {
			sauceCount++
		}
	}

	gramsOfNoodles := noodleCount * 50
	litersOfSauce := float64(sauceCount) * 0.2

	return gramsOfNoodles, litersOfSauce
}

// Alternative for func Quantities above
func QuantitiesAlternative(layers []string) (noodles int, sauce float64) {
	for _, layer := range layers {
		switch layer {
		case "noodles":
			noodles += 50

		case "sauce":
			sauce += 0.2
		}
	}

	return noodles, sauce
}

// TODO: define the 'AddSecretIngredient()' function
func AddSecretIngredient(friendList, myList []string) {
	for i, value := range myList {
		if value == "?" {
			myList[i] = friendList[len(friendList)-1]
		}
	}
}

// TODO: define the 'ScaleRecipe()' function
func ScaleRecipe(quantities []float64, amount int) []float64 {
	copyOfRecipe := make([]float64, len(quantities))

	for i, value := range quantities {
		copyOfRecipe[i] = value * (float64(amount) / 2)
	}

	return copyOfRecipe
}

// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
