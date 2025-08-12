package storage

import (
	"TodoApp/models"
	"fmt"
	"os"
)

var todos []models.Models

func Create(id int, title string, exp string, status byte) models.Models {
	return models.Models{
		ID:          id,
		Title:       title,
		Explanation: exp,
		Status:      status,
	}
}

func Add(todo models.Models) {
	todos = append(todos, todo)
}

func GetAll() []models.Models {
	return todos
}

func Update(id int, newTitle string, newExplanation string, newStatus byte) bool {
	for n := range todos {
		if todos[n].ID == id {
			todos[n].Title = newTitle
			todos[n].Explanation = newExplanation
			todos[n].Status = newStatus
			return true
		}
	}
	return false
}

func Delete(id int) bool {
	for n := range todos {
		if todos[n].ID == id {
			todos = append(todos[:n], todos[n+1:]...)
			return true
		}
	}
	return false
}

func SaveToFile(model []models.Models) bool {
	file, err := os.Create("Todo.txt")
	if err != nil {
		return false
	}

	defer file.Close()

	for _, todo := range model {
		statusText := "Tamamlandı"
		if todo.Status == 0 {
			statusText = "Tamamlanmamış"
		}

		_, err := file.WriteString(
			fmt.Sprintf(
				"Görev Numarası: %d\nGörev Başlığı: %s\nGörev Açıklaması: %s\nTamamlanma Durumu: %s\n\n",
				todo.ID,
				todo.Title,
				todo.Explanation,
				statusText,
			),
		)
		if err != nil {
			return false
		}
	}

	fmt.Println("Dosyaya Kaydedildi!!!")
	return true
}
