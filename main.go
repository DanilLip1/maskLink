package main

import "fmt"

func maskLink(s string) string {
	buf := []byte(s)
	prefix := []byte("http://")

	for i := 0; i <= len(buf)-len(prefix); i++ {

		j := 0
		for ; j < len(prefix); j++ {
			if buf[i+j] != prefix[j] {
				break
			}
		}

		// если весь префикс совпал
		if j == len(prefix) {
			k := i + len(prefix)

			for k < len(buf) && buf[k] != ' ' {
				buf[k] = '*'
				k++
			}

			i = k
		}
	}
	return string(buf)
}

func main() {
	s := "Hello! http://www.google.com http://123"
	fmt.Println(maskLink(s))
}
