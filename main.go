package main

import (
	"TodoApp/handlers"
	"fmt"
)

func main() {
	fmt.Println("TodoApp'e Hoşgeldiniz!!!")

	for {
		fmt.Println("\n=== MENÜ ===")
		fmt.Println("ekle = Yeni Görev Oluşturulur")
		fmt.Println("sil = Görevi Siler")
		fmt.Println("güncelle = Görevi Günceller")
		fmt.Println("gör = Tüm Görevleri Listeler")
		fmt.Println("kaydet = Tüm Görevleri Dosyaya Kaydeder")
		fmt.Println("çık = TodoApp Sonlanır")

		var action string
		fmt.Print("Komut girin: ")
		fmt.Scanln(&action)

		switch action {
		case "ekle":
			handlers.CreateTodo()
		case "gör":
			handlers.ListTodos()
		case "güncelle":
			handlers.UpdateTodo()
		case "sil":
			handlers.DeleteTodo()
		case "kaydet":
			handlers.SaveTodo()
		case "çık":
			fmt.Println("Görüşmek üzere!")
			return
		default:
			fmt.Println("Geçersiz komut!")
		}
	}
}
