package service

import (
	"sync"
)

type Producer interface {
	Produce() ([]string, error)
}

type Presenter interface {
	Present([]string) error
}
type Job struct {
	Index int
	Text  string
}
type Result struct {
	Index int
	Text  string
}
type Service struct {
	prod Producer
	pres Presenter
}

func (s *Service) worker(jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		masked := s.MaskLink(job.Text)
		results <- Result{Index: job.Index, Text: masked}
	}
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
	result := make([]string, len(lines))

	jobs := make(chan Job, len(lines))
	results := make(chan Result, len(lines))

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go s.worker(jobs, results, &wg)
	}
	for index, line := range lines {
		jobs <- Job{Index: index, Text: line}
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()
	for res := range results {
		result[res.Index] = res.Text
	}
	return s.pres.Present(result)

}
