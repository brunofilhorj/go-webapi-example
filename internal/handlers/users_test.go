package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListUsers(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/users", nil)
	response := httptest.NewRecorder()

	ListUsers(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	expectedBody := `[{"id":1,"name":"Donald Trump"},{"id":2,"name":"Elon Musk"}]`
	if strings.TrimSpace(response.Body.String()) != expectedBody {
		t.Fatalf("expected body %s, got %s", expectedBody, response.Body.String())
	}
}

func TestCreateUser(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"name":"Ana"}`))
	response := httptest.NewRecorder()

	CreateUser(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, response.Code)
	}

	expectedBody := `{"message":"user created","name":"Ana"}`
	if strings.TrimSpace(response.Body.String()) != expectedBody {
		t.Fatalf("expected body %s, got %s", expectedBody, response.Body.String())
	}
}

func TestCreateUserRejectsInvalidJSON(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"name":`))
	response := httptest.NewRecorder()

	CreateUser(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}
