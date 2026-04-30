package utils

// HashDiff hash diff compare
func HashDiff(arr1, arr2 []string) (diff bool, arrRes1, arrRes2 []string) {
	if len(arr1) == 0 {
		return true, make([]string, 0), arr2
	}
	if len(arr2) == 0 {
		return true, arr1, make([]string, 0)
	}

	arr1Map := make(map[string]struct{}, len(arr1))
	arr2Map := make(map[string]struct{}, len(arr2))

	for _, item := range arr1 {
		arr1Map[item] = struct{}{}
	}

	for _, item := range arr2 {
		arr2Map[item] = struct{}{}
	}

	for arr1Item := range arr1Map {
		if _, exist := arr2Map[arr1Item]; !exist {
			arrRes1 = append(arrRes1, arr1Item)
		}

	}
	for arr2Item := range arr2Map {
		if _, exist := arr1Map[arr2Item]; !exist {
			arrRes2 = append(arrRes2, arr2Item)
		}

	}
	if len(arrRes1) == 0 && len(arrRes2) == 0 {
		return false, nil, nil
	}

	return true, arrRes1, arrRes2
}

/*
func DiffStruce(t1, t2 []any) {
	value1 := reflect.ValueOf(t1)
	value2 := reflect.ValueOf(t2)
	if value1 != value2 {
		log.Println("------------------", value1, value2)
	}
}*/
