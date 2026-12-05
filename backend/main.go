// Простой бэкенд для сайта AMPER.
//
// Что умеет:
//   - раздаёт сайт (папку проекта) по адресу http://localhost:8080;
//   - POST /api/orders    — принимает заявку на покупку из карточки напитка;
//   - POST /api/feedback  — принимает сообщение из формы «Контакты»;
//   - GET  /api/orders и GET /api/feedback — список сохранённого (нужен токен администратора);
//   - GET  /api/health    — проверка, что сервер жив.
//
// Данные проверяются на сервере так же, как в браузере (в браузере проверку можно обойти)
// и сохраняются построчно в файлы data/orders.jsonl и data/feedback.jsonl.
// Только стандартная библиотека Go, внешние пакеты не нужны.
package main

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]{2,}$`)

// ---------- Данные ----------

// Order — заявка на покупку. Теги json совпадают с полями, которые отправляет index.html.
type Order struct {
	ID              string    `json:"id"`
	CreatedAt       time.Time `json:"createdAt"`
	Item            string    `json:"item"`
	ProductID       string    `json:"productId"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	Phone           string    `json:"phone"`
	Address         string    `json:"address"`
	Comment         string    `json:"comment"`
	Quantity        int       `json:"quantity"`
	Edition         int       `json:"edition"`
	GiftCard        bool      `json:"giftCard"`
	Adult           bool      `json:"adult"`
	Agree           bool      `json:"agree"`
	UnitPrice       int       `json:"unitPrice"`
	BaseTotal       int       `json:"baseTotal"`
	DiscountPercent int       `json:"discountPercent"`
	DiscountAmount  int       `json:"discountAmount"`
	GiftWrapTotal   int       `json:"giftWrapTotal"`
	Total           int       `json:"total"`
}

// Feedback — сообщение из формы «Контакты».
type Feedback struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Message   string    `json:"message"`
	Agree     bool      `json:"agree"`
}

// ---------- Каталог и серверный расчёт скидок ----------

// Товары и цены загружаются напрямую из массива ITEMS в index.html.
// Правила скидок на упаковки задаются на сервере; клиентские цены не используются.
type SiteProduct struct {
	ID       string   `json:"id"`
	Brand    string   `json:"brand"`
	Name     string   `json:"name"`
	Flavor   string   `json:"flavor"`
	Cat      string   `json:"cat"`
	Level    string   `json:"level"`
	Price    int      `json:"price"`
	ML       int      `json:"ml"`
	Caffeine int      `json:"caffeine"`
	Sugar    int      `json:"sugar"`
	Kcal     int      `json:"kcal"`
	Desc     string   `json:"desc"`
	Includes []string `json:"includes"`
	Units    int      `json:"units"`
}

type editionPricing struct {
	Units           int
	Multiplier      float64
	DiscountPercent int
}

var standardEditions = []editionPricing{
	{Units: 1, Multiplier: 1, DiscountPercent: 0},
	{Units: 6, Multiplier: 5.4, DiscountPercent: 10},
	{Units: 24, Multiplier: 20.4, DiscountPercent: 15},
}
var boxEditions = []editionPricing{
	{Units: 1, Multiplier: 1, DiscountPercent: 0},
	{Units: 2, Multiplier: 1.9, DiscountPercent: 5},
	{Units: 4, Multiplier: 3.6, DiscountPercent: 10},
}

// roundToTen повторяет округление цены упаковки в интерфейсе сайта.
func roundToTen(value float64) int { return int(math.Round(value/10) * 10) }

func editionsFor(product SiteProduct) []editionPricing {
	if product.Cat == "box" {
		return boxEditions
	}
	return standardEditions
}

