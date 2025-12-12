package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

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
	}
}

// проверяем count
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

	for _, v := range requests {
		request := "/cafe?city=moscow&count=" + strconv.Itoa(v.count)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", request, nil)

		handler.ServeHTTP(response, req)

		// проверяем запрос
		require.Equal(t, http.StatusOK, response.Code)
		body := strings.TrimSpace(response.Body.String())

		// кафе == 0, тело должно быть пустое
		if v.want == 0 {
			require.Equal(t, "", body) // если тело не пустое, то тест обязан упасть
			continue                   // защита от ложного срабатывая пустого сплита
		}

		// кафе > 0, разбиваем строку и проверяем количество
		cafes := strings.Split(body, ",")
		assert.Equal(t, v.want, len(cafes))
	}
}

// проверяем search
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
	// т.к. это отдельный тест, нужно опять делать проверку
	for _, v := range requests {
		request := "/cafe?city=moscow&search=" + v.search
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", request, nil)

		handler.ServeHTTP(response, req)

		// проверяем запрос
		require.Equal(t, http.StatusOK, response.Code)
		body := strings.TrimSpace(response.Body.String())

		// кафе == 0, тело должно быть пустое
		if v.wantCount == 0 {
			require.Equal(t, "", body) // если тело не пустое, то тест обязан упасть
			continue                   // защита от ложного срабатывая пустого сплита
		}

		// кафе > 0, разбиваем строку и проверяем количество
		cafes := strings.Split(body, ",")
		assert.Equal(t, v.wantCount, len(cafes))

		// проверяем, что название кафе содержит искомую подстроку
		for _, name := range cafes {
			// в нижний регистр для универсального поиска
			lowerName := strings.ToLower(name)
			lowerSearch := strings.ToLower(v.search)

			// проверяем, что подстрока есть в названии
			assert.True(t, strings.Contains(lowerName, lowerSearch), "кафе %q не содержит %q", name, v.search)
		}
	}
}
