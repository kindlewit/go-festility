package utils

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomHash(t *testing.T) {
	t.Run("non-positive sizes return an empty hash", func(t *testing.T) {
		assert.Empty(t, GenerateRandomHash(0))
		assert.Empty(t, GenerateRandomHash(-1))
	})

	t.Run("size specifies the number of random bytes", func(t *testing.T) {
		for _, size := range []int{1, 32} {
			hash := GenerateRandomHash(size)
			decoded, err := hex.DecodeString(hash)
			assert.NoError(t, err)
			assert.Len(t, decoded, size)
		}
	})

	t.Run("successive hashes differ", func(t *testing.T) {
		assert.NotEqual(t, GenerateRandomHash(32), GenerateRandomHash(32))
	})
}
