package main

// func main() {
// 	r := NewRect(10, 20).SetBr(10).SetBG(2)
// 	println(r)
// }

// type Area struct {
// 	L, B float64
// }

// func NewRect(l, b float64) *Area {
// 	return &Area{L: l, B: b}
// }

// func (c *Area) SetBr(d int) *Area {
// 	return c
// }

// func (c *Area) SetBG(d int) *Area {

// 	return c
// }

func main() {
	str := "Nikhil"

	i := 0
loop:
	defer func() {
		if i < len(str) {
			println(str[i])
		}
	}()
	if i < len(str) {
		i++
		println(i)
		goto loop
	}
}

// Q3. is the file is not created panic it, then recover it and call it again

// func main() {
// 	defer func() {
// 		if r := recover(); r != nil {
// 			println("Recovered from panic")
// 			file, err := os.OpenFile("filename", os.O_CREATE|os.O_RDWR, 0644)
// 			if err != nil {
// 				fmt.Println("Failed to create file:", err)
// 				return
// 			}
// 			defer file.Close()
// 		}
// 	}()

// 	_, err := Write("filename", []byte("Hello"))
// 	if err != nil {
// 		fmt.Println("Error:", err)
// 	}
// }

// func Write(filename string, data []byte) (int, error) {
// 	_, err := os.Stat(filename)
// 	if err != nil {
// 		panic("File not found")
// 	}
// 	file, err := os.OpenFile(filename, os.O_RDWR, 0644)
// 	if err != nil {
// 		return 0, err
// 	}
// 	defer file.Close()
// 	return file.Write(data)
// }
