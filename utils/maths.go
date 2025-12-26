package utils

func Mod[T int | int64](a, n T) T {
	return ((a % n) + n) % n
}

func Abs[T int | int64](a T) T {
	if a < 0 {
		return -a
	}
	return a
}