func calculatePricing(product SiteProduct, editionIndex, quantity int, giftCard bool) map[string]interface{} {
	editions := editionsFor(product)
	edition := editions[editionIndex]
	unitPrice := product.Price
	if editionIndex > 0 {
		unitPrice = roundToTen(float64(product.Price) * edition.Multiplier)
	}
	baseTotal := product.Price * edition.Units * quantity
	goodsTotal := unitPrice * quantity
	discount := baseTotal - goodsTotal
	if discount < 0 {
		discount = 0
	}
	giftWrapTotal := 0
	if giftCard {
		giftWrapTotal = 90 * quantity
	}
	return map[string]interface{}{
		"unitPrice": unitPrice, "baseTotal": baseTotal,
		"discountPercent": edition.DiscountPercent, "discountAmount": discount,
		"goodsTotal": goodsTotal, "giftWrapTotal": giftWrapTotal,
		"total": goodsTotal + giftWrapTotal,
	}
}

func calculateOrder(o *Order, product SiteProduct) map[string]interface{} {
	pricing := calculatePricing(product, o.Edition, o.Quantity, o.GiftCard)
	unitPrice := pricing["unitPrice"].(int)
	baseTotal := pricing["baseTotal"].(int)
	discount := pricing["discountAmount"].(int)
	giftWrapTotal := pricing["giftWrapTotal"].(int)
	total := pricing["total"].(int)
	discountPercent := pricing["discountPercent"].(int)
	goodsTotal := pricing["goodsTotal"].(int)
	o.Item = product.Name
	o.UnitPrice = unitPrice
	o.BaseTotal = baseTotal
	o.DiscountPercent = discountPercent
	o.DiscountAmount = discount
	o.GiftWrapTotal = giftWrapTotal
	o.Total = total
	_ = goodsTotal
	return pricing
}

// loadCatalog извлекает реальный массив ITEMS из index.html. Цены не дублируются в Go.
func loadCatalog(staticDir string) ([]SiteProduct, error) {
	data, err := os.ReadFile(filepath.Join(staticDir, "index.html"))
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать каталог сайта: %w", err)
	}
	text := string(data)
	marker := "const ITEMS = ["
	pos := strings.Index(text, marker)
	if pos < 0 {
		return nil, fmt.Errorf("в index.html не найден массив ITEMS")
	}
	start := pos + len("const ITEMS = ")
	depth, inString, escaped := 0, false, false
	end := -1
	for i := start; i < len(text); i++ {
		c := text[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			continue
		}
		if c == '[' {
			depth++
		}
		if c == ']' {
			depth--
			if depth == 0 {
				end = i + 1
				break
			}
		}
	}
	if end < 0 {
		return nil, fmt.Errorf("массив ITEMS в index.html повреждён")
	}
	var items []SiteProduct
	if err := json.Unmarshal([]byte(text[start:end]), &items); err != nil {
		return nil, fmt.Errorf("ошибка разбора ITEMS: %w", err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("каталог ITEMS пуст")
	}
	return items, nil
}

func findProduct(items []SiteProduct, id string) (SiteProduct, bool) {
	for _, item := range items {
		if item.ID == id {
			return item, true
		}
	}
	return SiteProduct{}, false
}

// ---------- Проверка данных ----------

func runeLen(s string) int { return utf8.RuneCountInString(s) }

func countDigits(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n++
		}
	}
	return n
}

// checkContact проверяет поля, общие для обеих форм.
func checkContact(errs map[string]string, name, email, phone string) {
	if runeLen(name) < 2 {
		errs["name"] = "Введите имя, минимум 2 символа"
	} else if runeLen(name) > 100 {
		errs["name"] = "Имя слишком длинное"
	}
	if !emailRe.MatchString(email) || runeLen(email) > 200 {
		errs["email"] = "Введите почту в формате name@mail.ru"
	}
	if countDigits(phone) != 11 {
		errs["phone"] = "Введите телефон полностью: +7 (900) 000-00-00"
	}
}

