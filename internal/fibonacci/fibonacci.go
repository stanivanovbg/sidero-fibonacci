package fibonacci

import (
	"errors"
	"math/big"
)

// ErrNegativeCount is returned when a negative number of values is requested.
var ErrNegativeCount = errors.New("count must not be negative")

// Sequence returns the first n Fibonacci numbers, starting from 0.
//
// Values are arbitrary precision, so the result is exact for any n. Memory and CPU
// grow with n and the function sets no upper bound: callers must limit n themselves.
func Sequence(n int) ([]*big.Int, error) {
	if n < 0 {
		return nil, ErrNegativeCount
	}

	seq := make([]*big.Int, n)

	for i := range seq {
		switch i {
		case 0:
			seq[i] = big.NewInt(0)
		case 1:
			seq[i] = big.NewInt(1)
		default:
			seq[i] = new(big.Int).Add(seq[i-1], seq[i-2])
		}
	}

	return seq, nil
}
