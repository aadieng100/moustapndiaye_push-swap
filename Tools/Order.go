package Tools

func IsOrderer(tab []int) bool {
	if len(tab) == 0 {
		return true
	}
	for i := 0; i < len(tab)-1; i++ {
		if tab[i] > tab[i+1] {
			return false
		}
	}
	return true
}
