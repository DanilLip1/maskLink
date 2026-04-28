package main

import (
	"log"
	"masklink1/service"
	"os"
)

func main() {
	args := os.Args

	// Если пользователь не передал входной файл
	if len(args) < 2 {
		log.Fatal("no input file provided")
	}

	input := args[1]

	output := "result.txt"
	if len(args) > 2 {
		output = args[2]
	}

	// Создаём источник данных
	prod := service.NewFileProducer(input)

	// Создаём получатель результата
	pres := service.NewFilePresenter(output)

	// Создаём сервис с внедрёнными зависимостями
	srv := service.NewService(prod, pres)

	if err := srv.Run(); err != nil {
		log.Fatal(err)
	}
}
