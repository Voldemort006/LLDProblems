package utils

import "strconv"

func GetTransferInventoryLock(id1, id2 int) string {
	if id1 < id2 {
		return strconv.Itoa(id1) + "_" + strconv.Itoa(id2)
	}

	return strconv.Itoa(id2) + "_" + strconv.Itoa(id1)
}
