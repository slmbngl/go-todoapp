package models

import "fmt"

type Models struct {
	ID          int
	Title       string
	Explanation string
	Status      byte
}

func (m Models) Show() {
	fmt.Println(
		"Görev Numarası: ", m.ID, "\n",
		"Görev Başlığı: ", m.Title, "\n",
		"Görev Açıklaması: ", m.Explanation, "\n",
		"Tamamlanma Durumu: ", func() string {
			if m.Status == 0 {
				return "Tamamlanmamış"
			}
			return "Tamamlandı"
		}(),
	)
}
