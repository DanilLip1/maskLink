package service

import (
	"errors"
	"masklink1/service/mocks"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_Run(t *testing.T) {

	t.Run("success", func(t *testing.T) {
		prod := new(mocks.Producer)
		pres := new(mocks.Presenter)

		input := []string{
			"http://abc.com",
			"hello http://xyz.com world",
		}

		expected := []string{
			"http://*******",
			"hello http://******* world",
		}

		prod.On("Produce").Return(input, nil)
		pres.On("Present", expected).Return(nil)

		s := NewService(prod, pres)

		err := s.Run()

		assert.NoError(t, err)

		prod.AssertExpectations(t)
		pres.AssertExpectations(t)
	})

	t.Run("producer error", func(t *testing.T) {
		prod := new(mocks.Producer)
		pres := new(mocks.Presenter)

		prod.On("Produce").Return(nil, errors.New("fail"))

		s := NewService(prod, pres)

		err := s.Run()

		assert.Error(t, err)

		pres.AssertNotCalled(t, "Present", mock.Anything)
	})

	t.Run("presenter error", func(t *testing.T) {
		prod := new(mocks.Producer)
		pres := new(mocks.Presenter)

		input := []string{"http://abc.com"}
		expected := []string{"http://*******"}

		prod.On("Produce").Return(input, nil)
		pres.On("Present", expected).Return(errors.New("fail"))

		s := NewService(prod, pres)

		err := s.Run()

		assert.Error(t, err)

		prod.AssertExpectations(t)
		pres.AssertExpectations(t)
	})

	t.Run("empty input", func(t *testing.T) {
		prod := new(mocks.Producer)
		pres := new(mocks.Presenter)

		prod.On("Produce").Return([]string{}, nil)
		pres.On("Present", []string{}).Return(nil)

		s := NewService(prod, pres)

		err := s.Run()

		assert.NoError(t, err)
	})
}

func TestService_MaskLink(t *testing.T) {
	s := &Service{}

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "single link",
			in:   "http://abc.com",
			want: "http://*******",
		},
		{
			name: "text with link",
			in:   "go http://abc.com now",
			want: "go http://******* now",
		},
		{
			name: "two links",
			in:   "http://a.com http://b.com",
			want: "http://***** http://*****",
		},
		{
			name: "no link",
			in:   "hello world",
			want: "hello world",
		},
		{
			name: "empty link",
			in:   "http://",
			want: "http://",
		},
		{
			name: "partial prefix",
			in:   "http:/abc",
			want: "http:/abc",
		},
		{
			name: "link at end",
			in:   "go http://abc",
			want: "go http://***",
		},
		{
			name: "short string",
			in:   "htt",
			want: "htt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := s.MaskLink(tt.in)
			assert.Equal(t, tt.want, got)
		})
	}
}
