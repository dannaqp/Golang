package main

import "fmt"

func calcularMax(nums []int, ch chan<- int) {
	max := nums[1]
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

func main() {
	var cantidad int
	fmt.Print("Ingrese la cantidad de numeros que desea agregar a la lista: ")
	fmt.Scan(&cantidad)

	nums := make([]int, cantidad)
	for i := 0; i < cantidad; i++ {
		fmt.Println("Ingrese el numero", i+1)
		fmt.Scan(&nums[i])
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
