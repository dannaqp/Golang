package main

import (
	"errors"
	"fmt"
)

func calcularMax(nums []int, ch chan<- int) {
	max := nums[0]
	for _, num := range nums {
		if num > max {
			max = num
		}
	}
	ch <- max
}

func calcularProd(nums []int, ch chan<- int) {
	producto := 1
	for _, num := range nums {
		producto *= num
	}
	ch <- producto
}

func contarPares(nums []int, ch chan<- int) {
	pares := 0
	for _, num := range nums {
		if num%2 == 0 {
			pares++
		}
	}
	ch <- pares
}

func validarEntrada(valor int, errScan error) error {
	if errScan != nil {
		return errors.New("El valor ingresado no es valido, ingrese un valor numerico")
	}
	if valor <= 0 {
		return fmt.Errorf("El valor ingresado no es valido, ingrese un numero mayor a 0")
	}
	return nil
}

func main() {
	var cantidad int
	var basura string

	for {
		fmt.Print("Ingrese la cantidad de numeros que desea agregar a la lista: ")
		_, errScan := fmt.Scan(&cantidad)

		if err := validarEntrada(cantidad, errScan); err != nil {
			fmt.Println("Error:", err)
			if errScan != nil {
				fmt.Scanln(&basura)
			}
			continue
		}
		break
	}

	nums := make([]int, cantidad)
	for i := 0; i < cantidad; i++ {
		for {
			fmt.Println("Ingrese el numero", i+1)
			_, errScan := fmt.Scan(&nums[i])

			if err := validarEntrada(nums[i], errScan); err != nil {
				fmt.Println("Error:", err)
				if errScan != nil {
					fmt.Scanln(&basura)
				}
				continue
			}
			break
		}
	}

	chMax := make(chan int)
	chProd := make(chan int)
	chPares := make(chan int)

	go calcularMax(nums, chMax)
	go calcularProd(nums, chProd)
	go contarPares(nums, chPares)

	max := <-chMax
	prod := <-chProd
	pares := <-chPares

	fmt.Println("Resultados")
	fmt.Println("Lista base:", nums)
	fmt.Println("Numero maximo:", max)
	fmt.Println("Producto de los numeros:", prod)
	fmt.Println("Cantidad de numeros pares:", pares)
}
