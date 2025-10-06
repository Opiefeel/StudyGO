package main

import "fmt"

func main() {

	// text := "Hello" // string
	// score := 16     // integer
	// drob := 0.5     // float
	// bool := false   // boolean

	// delenie := score / 5 // целочисленное деление
	// ostatok := score % 5 // остаток от деления

	// fmt.Println(text, score, drob, bool)
	// text = text + " World" // конкатенация строк
	// fmt.Println(text)
	// fmt.Println(delenie)
	// fmt.Println(ostatok)

	// var number int                 // объявление переменной без инициализации в таком случае присваивается значение по умолчанию
	// var floatNumber float64 = 3.14 // объявление с инициализацией
	// fmt.Println(number)
	// fmt.Println(floatNumber)
	number := 10

	// number /= 5 // number = number + 5

	// text := "Hello"
	// text += " World" // text = text + " World"

	number++ // number = number + 1

	// fmt.Println(text)

	// fmt.Println(number)

	/*
			score := 50
			if score == 12 {
				fmt.Println("Дюжина")
			} else if score == 50 {
				fmt.Println("Пятихат")
			} else if score == 21 {
				fmt.Println("Очко")
			} else {
				fmt.Println("Ты ни попал ни в одну из группировок SAMP")
			}


		number := 12

		ravno5 := number == 5
		bolshe12 := number > 12

		if ravno5 {
			fmt.Println("Равно 5")
		}
		if bolshe12 {
			fmt.Println("Больше 12")
		}
	*/

	// var var1 int = 6
	// // || - или && - и
	// if var1 < 6 || var1 > 16 {
	// 	fmt.Println("Ты попал в петушиную зону!")
	// } else if var1 > 8 && var1 < 15 {
	// 	fmt.Println("Ты попал в яблочко!")
	// } else {
	// 	fmt.Println("Ты ни попал ни в одну зону!")
	// }

	/*
		sunny := true
		weekend := true

		if sunny && weekend {
			fmt.Println("Я пойду гулять, сегодня и солнечно и выходной")
		} else {
			fmt.Println("Сейчас либо не солнечно, либо не выходной, поэтому гулять я сегодня не буду :(")
		}
	*/

	// var computer bool
	// var ice bool

	// if computer || ice {
	// 	fmt.Println("Я иду гулять")
	// } else {
	// 	fmt.Println("Я не пойду")
	// }
	// x == bool1 && bool2 || bool3 && bool4 // Сначала считаем что внутри операторов И (&&), а далее уже ИЛИ (||)

	// bool5 == bool1 && bool2
	// bool6 == bool3 && bool3

	// x == bool5 || bool6

	// score := 10

	// if score >= 10 { // Меньше или равно
	// 	fmt.Println("Всё супер")
	// } else {
	// 	fmt.Println("Число меньше 10")
	// }

	// score := 7

	// if score != 7 { // Не равно
	// 	fmt.Println("Ты выйгрыл!")
	// } else {
	// 	fmt.Println("Ты проиграл :(")
	// }

	// boolevo := !true // Логическое отрицание через !

	// if boolevo {
	// 	fmt.Println(boolevo)
	// }
	// fmt.Println(boolevo)

	subscribed := false

	if !subscribed { // Аналогично if subscribed == false {...}
		fmt.Println("Вижу что ты не подписан, подпишись плез")
	} else {
		fmt.Println("Вижу подиска есть, всё круто!")
	}
}
