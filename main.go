package main

import "fmt"

func maskLink(s string) string {
	buf := []byte(s)
	prefix := []byte("http://")

	// если строка короче префикса — сразу возвращаем
	if len(buf) < len(prefix) {
		return ""
	}

	// проверяем совпадение префикса побайтно
	for i := 0; i < len(prefix); i++ {
		if buf[i] != prefix[i] {
			return ""
		}
	}

	// маскируем всё после http://
	for i := len(prefix); i < len(buf); i++ {
		buf[i] = '*'
	}

	return string(buf)
}

func main() {
	var s string
	fmt.Println("Enter page: ")
	fmt.Scanln(&s)

	result := maskLink(s)
	if result == "" {
		fmt.Println("Invalid page")
		return
	}

	fmt.Println("Hello, its my page:", result, "See you")
}
