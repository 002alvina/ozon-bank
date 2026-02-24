package shortener

import (
	"strings"
	"testing"
)

func TestHashGeneratorGenerate(t *testing.T) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"

	generator, err := NewHashGenerator(10, alphabet)
	if err != nil {
		t.Fatalf("NewHashGenerator вернул ошибку: %v", err)
	}

	first := generator.Generate("https://example.com/path", 0)
	if len(first) != 10 {
		t.Fatalf("Ожидаемая длина 10, актуальная %d", len(first))
	}

	for _, symbol := range first {
		if !strings.ContainsRune(alphabet, symbol) {
			t.Fatalf("Символа %q нет в алфавита", symbol)
		}
	}

	second := generator.Generate("https://example.com/path", 0)
	if first != second {
		t.Fatalf("Результаты не совпадают, первый: %q и второй: %q", first, second)
	}

	withRetry := generator.Generate("https://example.com/path", 1)
	if first == withRetry {
		t.Fatalf("Ожидаемый результат после повторный попытки должен отличаться")
	}
}

func TestNewHashGeneratorValidation(t *testing.T) {
	tests := []struct {
		name     string
		length   int
		alphabet string
	}{
		{name: "Нулевая длина", length: 0, alphabet: "abc"},
		{name: "Недостаточный алфавит", length: 10, alphabet: "a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewHashGenerator(tt.length, tt.alphabet)
			if err == nil {
				t.Fatalf("Ожидалась ошибка валидации")
			}
		})
	}
}
