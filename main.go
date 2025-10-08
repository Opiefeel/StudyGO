package main

import (
	"fmt"
	"time"
)

// func main() {

/*
	number := 5

	fmt.Println("До цикла")

	for i := 1; i <= 10; i += 2 { // дано всегда 3 секции, что нужно заполнить:

		// первая - объявление переменной
		// i := 1

		// вторая - условие при котором цикл выполняется
		// i <= 5

		// третья - изменение от одной итерации к другой
		// i++
		var score int = 10
		number++ // переменную не из цикла можем изменять

		fmt.Println("Значение i:", i)
		fmt.Println("Score:", score)
		fmt.Println("Number:", number)
	}

	// i = 5 // Переменная видна только в теле цикла (область видимости переменной)

	fmt.Println("После цикла")



*/

/*
	fmt.Println("Начинаем!")
	fmt.Println("")
	score := 0

	for i := 1; i <= 5; i++ {
		fmt.Println("----------------------------")
		fmt.Println("Трубка номер:", i)

		if i%2 == 0 {
			fmt.Print("А тут генерим вторую, красную трубу")
			fmt.Println("")
		} else {
			fmt.Println("А тут генерим зеленую трубу (нечетные)")
			fmt.Println("")
		}

		fmt.Println("Вы успешно пролетели через трубу номер:", i)
		fmt.Println("")

		score++
	}
	fmt.Println("Твой итоговый счёт:", score)
*/

// }

// math/rand
/*
func main() {
	fmt.Println("Рандомная цифра", rand.Intn(5))

	// 0 1
	if rand.Intn(2) == 1 {
		fmt.Println("Я сгенерировал рандомно число 1")
	} else {
		fmt.Println("Я не попал в еденицу")
	}
*/
func main() { // time example
	for i := 1; i <= 5; i++ {
		fmt.Println("Новая итерация i:", i)
		time.Sleep(500 * time.Millisecond)
	}

}
