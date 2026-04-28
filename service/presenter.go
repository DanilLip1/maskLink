package service

import "os"

type FilePresenter struct {
	path string
}

// конструктор
func NewFilePresenter(path string) *FilePresenter {
	return &FilePresenter{
		path: path,
	}
}

func (f *FilePresenter) Present(data []string) error {
	file, err := os.Create(f.path)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range data {
		_, err = file.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}
