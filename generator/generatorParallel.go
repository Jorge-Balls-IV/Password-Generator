package generator

import (
	"crypto/rand"
	"math/big"
	"sync"
)

type Generator struct {
	*Password
	passSlice []byte
	sync.Mutex
}

func NewGen(params *Password) *Generator {
	return &Generator{
		params,
		make([]byte, params.length),
		sync.Mutex{},
	}
}

func (g *Generator) Generate() {
	alreadyWritten := make(map[int]struct{}, g.length)
	done := make(chan struct{})
	g.generatePart("digits", alreadyWritten, done)
	g.generatePart("symbols", alreadyWritten, done)
	g.generatePart("lowerCase", alreadyWritten, done)
	g.generatePart("upperCase", alreadyWritten, done)
	for range 4 {
		<-done
	}
}

func (g *Generator) generatePart(choice string, alreadyWritten map[int]struct{}, done chan<- struct{}) {
	go func() {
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
			g.Lock()
			passwdInd := int(indBig1.Int64())
			if _, ok := alreadyWritten[passwdInd]; ok {
				i--
				g.Unlock()
				continue
			}
			alreadyWritten[passwdInd] = struct{}{}
			g.Unlock()
			indBig2, _ := rand.Int(rand.Reader, big.NewInt(int64(len(g.bank[choice]))))
			byteInd := int(indBig2.Int64())
			g.passSlice[passwdInd] = g.bank[choice][byteInd]
		}
		done <- struct{}{}
	}()
}

func (g *Generator) GetPassword() string {
	return string(g.passSlice)
}
