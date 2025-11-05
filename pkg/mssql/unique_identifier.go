package mssql

import (
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

const (
	UUIDLength       = 16
	UUIDStringLenght = 36
)

type UniqueIdentifier [16]byte

func NewUniqueIdentifier(str any) (UniqueIdentifier, error) {
	mssql := UniqueIdentifier{}
	err := mssql.Scan(&str)

	if err != nil {
		return UniqueIdentifier{}, fmt.Errorf("error parsing unique identifier %q: %w", str, err)
	}

	return mssql, nil
}

func (identifier *UniqueIdentifier) Scan(value interface{}) error {
	reverse := func(b []byte) {
		for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
			b[i], b[j] = b[j], b[i]
		}
	}

	switch vt := value.(type) {
	case []byte:
		if len(vt) != UUIDLength {
			return errors.New("mssql: invalid UniqueIdentifier length")
		}

		var raw UniqueIdentifier

		copy(raw[:], vt)

		reverse(raw[0:4])
		reverse(raw[4:6])
		reverse(raw[6:8])
		*identifier = raw

		return nil
	case string:
		if len(vt) != UUIDStringLenght {
			return errors.New("mssql: invalid UniqueIdentifier string length")
		}

		byteValue := []byte(vt)
		for i, symbol := range byteValue {
			switch symbol {
			case '-':
				byteValue = append(byteValue[:i], byteValue[i+1:]...)
			default:
				continue
			}
		}

		_, err := hex.Decode(identifier[:], byteValue)

		return fmt.Errorf("hex.Decode: %w", err)
	default:
		return fmt.Errorf("mssql: cannot convert %T to UniqueIdentifier", value)
	}
}

func (identifier UniqueIdentifier) Value() (driver.Value, error) {
	reverse := func(b []byte) {
		for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
			b[i], b[j] = b[j], b[i]
		}
	}

	raw := make([]byte, len(identifier))
	copy(raw, identifier[:])

	reverse(raw[0:4])
	reverse(raw[4:6])
	reverse(raw[6:8])

	return raw, nil
}

func (identifier UniqueIdentifier) String() string {
	return fmt.Sprintf("%X-%X-%X-%X-%X", identifier[0:4],
		identifier[4:6], identifier[6:8], identifier[8:10], identifier[10:])
}

func (identifier UniqueIdentifier) MarshalText() ([]byte, error) {
	text := []byte(identifier.String())

	return text, nil
}

func (identifier *UniqueIdentifier) UnmarshalJSON(b []byte) error {
	// remove quotes.
	input := strings.Trim(string(b), `"`)
	// decode.
	bytes, err := hex.DecodeString(
		strings.ReplaceAll(input, "-", ""))

	if err != nil {
		return fmt.Errorf("hex.DecodeString: %w", err)
	}
	// Copy the bytes to the UniqueIdentifier.
	copy(identifier[:], bytes)

	return nil
}
