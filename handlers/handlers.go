package handlers

import (
	"TodoApp/storage"
	"TodoApp/utils"
	"fmt"
)

func CreateTodo() {
	newTodo := utils.CreateWithScan()
	storage.Add(newTodo)
	fmt.Println("Görev başarıyla eklendi.")
}

func ListTodos() {
	todos := storage.GetAll()
	for _, todo := range todos {
		todo.Show()
		fmt.Println("---")
	}
}

func UpdateTodo() {
	updatedTodo := utils.UpdateWithScan()
	ok := storage.Update(updatedTodo.ID, updatedTodo.Title, updatedTodo.Explanation, updatedTodo.Status)
	if ok {
		fmt.Println("Görev başarıyla güncellendi.")
	} else {
		fmt.Println("Bu ID'ye sahip bir görev bulunamadı.")
	}
}

func DeleteTodo() {
	id := utils.GetIntInput("Silmek istediğiniz görev ID: ")
	ok := storage.Delete(id)
	if ok {
		fmt.Println("Görev başarıyla silindi.")
	} else {
		fmt.Println("Bu ID'ye sahip bir görev bulunamadı.")
	}
}

func SaveTodo() {
	todos := storage.GetAll()
	ok := storage.SaveToFile(todos)
	if ok {
		fmt.Println("Dosyaya başarıyla kaydedildi!")
	} else {
		fmt.Println("Dosyaya kaydedilirken hata oluştu.")
	}
}
