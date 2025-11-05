package utils

import (
	"fmt"
	"strconv"
)

func StringToInt32(s string) (int32, error) {
	i, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("parse to int32: %w", err)
	}

	return int32(i), nil
}

func StringToInt64(s string) (int64, error) {
	i, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse to int64: %w", err)
	}

	return i, nil
}

func BoolToSmallInt(b bool) int8 {
	if b {
		return 1
	}

	return 0
}
