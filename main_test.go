package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type RequestStruct struct {
	city      string
	wantCount int
}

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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := map[int]RequestStruct{
		0: {
			city:      "moscow",
			wantCount: 0,
		},
		1: {
			city:      "moscow",
			wantCount: 1,
		},
		2: {
			city:      "moscow",
			wantCount: 2,
		},
		100: {
			city:      "moscow",
			wantCount: min(100, len(cafeList["moscow"])),
		},
	}

	for key, value := range requests {
		response := httptest.NewRecorder()
		searchParams := fmt.Sprintf("/cafe?count=%d&city=%s", key, value.city)
		req := httptest.NewRequest("GET", searchParams, nil)

		handler.ServeHTTP(response, req)

		if response.Code != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v",
				response.Code, http.StatusOK)
		}

		maxCount := len(cafeList[value.city])
		respCount := 0
		wantCount := value.wantCount

		responseString := strings.TrimSpace(response.Body.String())

		if responseString != "" {
			respCount = len(strings.Split(responseString, ","))
		}

		if wantCount > maxCount {
			wantCount = maxCount
		}

		assert.Equal(t, wantCount, respCount)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := map[string]RequestStruct{
		"фасоль": {
			city:      "moscow",
			wantCount: 0,
		},
		"кофе": {
			city:      "moscow",
			wantCount: 2,
		},
		"вилка": {
			city:      "moscow",
			wantCount: 1,
		},
	}

	for key, value := range requests {
		response := httptest.NewRecorder()

		searchParams := fmt.Sprintf("/cafe?city=%s&search=%s", value.city, key)
		req := httptest.NewRequest("GET", searchParams, nil)

		handler.ServeHTTP(response, req)

		if response.Code != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v",
				response.Code, http.StatusOK)
		}

		wantCount := value.wantCount

		responseString := strings.TrimSpace(strings.ToLower(response.Body.String()))

		if responseString != "" {
			splitedResponseString := strings.Split(responseString, ",")
			assert.Equal(t, wantCount, len(splitedResponseString))

			for _, rValue := range strings.Split(responseString, ",") {
				assert.Contains(t, rValue, key)
			}
		}
	}
}
