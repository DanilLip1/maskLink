package service

import (
	"bufio"
	"os"
)

type FileProducer struct {
	path string
}

// конструктор
func NewFileProducer(path string) *FileProducer {
	return &FileProducer{
		path: path,
	}
}

func (f *FileProducer) Produce() ([]string, error) {
	file, err := os.Open(f.path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	result := make([]string, 0)

	for scanner.Scan() {
		result = append(result, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
