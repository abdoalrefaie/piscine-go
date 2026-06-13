package piscine

// Enigma performs a complex circular swap of values through multiple pointer levels.
// The values are rotated as: c -> d -> b -> a -> c.
func Enigma(a ***int, b *int, c *******int, d ****int) {
	*******c, ***a, ****d, *b = ***a, *b, *******c, ****d
}
