package main

import (
	"bufio"
	"fmt"
	"os"
	"password_generator/generator"
)

func main() {
	pass, err := generator.NewPassword()
	if err != nil {
		fmt.Println(err.Error())
		fmt.Print("Нажмите Enter для выхода из приложения...")
		bufio.NewScanner(os.Stdin).Scan()
		os.Exit(1)
	}

	gen := generator.NewGenSimple(pass)

	gen.GenerateSimple()
	passwd := gen.GetPassword()
	fmt.Println(passwd)
	entropy := generator.EntropyCheck(passwd)
	fmt.Printf("Энтропия пароля (> 80 бит - сильный пароль): %.3f\n", entropy)
	fmt.Print("Нажмите Enter для выхода из приложения...")
	bufio.NewScanner(os.Stdin).Scan()
}
