package my_logic

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// t.helper()
// Tells the testing framework that
// the current function is a helper function and
// should not be included in error reports

// Helper function
func assertLogic(t *testing.T, num1 int, num2 int, expected myresponse) {
	t.Helper() // marks this as a test helper for cleaner failure output

	actual := Logic(num1, num2)
	assert.Equal(t, expected.value, actual.value) // continue, non-fatal
}

type mytest struct {
	num1     int
	num2     int
	expected myresponse
}

func TestMyLogic(t *testing.T) {
	var tests = []mytest{
		{
			num1:     1,
			num2:     5,
			expected: myresponse{6, nil},
		},
		{
			num1:     30,
			num2:     40,
			expected: myresponse{70, nil},
		},
		{
			num1:     -10,
			num2:     -10,
			expected: myresponse{-1, errors.New("Integers should be positive")},
		},
	}

	for _, test := range tests {
		t.Run("valid response", func(t *testing.T) {
			assertLogic(t, test.num1, test.num2, test.expected)
		})
	}
}
