package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Student struct {
	Name  string
	Age   int
	Grade string
}

func main() {
	students := []Student{
		{"Alice", 20, "A"},
		{"Bob", 22, "B"},
		{"Charlie", 21, "A"},
	}

	file, err := os.Create("students.json")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	json.NewEncoder(file).Encode(students)
	fmt.Println("Data written to students.json")

	readFile, err := os.Open("students.json")
	if err != nil {
		panic(err)
	}
	defer readFile.Close()

	var decoded []Student
	json.NewDecoder(readFile).Decode(&decoded)

	fmt.Println("Decoded Data:")
	for _, s := range decoded {
		fmt.Printf("%s (%d) - Grade %s\n", s.Name, s.Age, s.Grade)
	}
}
