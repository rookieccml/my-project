package main

import "fmt"

func main() {
	a := 1
	b := 2
	c := 3
	fmt.Println("a = ", a, ", b = ", b, ", c = ", c)
	fmt.Printf("a = %d, b = %d c = %d\n", a, b, c)
	i, j := 10, 20
	var T int
	//_匿名变量，丢弃数据不处理。匿名变量配合函数返回值使用，才有优势
	T, _ = i, j
	fmt.Println("T = ", T)

	var hello byte //声明字符类型
	hello = 97
	fmt.Println("hello = ", hello)    //打印出来的是97
	fmt.Printf("hello = %c\n", hello) //格式化输出，%c是以字符方式打印，打印的结果是a

	hello = 'a' //字符 ''单引号
	fmt.Println("hello = ", hello)
	// 使用Println打印的还是97
	/*
		fmt.Println默认会按照整数的形式打印出该变量的值，而不是将其解释为字符。
		因此，即使您后来将hello赋值为'a'，fmt.Println("hello = ", hello)仍然会打印出97。
		因为hello是byte类型，而fmt.Println对于byte类型的值默认采用整数表示。
	*/
	fmt.Printf("hello = %d, hello = %c\n", hello, hello) // 97， a
	//大小写相互转换，在ascii表中，大小写相差32，小写大
	fmt.Printf("大写 = %d, 小写 = %d\n", 'A', 'a') //65, 97
	fmt.Printf("大写转小写 = %c\n", 'A'+32)         //a
	fmt.Printf("小写转大写 = %c\n", 'a'-32)         //A
}
