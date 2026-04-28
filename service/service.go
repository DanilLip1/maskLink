package service

type Producer interface {
	Produce() ([]string, error)
}

type Presenter interface {
	Present([]string) error
}

type Service struct {
	prod Producer
	pres Presenter
}

// Конструктор сервиса
func NewService(prod Producer, pres Presenter) *Service {
	return &Service{
		prod: prod,
		pres: pres,
	}
}

// Masklink
func (s *Service) MaskLink(str string) string {
	buf := []byte(str)
	prefix := []byte("http://")

	if len(buf) < len(prefix) {
		return str
	}

	for i := 0; i <= len(buf)-len(prefix); i++ {
		j := 0

		for ; j < len(prefix); j++ {
			if buf[i+j] != prefix[j] {
				break
			}
		}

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

// Метод сервиса run
func (s *Service) Run() error {
	lines, err := s.prod.Produce()
	if err != nil {
		return err
	}

	result := make([]string, 0, len(lines))

	for _, line := range lines {
		result = append(result, s.MaskLink(line))
	}

	return s.pres.Present(result)
}
