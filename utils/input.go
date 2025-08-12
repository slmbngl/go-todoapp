package utils

import (
	"TodoApp/models"
	"fmt"
	"strconv"
)

func GetIntInput(prompt string) int {
	var input string
	fmt.Print(prompt)
	fmt.Scanln(&input)
	number, err := strconv.Atoi(input)
	if err != nil {
		panic(err)
	}
	return number
}

func CreateWithScan() models.Models {
	var id string
	var title string
	var exp string
	var status byte
	fmt.Print("Görev Numarası:")
	fmt.Scanln(&id)
	number, err := strconv.Atoi(id)
	if err != nil {
		panic(err)
	}
	fmt.Print("Görev Başlığı:")
	fmt.Scanln(&title)
	fmt.Print("Görev Açıklaması:")
	fmt.Scanln(&exp)
	fmt.Print("Görev Durumu:")
	fmt.Scanln(&status)

	newTodo := models.Models{
		ID:          number,
		Title:       title,
		Explanation: exp,
		Status:      status,
	}
	return newTodo
}

func UpdateWithScan() models.Models {
	var id string
	var title string
	var exp string
	var status byte
	fmt.Println("Güncellenecek Görevin Numarası:")
	fmt.Scanln(&id)
	number, err := strconv.Atoi(id)
	if err != nil {
		panic(err)
	}
	fmt.Println("Görev Başlığı:")
	fmt.Scanln(&title)
	fmt.Println("Görev Açıklaması:")
	fmt.Scanln(&exp)
	fmt.Println("Görev Durumu:")
	fmt.Scanln(&status)

	newTodo := models.Models{
		ID:          number,
		Title:       title,
		Explanation: exp,
		Status:      status,
	}
	return newTodo
}
