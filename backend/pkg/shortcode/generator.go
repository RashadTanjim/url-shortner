package shortcode

import (
	"crypto/rand"
	"math/big"
)

const charset = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Generate returns a random base62 short code of requested length.
func Generate(length int) (string, error) {
	if length <= 0 {
		length = 7
	}

	output := make([]byte, length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		output[i] = charset[n.Int64()]
	}

	return string(output), nil
}