func validateOrder(o *Order, items []SiteProduct) map[string]string {
	errs := map[string]string{}
	product, productOK := findProduct(items, o.ProductID)
	if !productOK {
		errs["item"] = "Выберите товар из каталога"
	} else {
		editionCount := len(editionsFor(product))
		if o.Edition < 0 || o.Edition >= editionCount {
			errs["edition"] = "Выберите корректный вариант упаковки"
		}
	}
	checkContact(errs, o.Name, o.Email, o.Phone)
	if runeLen(o.Address) < 6 {
		errs["address"] = "Укажите улицу и дом, минимум 6 символов"
	} else if runeLen(o.Address) > 300 {
		errs["address"] = "Адрес слишком длинный"
	}
	if runeLen(o.Comment) > 1000 {
		errs["comment"] = "Комментарий слишком длинный"
	}
	if o.Quantity < 1 || o.Quantity > 99 {
		errs["quantity"] = "Количество должно быть от 1 до 99"
	}
	if !o.Adult {
		errs["adult"] = "Продаём только совершеннолетним, подтвердите возраст"
	}
	if !o.Agree {
		errs["agree"] = "Нужно ваше согласие на обработку данных"
	}
	return errs
}

func validateFeedback(f *Feedback) map[string]string {
	errs := map[string]string{}
	checkContact(errs, f.Name, f.Email, f.Phone)
	if runeLen(f.Message) < 10 {
		errs["message"] = "Напишите хотя бы 10 символов"
	} else if runeLen(f.Message) > 2000 {
		errs["message"] = "Сообщение слишком длинное"
	}
	if !f.Agree {
		errs["agree"] = "Нужно ваше согласие на обработку данных"
	}
	return errs
}

// ---------- Хранилище: один JSON на строку ----------

type Store struct {
	mu  sync.Mutex
	dir string
}

func (s *Store) Append(file string, v interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(s.dir, file), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	line, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	return err
}

func (s *Store) ReadAll(file string) ([]json.RawMessage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := []json.RawMessage{}
	data, err := os.ReadFile(filepath.Join(s.dir, file))
	if os.IsNotExist(err) {
		return items, nil
	}
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) != "" {
			items = append(items, json.RawMessage(line))
		}
	}
	return items, nil
}

// ---------- Вспомогательные функции HTTP ----------

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// decodeBody читает JSON из тела запроса (не больше 64 КБ).
func decodeBody(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "error": "некорректный JSON"})
		return false
	}
	return true
}

func newID() string { return fmt.Sprintf("%d", time.Now().UnixNano()) }

// ---------- Обработчики ----------

type App struct {
	store      *Store
	adminToken string
	staticDir  string
}

func (a *App) authorized(r *http.Request) bool {
	if a.adminToken == "" {
		return false
	}
	got := r.Header.Get("X-Admin-Token")
	return subtle.ConstantTimeCompare([]byte(got), []byte(a.adminToken)) == 1
}

func (a *App) list(w http.ResponseWriter, r *http.Request, file string) {
	if !a.authorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]interface{}{"ok": false, "error": "нужен заголовок X-Admin-Token"})
		return
	}
	items, err := a.store.ReadAll(file)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{"ok": false, "error": "не удалось прочитать данные"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *App) orders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.list(w, r, "orders.jsonl")
	case http.MethodPost:
		var o Order
		if !decodeBody(w, r, &o) {
			return
		}
		o.Item = strings.TrimSpace(o.Item)
		o.ProductID = strings.TrimSpace(o.ProductID)
		o.Name = strings.TrimSpace(o.Name)
		o.Email = strings.TrimSpace(o.Email)
		o.Phone = strings.TrimSpace(o.Phone)
		o.Address = strings.TrimSpace(o.Address)
		o.Comment = strings.TrimSpace(o.Comment)
		if o.Quantity == 0 {
			o.Quantity = 1
		}
		items, err := loadCatalog(a.staticDir)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]interface{}{"ok": false, "error": "каталог сайта недоступен"})
			return
		}
		if errs := validateOrder(&o, items); len(errs) > 0 {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{"ok": false, "errors": errs})
			return
		}
		product, _ := findProduct(items, o.ProductID)
		pricing := calculateOrder(&o, product)
		o.ID = newID()
		o.CreatedAt = time.Now()
		if err := a.store.Append("orders.jsonl", o); err != nil {
			log.Printf("не удалось сохранить заявку: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]interface{}{"ok": false, "error": "не удалось сохранить заявку"})
			return
		}
		writeJSON(w, http.StatusCreated, map[string]interface{}{"ok": true, "id": o.ID, "pricing": pricing})
	default:
		w.Header().Set("Allow", "GET, POST")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"ok": false, "error": "метод не поддерживается"})
	}
}

