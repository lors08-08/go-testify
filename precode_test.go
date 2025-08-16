package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMainHandlerWhenCountMoreThanTotal(t *testing.T) {
	totalCount := len(cafeList["moscow"])

	req := httptest.NewRequest("GET", "/cafe?count=100&city=moscow", nil) // здесь нужно создать запрос к сервису

	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)

	handler.ServeHTTP(responseRecorder, req)

	cities := strings.Split(responseRecorder.Body.String(), ",")

	assert.NotEqual(t, responseRecorder.Body.String(), "wrong city value")
	assert.NotEqual(t, responseRecorder.Code, http.StatusBadRequest)
	assert.Equal(t, len(cities), totalCount)
	assert.Equal(t, responseRecorder.Code, http.StatusOK)
}
