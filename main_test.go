package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
		// пока сравнивать не будем, а просто выведем ответы
		// удалите потом этот вывод
		fmt.Println(response.Body.String())
	}
}

func TestCafeWhenBadRequest(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	tests := []struct {
		url  string
		body string
		code int
	}{
		{
			url:  "/cafe",
			body: "unknown city",
			code: http.StatusBadRequest,
		},
		{
			url:  "/cafe?city=omsk",
			body: "unknown city",
			code: http.StatusBadRequest,
		},
		{
			url:  "/cafe?city=tula&count=na",
			body: "incorrect count",
			code: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", tt.url, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, tt.code, response.Code)

		assert.Equal(
			t,
			tt.body,
			strings.TrimSpace(response.Body.String()),
		)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["moscow"])},
	}

	for _, tt := range requests {
		response := httptest.NewRecorder()

		req := httptest.NewRequest(
			"GET",
			fmt.Sprintf("/cafe?city=moscow&count=%d", tt.count),
			nil,
		)

		handler.ServeHTTP(response, req)

		body := strings.TrimSpace(response.Body.String())

		var got int

		if body == "" {
			got = 0
		} else {
			got = len(strings.Split(body, ","))
		}

		assert.Equal(t, tt.want, got)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, tt := range requests {
		response := httptest.NewRecorder()

		req := httptest.NewRequest(
			"GET",
			fmt.Sprintf("/cafe?city=moscow&search=%s", tt.search),
			nil,
		)

		handler.ServeHTTP(response, req)

		body := strings.TrimSpace(response.Body.String())

		var cafes []string

		if body != "" {
			cafes = strings.Split(body, ",")
		}

		assert.Equal(t, tt.wantCount, len(cafes))

		for _, cafe := range cafes {
			assert.True(
				t,
				strings.Contains(
					strings.ToLower(cafe),
					strings.ToLower(tt.search),
				),
			)
		}
	}
}
