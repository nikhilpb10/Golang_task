package main

import (
	"fmt"
)

// func main() {
// 	// var a any
// 	// a = 10
// 	// if sqr, err := square(a); err != nil {
// 	// 	fmt.Errorf("not an integer, %w", err)
// 	// } else {
// 	// 	fmt.Printf("%d", sqr)
// 	// }

// 	lowertoUpper()
// 	lowerToUpper()
// }

// func IsNumber(n any) bool {
// 	//type switch
// 	switch n.(type) {
// 	case uint, int, uint8, uint16, uint32, uint64, int8, int16, int32, int64, string, bool:
// 		return true
// 	}
// 	return false
// }

// func square(a any) (any, error) {
// 	// sum := float64(0)
// 	// if reflect.TypeOf(a) != reflect.TypeOf(b) {
// 	// 	return 0, errors.New("a and b are different types")
// 	// }
// 	// if !IsNumber(a) {
// 	// 	return 0, errors.New("input argument is not a number")
// 	// }
// 	switch c := a.(type) {
// 	case int:
// 		return (a.(int) * a.(int)), nil
// 	case uint:
// 		return a.(uint) * a.(uint), nil
// 	case string:

// 		b, err := strconv.ParseFloat(c, 64)
// 		if err != nil {
// 			fmt.Errorf("Not a string", err)
// 			return 0, err
// 		}
// 		return b * b, nil
// 	case bool:
// 		if c {
// 			return 1, nil
// 		} else {
// 			return 0, nil
// 		}
// 	}
// 	return 0, nil
// }

// // Take a lower character string "hello world" and convert it into upperCase

// func lowertoUpper() {
// 	s := "hello world"
// 	var str1 string
// 	for _, v := range s {
// 		str1 = str1 + (strings.ToUpper(string(v)))
// 	}
// 	println(str1)
// }

// func lowerToUpper() {
// 	s := "hello world"
// 	var str1 string
// 	for _, v := range s {
// 		if v >= 'a' && v <= 'z' {
// 			str1 += string(v - 32)
// 		} else {
// 			str1 += string(v)
// 		}
// 	}
// 	println(str1)
// }

// func main() {
// 	arr := [10]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
// 	slice := append(arr[:2], arr[3:]...)
// 	fmt.Println(slice)
// }

// slice := make([]int, 5, 10)
// fill the slice
// 0 ptr
// 1 len --> 10
// 2 cap

// print the slice

// func main() {
// 	slice := make([]int, 5, 10)
// 	ptr := uintptr(unsafe.Pointer(&slice[0]))
// 	*(*uintptr)(unsafe.Pointer(ptr - 8)) = 10
// 	fmt.Println(slice)
// }

// create 4 functions add, sub, mul, div
// create a function greet and sq
// create a map[string]any
// add, sub, mul, div, greet, sq
// assign respectiove function to the map as value
// excute them in a range loop

// func main() {
// 	m1 := make(map[string]any)

// 	m1["add"] = add
// 	m1["sub"] = sub
// 	m1["mul"] = mul
// 	m1["div"] = div
// 	m1["greet"] = greet
// 	m1["sq"] = sq

// 	a,b,c :=

// }

// func add(a, b int) int {
// 	return a + b
// }

// func sub(a, b int) int {
// 	return a - b
// }

// func mul(a, b int) int {
// 	return a * b
// }

// func div(a, b int) int {
// 	return a / b
// }

// func greet() {
// 	fmt.Println("Hello")
// }

// func sq(a, b int) int {
// 	retu

// func execute2(a,b int, funcs ...any){
// 4 funcs of add,sub,mul,div, getSq,cals

// func main() {
// 	execute2(10, 20, func(i1, i2 int) int { return i1 + i2 }, func(i1, i2 int) int { return i2 - i1 }, func(i1, i2 int) int { return i1 * i2 }, func(i1, i2 int) int { return i2 / i1 }, func(i1 int) int { return i1 * i1 })
// }

// func execute2(a, b int, funcs ...any) {
// 	for _, v := range funcs {
// 		switch vf := v.(type) {
// 		case func(int, int) int:
// 			r := vf(a, b)
// 			fmt.Println(r)
// 		case func(int) int:
// 			r := vf(a)
// 			fmt.Println(r)
// 		}

// 	}

// }

// func main() {
// 	var Address struct {
// 		Line, Pincode, Status string
// 		Display               func()
// 	}

// 	Address.Line = "Managlore"
// 	Address.Pincode = "12345"
// 	Address.Status = "Active"

// 	Address.Display = func() {
// 		fmt.Printf("Line: %s\n", Address.Line)
// 		fmt.Printf("Pincode: %s\n", Address.Pincode)
// 		fmt.Printf("Status: %s\n", Address.Status)
// 	}
// 	Address.Display()

// }

type MyMap []int

func main() {
	// slice := []MyMap{
	// 	MyMap{5},
	// 	MyMap{4},
	// 	MyMap{6},
	// }

	slice := make(MyMap, 5)
	slice[0] = 10
	slice[1] = 20
	slice[2] = 5
	slice[3] = 43
	slice[4] = 1
	//slice[4] = MyMap{8}

	fmt.Println("Max is : ", slice.Max())
	fmt.Println("Min is : ", slice.Min())
}

func (m MyMap) Max() int {
	max := m[0]
	for _, v := range m {
		if v > max {
			max = v
		}
	}
	return max
}

func (m MyMap) Min() int {
	min := m[0]
	for _, v := range m {
		if v < min {
			min = v
		}
	}
	return min
}
