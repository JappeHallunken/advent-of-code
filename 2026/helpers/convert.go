package helpers

import "strconv"


func ConvertStringSliceToIntSlice(s []string) ([]int, error) {
	var intSlice []int
	for _, str := range s {
		num, err := strconv.Atoi(str)
		if err != nil {
			return nil, err
		}
		intSlice = append(intSlice, num)
	}
	return intSlice, nil
}
