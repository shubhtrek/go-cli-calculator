package main

import (
	"bufio"
	calculator "cli-cal/Calculator"
	"fmt"
	"os"
	"strings"
)

func main() {

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("🧮 Simple Go CLI Calculator")
	fmt.Println("Type 'exit' anytime to quit")
	fmt.Println("---------------------------")

	for {
		fmt.Print("\nEnter first number: ")
		input1, _ := reader.ReadString('\n')
		input1 = strings.TrimSpace(input1)

		if input1 == "exit" {
			fmt.Println("👋 Exiting calculator...")
			break
		}

		var num1 float64
		_, err := fmt.Sscan(input1, &num1)
		if err != nil {
			fmt.Println("❌ Invalid number")
			continue
		}
		fmt.Print("Enter operator (+, -, *, /): ")
		op, _ := reader.ReadString('\n')
		op = strings.TrimSpace(op)

		if op == "exit" {
			fmt.Println("👋 Exiting calculator...")
			break
		}

		fmt.Print("Enter second number: ")
		input2, _ := reader.ReadString('\n')
		input2 = strings.TrimSpace(input2)

		if input2 == "exit" {
			fmt.Println("👋 Exiting calculator...")
			break
		}

		var num2 float64
		_, err = fmt.Sscan(input2, &num2)
		if err != nil {
			fmt.Println("❌ Invalid number")
			continue
		}

		result, err := calculator.Calculate(num1, num2, op)
		if err != nil {
			fmt.Println("❌ Error:", err.Error())
			continue
		}

		fmt.Println("-----------------------------")
		fmt.Printf("✅ Result: %.2f\n", result)
		fmt.Println("-----------------------------")
	}

}
