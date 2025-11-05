package uznull

import "github.com/guregu/null/v5"

func IntFromBool(b bool) null.Int16 {
	if b {
		return null.Int16From(1)
	}

	return null.Int16From(0)
}
