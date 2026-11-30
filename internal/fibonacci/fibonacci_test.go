package fibonacci_test

import (
	"math"
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/stanivanovbg/sidero-fibonacci/internal/fibonacci"
)

func TestSequence(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		expected []int64
		n        int
	}{
		{name: "zero", n: 0, expected: []int64{}},
		{name: "one", n: 1, expected: []int64{0}},
		{name: "two", n: 2, expected: []int64{0, 1}},
		{name: "five", n: 5, expected: []int64{0, 1, 1, 2, 3}},
		{name: "ten", n: 10, expected: []int64{0, 1, 1, 2, 3, 5, 8, 13, 21, 34}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			seq, err := fibonacci.Sequence(test.n)
			require.NoError(t, err)
			require.NotNil(t, seq)

			actual := make([]int64, len(seq))

			for i, v := range seq {
				require.True(t, v.IsInt64())

				actual[i] = v.Int64()
			}

			assert.Equal(t, test.expected, actual)
		})
	}
}

func TestSequenceNegative(t *testing.T) {
	t.Parallel()

	for _, n := range []int{-1, -5, math.MinInt} {
		seq, err := fibonacci.Sequence(n)
		require.ErrorIs(t, err, fibonacci.ErrNegativeCount)
		assert.Nil(t, seq)
	}
}

// TestSequenceBeyondUint64 checks the values around the point where a fixed-size
// integer would overflow: F(93) is the last one that fits into uint64.
func TestSequenceBeyondUint64(t *testing.T) {
	t.Parallel()

	seq, err := fibonacci.Sequence(101)
	require.NoError(t, err)
	require.Len(t, seq, 101)

	maxUint64 := new(big.Int).SetUint64(math.MaxUint64)

	assert.Equal(t, "12200160415121876738", seq[93].String())
	assert.Equal(t, -1, seq[93].Cmp(maxUint64))

	assert.Equal(t, "19740274219868223167", seq[94].String())
	assert.Equal(t, 1, seq[94].Cmp(maxUint64))

	assert.Equal(t, "354224848179261915075", seq[100].String())
}
