package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	}
}

func TestCafeBadRequest(t *testing.T) {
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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count  int
		expect int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, 100},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		url := fmt.Sprintf("/cafe?count=%d&city=moscow", v.count)
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		if response.Body.String() == "" {
			assert.Equal(t, v.expect, 0)
			continue
		}

		cafe := strings.Split(strings.TrimSpace(response.Body.String()), ",")

		switch v.count {
		case 0:
			assert.Equal(t, v.expect, len(cafe))
		case 1:
			assert.Equal(t, v.expect, len(cafe))
		case 2:
			assert.Equal(t, v.expect, len(cafe))
		case 100:
			if len(cafeList["moscow"]) < v.expect {
				assert.Equal(t, len(cafeList["moscow"]), len(cafe))
			} else {
				assert.Equal(t, v.expect, len(cafe))
			}
		}
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search string
		expect int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
		{"сытый", 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		url := fmt.Sprintf("/cafe?city=moscow&search=%s", v.search)
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		if response.Body.String() == "" {
			assert.Equal(t, v.expect, 0)
			continue
		}

		cafe := strings.Split(strings.TrimSpace(response.Body.String()), ",")

		for _, k := range cafe {
			assert.Equal(t, true, strings.Contains(strings.ToLower(k), strings.ToLower(v.search)))
			assert.Equal(t, v.expect, len(cafe))
		}
	}
}
