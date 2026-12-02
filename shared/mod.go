package shared

func Mod(a, m int) int {
	return ((a % m) + m) % m
}
