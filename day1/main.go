package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	var name string = "Anand"
	age := 20
	height := 5.10

	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
	fmt.Println("Height:", height)

	result := add(10, 20)
	fmt.Println(result)

	numbers := []int{1, 2, 3, 4, 5}
	numbers = append(numbers, 6)
	fmt.Println(numbers)

	student := map[string]string{
		"name": "Anand",
		"age":  "20",
	}
	fmt.Println(student["name"])

	u := User{Name: "Anand", Age: 20}
	fmt.Println(u.Name, u.Age)

}

func add(a int, b int) int {
	return a + b

}
