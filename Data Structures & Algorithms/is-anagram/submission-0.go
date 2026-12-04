import (
	"slices"
)
func isAnagram(s string, t string) bool {
	as := convertAsc(s)
	at := convertAsc(t)
	return as == at
}

func convertAsc(s string) string {
	ls := strings.ToLower(s)
	rs := []rune(ls)
	slices.Sort(rs)
	return string(rs)
}
