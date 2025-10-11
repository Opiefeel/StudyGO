package main

import "fmt"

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
/*
func main() { // time example
	for i := 1; i <= 5; i++ {
		fmt.Println("Новая итерация i:", i)
		time.Sleep(500 * time.Millisecond)
	}



}
*/

/* func main() {

	   score := 0

	   fmt.Println("Начинаем игру!")
	   fmt.Println("Счёт: ", score)

	   for { // бесконечный цикл

	   		fmt.Println("-----------------------")
	   		fmt.Println("Подлетаю к трубе")
	   		fmt.Println("")

	   		fmt.Println("Пролетаю через трубу")
	   		fmt.Println("")

	   		if rand.Intn(10) != 1 {
	   			fmt.Println("Я успешно пролетел через трубу")
	   			fmt.Println("")
	   		} else {
	   			fmt.Println("Ты не смог пролететь, удачи в новых играх!")
	   			fmt.Println("")
	   			break // прерываем цикл
	   		}

	   		score++

	   		fmt.Println("Счёт:", score)
	   		fmt.Println("-----------------------")
	   		fmt.Println("")

	   		time.Sleep(500 * time.Millisecond)
	   	}

	   fmt.Println("Игра окончена :(")
	   fmt.Println("Твой итоговый счёт:", score)

} */

// func main() { // Функции
// 	score := 5
// 	fmt.Println("Счёт:", score)
// 	fmt.Println("До вызова функции")
// 	hello()
// 	hello()
// 	hello()
// 	fmt.Println("После вызова функции")
// 	aboba()
// }

// func hello() {
// 	fmt.Println("Я функция!")
// 	fmt.Println("Меня вызвали!")
// 	fmt.Println("Я завершаюсь")
// 	fmt.Println("")
// }

// func aboba() {

// 	a := 1
// 	b := 2
// 	c := 10

// 	fmt.Println("Сумма:", a+b+c)
// }

// func main() {
// 	square(5)
// 	square(10)
// }

// func square(x int) {
// 	fmt.Println("Мы вывели в фуцнию пременную x:", x)
// 	fmt.Println("X в квадрате:", x*x)
// }

// допустим мы работает официантами в ресторане
// и у нас задача:
// для каждого нового гостя, нужно:
// 1. накрыть ему стол
// 2. поприветствовать по имени
// 3. принять заказ
// 4. принести блюдо

// func main() {
// 	welcome("Миша")
// 	welcome("Иван")
// 	welcome("Дима")
// }

// func welcome(name string) {
// 	fmt.Println("Накрыл стол для", name)
// 	fmt.Println("")
// 	fmt.Println("Добро пожаловать", name, "\nПрошу вас к столу")
// 	fmt.Println("")
// 	fmt.Println("Принял ваш заказ", name)
// 	fmt.Println("")
// 	fmt.Println("Вот ваш заказ", name, "\n\nПриятного апетита, не забудьте про чай")
// 	fmt.Println("")
// 	fmt.Println("------------------------------------------------------------------")
// 	time.Sleep(500 * time.Millisecond)
// }

// func main() {
// number1 := 12
// number2 := 10
// // summa(number1, number2)
// number_sum := summa(number1, number2)
// fmt.Println("Вывожу переменную что ретернул:", number_sum)
// greeting("")
// 	sum := number + 3
// 	fmt.Println(sum)
// }

// func summa(x int, a int) int {
// 	sum := x + a
// 	fmt.Println("Сумма равно:", sum)

// 	return sum
// }

var number int = 5 // глобальная переменная (вынесена за функции)

// func greeting(s string) {
// 	if s == "" {
// 		fmt.Println("Вы вывели пустое имя :(")
// 		return // можно также прерывать выполнение функции
// 	}
// 	fmt.Println("Привет уважаемый", s)
// }

// Структура данных stack (так работает defer, кладём вниз, а достаём сверху)
/*
func main() {
	fmt.Println("Я main и я начался")

	fmt.Println("")
	defer func() {
		fmt.Println("Я анонимная функция")
	}()
	defer func() {
		fmt.Println("Я анонимная функция #2")
	}()
	fmt.Println("")
	hello()
}

func hello()  {
	defer func() {
		fmt.Println("Я defer из hello")
	}()
	fmt.Println("Я hello и я начался #1")
	fmt.Println("Я hello и я начался #2")
	fmt.Println("Я hello и я начался #3")
}
*/

func main() {
	defer func() {
		fmt.Println("Я main и я закончился")
	}()
	fmt.Println("Я main, я начался")
	database()
}
func database() {
	// создать подключение
	boolean := true
	if boolean {

	} else {

	}

	for i := 1; i <= 5; i++ {
		continue
	}
	defer func() { // закрыть подключение
	}()
}
