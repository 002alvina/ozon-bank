package shortener

import (
	"crypto/sha256"
	"fmt"
)

type HashGenerator struct {
	length   int
	alphabet []byte
}

func NewHashGenerator(length int, alphabet string) (*HashGenerator, error) {
	if length <= 0 {
		return nil, fmt.Errorf("Длина хеша должна быть > 0")
	}

	if len(alphabet) < 2 {
		return nil, fmt.Errorf("Алфавит должен состоять минимум из 2х символов")
	}

	return &HashGenerator{
		length:   length,
		alphabet: []byte(alphabet),
	}, nil
}

func (g *HashGenerator) Generate(input string, attempt int) string {
	payload := input
	if attempt > 0 {
		payload = fmt.Sprintf("%s#%d", input, attempt)
	}

	hash := sha256.Sum256([]byte(payload))

	code := make([]byte, g.length)
	for i := 0; i < g.length; i++ {
		code[i] = g.alphabet[int(hash[i])%len(g.alphabet)]
	}

	return string(code)
}
