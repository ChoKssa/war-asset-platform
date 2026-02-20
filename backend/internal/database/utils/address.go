package utils

func EqualAddr(a, b string) bool {
	return ToLowerHex(a) == ToLowerHex(b)
}

func ToLowerHex(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'F' {
			b[i] = b[i] + 32
		}
	}
	return string(b)
}
