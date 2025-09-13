package generator

import (
	"crypto/rand"
	"math/big"
)

type GeneratorSimple struct {
	*Password
	passSlice []byte
}

func NewGenSimple(params *Password) *GeneratorSimple {
	return &GeneratorSimple{
		params,
		make([]byte, params.length),
	}
}

func (g *GeneratorSimple) GenerateSimple() {
	alreadyWritten := make(map[int]struct{}, g.length)
	g.generatePartSimple("digits", alreadyWritten)
	g.generatePartSimple("symbols", alreadyWritten)
	g.generatePartSimple("lowerCase", alreadyWritten)
	g.generatePartSimple("upperCase", alreadyWritten)
}

func (g *GeneratorSimple) generatePartSimple(choice string, alreadyWritten map[int]struct{}) {
	fieldLength := 0
	switch choice {
	case "digits":
		fieldLength = g.digits
	case "symbols":
		fieldLength = g.symbols
	case "lowerCase":
		fieldLength = g.lowerCase
	case "upperCase":
		fieldLength = g.upperCase
	}

	for i := 0; i < fieldLength; i++ {
		indBig1, _ := rand.Int(rand.Reader, big.NewInt(int64(len(g.passSlice))))
		passwdInd := int(indBig1.Int64())
		if _, ok := alreadyWritten[passwdInd]; ok {
			i--
			continue
		}
		alreadyWritten[passwdInd] = struct{}{}
		indBig2, _ := rand.Int(rand.Reader, big.NewInt(int64(len(g.bank[choice]))))
		byteInd := int(indBig2.Int64())
		g.passSlice[passwdInd] = g.bank[choice][byteInd]
	}
}

func (g *GeneratorSimple) GetPassword() string {
	return string(g.passSlice)
}
