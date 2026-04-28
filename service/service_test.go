package service

import (
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Моки
type MockProducer struct{ mock.Mock }

func (m *MockProducer) Produce() ([]string, error) {
	args := m.Called()
	return args.Get(0).([]string), args.Error(1)
}

type MockPresenter struct{ mock.Mock }

func (m *MockPresenter) Present(lines []string) error {
	args := m.Called(lines)
	return args.Error(0)
}

func TestService_FullCoverage(t *testing.T) {
	t.Run("SuccessPath", func(t *testing.T) {
		mp, ms := new(MockProducer), new(MockPresenter)
		mp.On("Produce").Return([]string{"http://ya.ru"}, nil)
		ms.On("Present", []string{"http://*****"}).Return(nil)

		svc := NewService(mp, ms)
		assert.NoError(t, svc.Run())
	})

	//Ошибка продюсера
	t.Run("ProducerError", func(t *testing.T) {
		mp, ms := new(MockProducer), new(MockPresenter)
		mp.On("Produce").Return([]string{}, errors.New("fail"))

		svc := NewService(mp, ms)
		assert.Error(t, svc.Run())
	})

	//Ошибка презентера
	t.Run("PresenterError", func(t *testing.T) {
		mp, ms := new(MockProducer), new(MockPresenter)
		mp.On("Produce").Return([]string{"text"}, nil)
		ms.On("Present", mock.Anything).Return(errors.New("fail"))

		svc := NewService(mp, ms)
		assert.Error(t, svc.Run())
	})

	//Маскирование
	t.Run("MaskingLogic", func(t *testing.T) {
		svc := &Service{}
		// Важно: проверяем разные варианты, чтобы зайти во все циклы for и if
		assert.Equal(t, "http://*** ", svc.MaskLink("http://123 ")) // со вторым циклом
		assert.Equal(t, "no link", svc.MaskLink("no link"))         // пропуск if
		assert.Equal(t, "http://", svc.MaskLink("http://"))         // пустая ссылка
	})
}

func TestFileProducerAndPresenter(t *testing.T) {
	// Тестируем реальный Producer
	tmpFile := "test_input.txt"
	content := "hello http://google.com"
	_ = os.WriteFile(tmpFile, []byte(content), 0644)
	defer os.Remove(tmpFile)

	prod := NewFileProducer(tmpFile)
	lines, err := prod.Produce()
	assert.NoError(t, err)
	assert.Equal(t, []string{content}, lines)

	// Тестируем реальный Presenter
	outputFile := "test_output.txt"
	defer os.Remove(outputFile)

	pres := NewFilePresenter(outputFile)
	err = pres.Present([]string{"masked text"})
	assert.NoError(t, err)

	// Проверяем, что файл создался и записался
	data, _ := os.ReadFile(outputFile)
	assert.Equal(t, "masked text\n", string(data))
}
