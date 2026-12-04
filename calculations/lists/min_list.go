package lists

// Erwartet eine Liste von Zahlen und gibt das Minimum zurück.
// Wenn die Liste leer ist, wird 0 zurückgegeben.
func MinList(nums []int) int {
	i := 0
	k := 0
	if len(nums) == 0 {
		return k
	}
	for i < len(nums) {
		if k == 0 {
			k = nums[i]
		} else if nums[i] < k {
			k = nums[i]
		}
		i++
	}
	return k
}
