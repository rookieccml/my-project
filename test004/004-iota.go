package main

import "fmt"

func main() {
	//iota 常量自动生成器， 每个一行，自动累加1
	//iota 给常量赋值使用
	const (
		a = iota //0
		b = iota //1
		c = iota //2
	)
	fmt.Printf("a = %d, b = %d, c = %d\n", a, b, c)
	//这是第二个const，遇到下一个const时会自动重置为0
	const d = iota //0
	fmt.Printf("d = %d\n", d)

	//可以只写一个iota
	const (
		a1 = iota //0
		b1        //1
		c1        //2
	)
	fmt.Printf("a1 = %d, b1 = %d, c1 = %d\n", a1, b1, c1)

	const (
		j          = iota             //0
		k1, k2, k3 = iota, iota, iota //k1, k2, k3都会是1
		l          = iota             //2
	)
	fmt.Printf("j = %d, k1 = %d, k2 = %d, k3 = %d, l = %d\n", j, k1, k2, k3, l)
}
