package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testServer(t *testing.T) (*httptest.Server, *App) {
	t.Helper()
	app := &App{store: &Store{dir: t.TempDir()}, adminToken: "secret"}
	srv := httptest.NewServer(newMux(app, t.TempDir()))
	t.Cleanup(srv.Close)
	return srv, app
}

func post(t *testing.T, url, body string) *http.Response {
	t.Helper()
	res, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

func TestFeedbackValid(t *testing.T) {
	srv, app := testServer(t)
	body := `{"name":"Аня","email":"a@b.ru","phone":"+7 (900) 123-45-67","message":"Здравствуйте, вопрос по доставке","agree":true}`
	if res := post(t, srv.URL+"/api/feedback", body); res.StatusCode != http.StatusCreated {
		t.Fatalf("ожидали 201, получили %d", res.StatusCode)
	}
	items, err := app.store.ReadAll("feedback.jsonl")
	if err != nil || len(items) != 1 {
		t.Fatalf("ожидали 1 сохранённое сообщение, получили %d (ошибка: %v)", len(items), err)
	}
}

func TestFeedbackInvalid(t *testing.T) {
	srv, _ := testServer(t)
	res := post(t, srv.URL+"/api/feedback", `{"name":"А","email":"плохая","phone":"123","message":"коротко","agree":false}`)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("ожидали 422, получили %d", res.StatusCode)
	}
}

func TestOrderValidAndInvalid(t *testing.T) {
	srv, _ := testServer(t)
	good := `{"item":"Red Bull","name":"Иван","email":"i@v.ru","phone":"+7 (900) 123-45-67","address":"Тверская 1, кв 5","quantity":2,"adult":true,"agree":true}`
	if res := post(t, srv.URL+"/api/orders", good); res.StatusCode != http.StatusCreated {
		t.Fatalf("ожидали 201, получили %d", res.StatusCode)
	}
	bad := `{"name":"Иван","email":"i@v.ru","phone":"+7 (900) 123-45-67","address":"Тверская 1, кв 5","quantity":500,"adult":false,"agree":true}`
	if res := post(t, srv.URL+"/api/orders", bad); res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("ожидали 422, получили %d", res.StatusCode)
	}
}

func TestListNeedsToken(t *testing.T) {
	srv, _ := testServer(t)
	res, err := http.Get(srv.URL + "/api/orders")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("без токена ожидали 401, получили %d", res.StatusCode)
	}
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/orders", nil)
	req.Header.Set("X-Admin-Token", "secret")
	res2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != http.StatusOK {
		t.Fatalf("с токеном ожидали 200, получили %d", res2.StatusCode)
	}
}

func TestBackendFolderIsNotServed(t *testing.T) {
	srv, _ := testServer(t)
	res, err := http.Get(srv.URL + "/backend/data/orders.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("ожидали 404, получили %d", res.StatusCode)
	}
}