func (a *App) feedback(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.list(w, r, "feedback.jsonl")
	case http.MethodPost:
		var f Feedback
		if !decodeBody(w, r, &f) {
			return
		}
		f.Name = strings.TrimSpace(f.Name)
		f.Email = strings.TrimSpace(f.Email)
		f.Phone = strings.TrimSpace(f.Phone)
		f.Message = strings.TrimSpace(f.Message)
		if errs := validateFeedback(&f); len(errs) > 0 {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{"ok": false, "errors": errs})
			return
		}
		f.ID = newID()
		f.CreatedAt = time.Now()
		if err := a.store.Append("feedback.jsonl", f); err != nil {
			log.Printf("не удалось сохранить сообщение: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]interface{}{"ok": false, "error": "не удалось сохранить сообщение"})
			return
		}
		writeJSON(w, http.StatusCreated, map[string]interface{}{"ok": true, "id": f.ID})
	default:
		w.Header().Set("Allow", "GET, POST")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"ok": false, "error": "метод не поддерживается"})
	}
}

// GET /api/products — каталог; GET /api/products/{id} — карточка товара.
func (a *App) products(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"ok": false})
		return
	}
	items, err := loadCatalog(a.staticDir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{"ok": false, "error": "каталог сайта недоступен"})
		return
	}
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/products"), "/")
	if id == "" {
		writeJSON(w, http.StatusOK, map[string]interface{}{"items": items, "count": len(items)})
		return
	}
	item, ok := findProduct(items, id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]interface{}{"ok": false, "error": "товар не найден"})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

type discountRequest struct {
	ProductID string `json:"productId"`
	Edition   int    `json:"edition"`
	Quantity  int    `json:"quantity"`
	GiftCard  bool   `json:"giftCard"`
}

// POST /api/discounts — расчёт скидки по актуальной цене из index.html.
func (a *App) discounts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"ok": false})
		return
	}
	var req discountRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if req.Quantity == 0 {
		req.Quantity = 1
	}
	if req.Quantity < 1 || req.Quantity > 99 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{"ok": false, "error": "quantity должен быть от 1 до 99"})
		return
	}
	items, err := loadCatalog(a.staticDir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{"ok": false, "error": "каталог сайта недоступен"})
		return
	}
	product, ok := findProduct(items, req.ProductID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]interface{}{"ok": false, "error": "товар не найден"})
		return
	}
	if req.Edition < 0 || req.Edition >= len(editionsFor(product)) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{"ok": false, "error": "неверный вариант упаковки"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "product": product.Name, "pricing": calculatePricing(product, req.Edition, req.Quantity, req.GiftCard)})
}

func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok"})
}

// staticHandler раздаёт сайт, но не отдаёт папку backend (там лежат заявки) и скрытые файлы.
func staticHandler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.ToLower(r.URL.Path)
		if strings.HasPrefix(p, "/backend") || strings.Contains(p, "/.") {
			http.NotFound(w, r)
			return
		}
		files.ServeHTTP(w, r)
	})
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func newMux(app *App, staticDir string) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", health)
	mux.HandleFunc("/api/products", app.products)
	mux.HandleFunc("/api/products/", app.products)
	mux.HandleFunc("/api/discounts", app.discounts)
	mux.HandleFunc("/api/orders", app.orders)
	mux.HandleFunc("/api/feedback", app.feedback)
	mux.Handle("/", staticHandler(staticDir))
	return mux
}

func main() {
	port := getenv("PORT", "8080")
	staticDir := getenv("STATIC_DIR", "..")
	dataDir := getenv("DATA_DIR", "data")
	app := &App{store: &Store{dir: dataDir}, adminToken: os.Getenv("ADMIN_TOKEN"), staticDir: staticDir}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           logRequests(newMux(app, staticDir)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Сайт: http://localhost:%s  (статика: %s, данные: %s)", port, staticDir, dataDir)
	if app.adminToken == "" {
		log.Printf("ADMIN_TOKEN не задан: просмотр заявок через GET /api/orders отключён")
	}
	log.Fatal(srv.ListenAndServe())
}
