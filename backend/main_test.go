package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testServer(t *testing.T) (*httptest.Server, *App) {
	t.Helper()
	dataDir := t.TempDir()
	staticDir := t.TempDir()
	catalog := `const ITEMS = [{"id":"redbull-250","brand":"Red Bull","name":"Red Bull Energy Drink","flavor":"Классический вкус","cat":"classic","level":"lite","price":159,"ml":250,"caffeine":80,"sugar":11,"kcal":46,"desc":"Тест","includes":["Кофеин"],"units":1},{"id":"box-redbull-4x250","brand":"Red Bull","name":"Набор Red Bull","flavor":"Классический вкус","cat":"box","level":"lite","price":599,"ml":250,"caffeine":80,"sugar":11,"kcal":46,"desc":"Тест набор","includes":[],"units":4}];`
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte(catalog), 0o644); err != nil {
		t.Fatal(err)
	}
	app := &App{store: &Store{dir: dataDir}, adminToken: "secret", staticDir: staticDir}
	srv := httptest.NewServer(newMux(app, staticDir))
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
	good := `{"item":"Red Bull","productId":"redbull-250","edition":1,"name":"Иван","email":"i@v.ru","phone":"+7 (900) 123-45-67","address":"Тверская 1, кв 5","quantity":2,"adult":true,"agree":true}`
	if res := post(t, srv.URL+"/api/orders", good); res.StatusCode != http.StatusCreated {
		t.Fatalf("ожидали 201, получили %d", res.StatusCode)
	}
	bad := `{"productId":"redbull-250","edition":0,"name":"Иван","email":"i@v.ru","phone":"+7 (900) 123-45-67","address":"Тверская 1, кв 5","quantity":500,"adult":false,"agree":true}`
	if res := post(t, srv.URL+"/api/orders", bad); res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("ожидали 422, получили %d", res.StatusCode)
	}
}

func TestCatalogAndDiscountEndpoints(t *testing.T) {
	srv, _ := testServer(t)
	catalog, err := http.Get(srv.URL + "/api/products")
	if err != nil {
		t.Fatal(err)
	}
	defer catalog.Body.Close()
	if catalog.StatusCode != http.StatusOK {
		t.Fatalf("каталог: ожидали 200, получили %d", catalog.StatusCode)
	}
	var response struct {
		Count int `json:"count"`
	}
	if err := json.NewDecoder(catalog.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.Count != 2 {
		t.Fatalf("ожидали 2 товара из сайта, получили %d", response.Count)
	}

	product, err := http.Get(srv.URL + "/api/products/redbull-250")
	if err != nil {
		t.Fatal(err)
	}
	defer product.Body.Close()
	if product.StatusCode != http.StatusOK {
		t.Fatalf("карточка: ожидали 200, получили %d", product.StatusCode)
	}

	discount := post(t, srv.URL+"/api/discounts", `{"productId":"redbull-250","edition":1,"quantity":2,"giftCard":true}`)
	if discount.StatusCode != http.StatusOK {
		t.Fatalf("скидка: ожидали 200, получили %d", discount.StatusCode)
	}
	var result struct {
		Pricing struct {
			DiscountAmount int `json:"discountAmount"`
			Total          int `json:"total"`
		} `json:"pricing"`
	}
	if err := json.NewDecoder(discount.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.Pricing.DiscountAmount != 188 || result.Pricing.Total != 1900 {
		t.Fatalf("неверный расчёт: %+v", result.Pricing)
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

func TestOrderDiscountCalculatedOnServer(t *testing.T) {
	srv, app := testServer(t)
	body := `{"productId":"redbull-250","edition":1,"quantity":2,"giftCard":true,"name":"Иван","email":"i@v.ru","phone":"+7 (900) 123-45-67","address":"Тверская 1, кв 5","adult":true,"agree":true}`
	res := post(t, srv.URL+"/api/orders", body)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("ожидали 201, получили %d", res.StatusCode)
	}
	items, err := app.store.ReadAll("orders.jsonl")
	if err != nil || len(items) != 1 {
		t.Fatalf("ожидали 1 заявку, получили %d (ошибка: %v)", len(items), err)
	}
	var saved Order
	if err := json.Unmarshal(items[0], &saved); err != nil {
		t.Fatal(err)
	}
	// 6 банок по 159 ₽ = 954 ₽, цена упаковки по каталогу 860 ₽.
	// Две упаковки: скидка 188 ₽; подарочная упаковка: 180 ₽; итог 1 900 ₽.
	if saved.DiscountAmount != 188 || saved.DiscountPercent != 10 || saved.GiftWrapTotal != 180 || saved.Total != 1900 {
		t.Fatalf("неверный расчёт: скидка=%d, процент=%d, упаковка=%d, итог=%d", saved.DiscountAmount, saved.DiscountPercent, saved.GiftWrapTotal, saved.Total)
	}
}

func TestOrderRejectsUnknownProduct(t *testing.T) {
	srv, _ := testServer(t)
	body := `{"productId":"fake-product","edition":0,"name":"Иван","email":"i@v.ru","phone":"+7 (900) 123-45-67","address":"Тверская 1, кв 5","quantity":1,"adult":true,"agree":true}`
	if res := post(t, srv.URL+"/api/orders", body); res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("ожидали 422 для неизвестного товара, получили %d", res.StatusCode)
	}
}
