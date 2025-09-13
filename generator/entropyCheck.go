package generator

import(
	"github.com/wagslane/go-password-validator"
)

func EntropyCheck(passwd string) float64{
	entropy := passwordvalidator.GetEntropy(passwd)
	return entropy
}