package generator

import (
	"bufio"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

type Password struct {
	length    int
	digits    int
	symbols   int
	lowerCase int
	upperCase int
	bank      dictionary
}

func NewPassword() (*Password, error) {
	var err error
	password := &Password{}
	password.length, password.digits, password.symbols, err = askForParam()
	if err != nil {
		return nil, fmt.Errorf("askForParam: %w", err)
	}
	if password.digits+password.symbols > password.length {
		return nil, errWrongSum
	}

	residue := password.length - password.symbols - password.digits
	if residue > 2 {
		password.lowerCase = rand.IntN(residue-1) + 1
		password.upperCase = residue - password.lowerCase
	} else {
		password.lowerCase = residue
	}

	password.bank = dictionary{
		"lowerCase": []byte(lowerCase),
		"upperCase": []byte(upperCase),
		"digits":    []byte(digits),
		"symbols":   []byte(symbols),
	}
	return password, nil
}

func askForParam() (length, digits, symbols int, err error) {
	fmt.Print("Введите параметры пароля через пробелы (общая длина/кол-во цифр/кол-во символов): ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	params := strings.Fields(scanner.Text())
	var err1, err2, err3 error
	length, err1 = strconv.Atoi(params[0])
	digits, err2 = strconv.Atoi(params[1])
	symbols, err3 = strconv.Atoi(params[2])
	err = errors.Join(err1, err2, err3)
	if err != nil {
		return 0, 0, 0, errNotInt
	}
	return length, digits, symbols, nil
}
