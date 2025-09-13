package generator

import (
	"fmt"
	"testing"
)

func BenchmarkGenerate(b *testing.B) {
	psswds := []*Password{
		&Password{16, 4, 4, 3, 5, dictionary{
			"lowerCase": []byte(lowerCase),
			"upperCase": []byte(upperCase),
			"digits":    []byte(digits),
			"symbols":   []byte(symbols),
		}},
		&Password{20, 4, 4, 3, 5, dictionary{
			"lowerCase": []byte(lowerCase),
			"upperCase": []byte(upperCase),
			"digits":    []byte(digits),
			"symbols":   []byte(symbols),
		}},
		&Password{12, 3, 2, 3, 3, dictionary{
			"lowerCase": []byte(lowerCase),
			"upperCase": []byte(upperCase),
			"digits":    []byte(digits),
			"symbols":   []byte(symbols),
		}},
	}
	for i := range psswds {
		gen := NewGen(psswds[i])
		name := fmt.Sprintf("Length %d", psswds[i].length)
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				gen.Generate()
			}
		})
	}
}

func BenchmarkGenerateSimple(b *testing.B) {
	psswds := []*Password{
		&Password{16, 4, 4, 3, 5, dictionary{
			"lowerCase": []byte(lowerCase),
			"upperCase": []byte(upperCase),
			"digits":    []byte(digits),
			"symbols":   []byte(symbols),
		}},
		&Password{20, 4, 4, 3, 5, dictionary{
			"lowerCase": []byte(lowerCase),
			"upperCase": []byte(upperCase),
			"digits":    []byte(digits),
			"symbols":   []byte(symbols),
		}},
		&Password{12, 3, 2, 3, 3, dictionary{
			"lowerCase": []byte(lowerCase),
			"upperCase": []byte(upperCase),
			"digits":    []byte(digits),
			"symbols":   []byte(symbols),
		}},
	}
	for i := range psswds {
		gen := NewGenSimple(psswds[i])
		name := fmt.Sprintf("Length %d", psswds[i].length)
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				gen.GenerateSimple()
			}
		})
	}
}
