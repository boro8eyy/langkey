package utils

func ReverseMap[F comparable, T comparable](m map[F]T) map[T]F {
	n := make(map[T]F, len(m))
	for k, v := range m {
		n[v] = k
	}
	return n
}
