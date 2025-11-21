package my_logic

import (
	"errors"
)

func Logic(a, b int) myresponse {
	if a < 0 || b < 0 {
		err := errors.New("Integers should be positive")
		return myresponse{-1, err}
	}
	if b != 0 {
		return Logic(a+1, b-1)
	}
	return myresponse{a, nil}
}
