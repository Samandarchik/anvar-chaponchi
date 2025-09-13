package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
)

// JWT Secret Key
var jwtSecret = []byte("shop-backend-secret-key-2024")

// Bot Token and Admin ID
const (
	botToken        = "8157743798:AAELzxyyFLSMxbT-XL4l-3ZVmxVBXYOY0Ro"
	adminTelegramID = 1066137436
	uploadsDir      = "uploads"
	imagesDir       = "uploads/images"
	dataDir         = "data"
)

// ===== MODELS =====

type User struct {
	ID          uint   `json:"id"`
	Login       string `json:"login"` // Phone number
	TgID        int64  `json:"tg_id"`
	PhoneNumber string `json:"phone_number"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Username    string `json:"username"`
	IsAdmin     bool   `json:"is_admin"`
	IsActive    bool   `json:"is_active"`
	LastLogin   string `json:"last_login"`
	CreatedAt   string `json:"created_at"`
}

type Category struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	ImageURL string `json:"image_url"` // nullable
	Position int    `json:"position"`
}

type Product struct {
	ID           uint           `json:"id"`
	Name         string         `json:"name"`
	Price        float64        `json:"price"`
	ImageURLList []string       `json:"image_url_list"` // nullable
	SizeList     []string       `json:"size_list"`      // nullable
	CategoryID   uint           `json:"category_id"`    // nullable
	Category     string         `json:"category_name"`  // nullable
	Color        string         `json:"color"`          // nullable
	Gender       string         `json:"gender"`         // nullable
	Material     string         `json:"material"`       // nullable
	Description  string         `json:"description"`    // nullable
	Tags         []string       `json:"tags"`           // nullable
	TotalStock   int            `json:"total_stock"`    // nullable
	StockBySize  map[string]int `json:"stock_by_size"`  // nullable
	IsActive     bool           `json:"is_active"`
	ViewCount    int            `json:"view_count"`
	CreatedAt    string         `json:"created_at"`
}

type OrderProductItem struct {
	ProductID uint    `json:"product_id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Quantity  int     `json:"quantity"`
	Size      string  `json:"size"`
	Total     float64 `json:"total"`
}

type Order struct {
	ID              uint               `json:"id"`
	OrderNumber     string             `json:"order_number"` // 25-08-13-1
	UserID          uint               `json:"user_id"`
	User            User               `json:"user"`
	Products        []OrderProductItem `json:"products"`
	SubTotal        float64            `json:"sub_total"`
	DeliveryFee     float64            `json:"delivery_fee"`
	TotalPrice      float64            `json:"total_price"`
	Status          string             `json:"status"`         // waiting_confirmation, confirmed, preparing, shipped, delivered, rejected_by_user
	PaymentStatus   string             `json:"payment_status"` // pending, paid
	DeliveryAddress string             `json:"delivery_address"`
	DeliveryTime    string             `json:"delivery_time"` // nullable
	CustomerName    string             `json:"customer_name"`
	CustomerPhone   string             `json:"customer_phone"`
	CustomerNotes   string             `json:"customer_notes"` // nullable
	AdminNotes      string             `json:"admin_notes"`    // nullable
	CreatedAt       string             `json:"created_at"`
	UpdatedAt       string             `json:"updated_at"`
}

type CartItem struct {
	ProductID uint   `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Size      string `json:"size"`
}

// ===== REQUEST/RESPONSE MODELS =====

type RegisterRequest struct {
	Login     string `json:"login"`
	TgID      int64  `json:"tg_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

type LoginRequest struct {
	Phone string `json:"phone"`
	TgID  int64  `json:"tg_id"`
}

type AuthResponse struct {
	Success bool   `json:"success"`
	Token   string `json:"token"`
	User    User   `json:"user"`
	Message string `json:"message"`
}

type QuickOrderRequest struct {
	Products        []CartItem `json:"products"`
	DeliveryAddress string     `json:"delivery_address"`
}

type StatusUpdateRequest struct {
	Status     string `json:"status"`
	AdminNotes string `json:"admin_notes"`
}

type SearchParams struct {
	Query    string  `json:"query"`
	Category uint    `json:"category"`
	MinPrice float64 `json:"min_price"`
	MaxPrice float64 `json:"max_price"`
	Gender   string  `json:"gender"`
	Color    string  `json:"color"`
	Size     string  `json:"size"`
	Page     int     `json:"page"`
	Limit    int     `json:"limit"`
}

// ===== JWT CLAIMS =====

type Claims struct {
	UserID  uint  `json:"user_id"`
	TgID    int64 `json:"tg_id"`
	IsAdmin bool  `json:"is_admin"`
	jwt.RegisteredClaims
}

// ===== TELEGRAM MODELS =====

type TelegramMessage struct {
	ChatID      int64                 `json:"chat_id"`
	Text        string                `json:"text"`
	ParseMode   string                `json:"parse_mode,omitempty"`
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}

type InlineKeyboardButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data"`
}

type TelegramUpdate struct {
	UpdateID      int64          `json:"update_id"`
	Message       *TelegramMsg   `json:"message,omitempty"`
	CallbackQuery *CallbackQuery `json:"callback_query,omitempty"`
}

type TelegramMsg struct {
	MessageID int64         `json:"message_id"`
	From      *TelegramUser `json:"from"`
	Chat      *TelegramChat `json:"chat"`
	Text      string        `json:"text"`
	Contact   *Contact      `json:"contact,omitempty"`
}

type TelegramUser struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name,omitempty"`
	Username  string `json:"username,omitempty"`
}

type TelegramChat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type Contact struct {
	PhoneNumber string `json:"phone_number"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name,omitempty"`
	UserID      int64  `json:"user_id,omitempty"`
}

type CallbackQuery struct {
	ID   string        `json:"id"`
	From *TelegramUser `json:"from"`
	Data string        `json:"data"`
}

// ===== DATABASE =====

type Database struct {
	Users      []User     `json:"users"`
	Categories []Category `json:"categories"`
	Products   []Product  `json:"products"`
	Orders     []Order    `json:"orders"`
}

var db Database
var nextUserID uint = 1
var nextCategoryID uint = 1
var nextProductID uint = 1
var nextOrderID uint = 1

// ===== DATABASE FUNCTIONS =====

func initDirectories() {
	os.MkdirAll(imagesDir, 0755)
	os.MkdirAll(dataDir, 0755)
}

func loadDatabase() {
	// Load users
	loadUsers()
	// Load categories
	loadCategories()
	// Load products
	loadProducts()
	// Load orders
	loadOrders()
	// Update next IDs
	updateNextIDs()
}

func loadUsers() {
	file := filepath.Join(dataDir, "users.json")
	if _, err := os.Stat(file); os.IsNotExist(err) {
		db.Users = []User{}
		seedUsers()
		saveUsers()
		return
	}

	data, err := ioutil.ReadFile(file)
	if err != nil {
		log.Printf("Error reading users.json: %v", err)
		db.Users = []User{}
		return
	}

	if err := json.Unmarshal(data, &db.Users); err != nil {
		log.Printf("Error parsing users.json: %v", err)
		db.Users = []User{}
	}
}

func loadCategories() {
	file := filepath.Join(dataDir, "categories.json")
	if _, err := os.Stat(file); os.IsNotExist(err) {
		db.Categories = []Category{}
		seedCategories()
		saveCategories()
		return
	}

	data, err := ioutil.ReadFile(file)
	if err != nil {
		log.Printf("Error reading categories.json: %v", err)
		db.Categories = []Category{}
		return
	}

	if err := json.Unmarshal(data, &db.Categories); err != nil {
		log.Printf("Error parsing categories.json: %v", err)
		db.Categories = []Category{}
	}
}

func loadProducts() {
	file := filepath.Join(dataDir, "products.json")
	if _, err := os.Stat(file); os.IsNotExist(err) {
		db.Products = []Product{}
		seedProducts()
		saveProducts()
		return
	}

	data, err := ioutil.ReadFile(file)
	if err != nil {
		log.Printf("Error reading products.json: %v", err)
		db.Products = []Product{}
		return
	}

	if err := json.Unmarshal(data, &db.Products); err != nil {
		log.Printf("Error parsing products.json: %v", err)
		db.Products = []Product{}
	}
}

func loadOrders() {
	file := filepath.Join(dataDir, "orders.json")
	if _, err := os.Stat(file); os.IsNotExist(err) {
		db.Orders = []Order{}
		saveOrders()
		return
	}

	data, err := ioutil.ReadFile(file)
	if err != nil {
		log.Printf("Error reading orders.json: %v", err)
		db.Orders = []Order{}
		return
	}

	if err := json.Unmarshal(data, &db.Orders); err != nil {
		log.Printf("Error parsing orders.json: %v", err)
		db.Orders = []Order{}
	}
}

func saveUsers() {
	file := filepath.Join(dataDir, "users.json")
	data, _ := json.MarshalIndent(db.Users, "", "  ")
	ioutil.WriteFile(file, data, 0644)
}

func saveCategories() {
	file := filepath.Join(dataDir, "categories.json")
	data, _ := json.MarshalIndent(db.Categories, "", "  ")
	ioutil.WriteFile(file, data, 0644)
}

func saveProducts() {
	file := filepath.Join(dataDir, "products.json")
	data, _ := json.MarshalIndent(db.Products, "", "  ")
	ioutil.WriteFile(file, data, 0644)
}

func saveOrders() {
	file := filepath.Join(dataDir, "orders.json")
	data, _ := json.MarshalIndent(db.Orders, "", "  ")
	ioutil.WriteFile(file, data, 0644)
}

func updateNextIDs() {
	for _, user := range db.Users {
		if user.ID >= nextUserID {
			nextUserID = user.ID + 1
		}
	}
	for _, category := range db.Categories {
		if category.ID >= nextCategoryID {
			nextCategoryID = category.ID + 1
		}
	}
	for _, product := range db.Products {
		if product.ID >= nextProductID {
			nextProductID = product.ID + 1
		}
	}
	for _, order := range db.Orders {
		if order.ID >= nextOrderID {
			nextOrderID = order.ID + 1
		}
	}
}

// ===== SEED DATA =====

func seedUsers() {
	admin := User{
		ID:          1,
		Login:       "+998999999999",
		TgID:        adminTelegramID,
		PhoneNumber: "+998999999999",
		FirstName:   "Admin",
		LastName:    "User",
		Username:    "admin",
		IsAdmin:     true,
		IsActive:    true,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	db.Users = append(db.Users, admin)
	nextUserID = 2
}

func seedCategories() {
	categories := []Category{
		{ID: 1, Name: "Erkaklar kiyimi", ImageURL: "", Position: 1},
		{ID: 2, Name: "Ayollar kiyimi", ImageURL: "", Position: 2},
		{ID: 3, Name: "Poyabzallar", ImageURL: "", Position: 3},
		{ID: 4, Name: "Aksessuarlar", ImageURL: "", Position: 4},
	}
	db.Categories = categories
	nextCategoryID = 5
}

func seedProducts() {
	products := []Product{
		{
			ID:           1,
			Name:         "Classic T-shirt",
			Price:        50000,
			ImageURLList: []string{"/uploads/images/tshirt1.jpg"},
			SizeList:     []string{"S", "M", "L", "XL"},
			CategoryID:   1,
			Category:     "Erkaklar kiyimi",
			Color:        "Blue",
			Gender:       "Male",
			Material:     "Cotton",
			Description:  "Yumshoq va qulay klassik paxta t-shirt",
			Tags:         []string{"tshirt", "cotton", "casual"},
			TotalStock:   50,
			StockBySize:  map[string]int{"S": 10, "M": 20, "L": 15, "XL": 5},
			IsActive:     true,
			ViewCount:    0,
			CreatedAt:    time.Now().Format(time.RFC3339),
		},
		{
			ID:           2,
			Name:         "Slim Fit Jeans",
			Price:        150000,
			ImageURLList: []string{"/uploads/images/jeans1.jpg"},
			SizeList:     []string{"28", "30", "32", "34", "36"},
			CategoryID:   1,
			Category:     "Erkaklar kiyimi",
			Color:        "Dark Blue",
			Gender:       "Male",
			Material:     "Denim",
			Description:  "Zamonaviy slim fit jeans",
			Tags:         []string{"jeans", "denim", "slim"},
			TotalStock:   30,
			StockBySize:  map[string]int{"28": 5, "30": 8, "32": 10, "34": 5, "36": 2},
			IsActive:     true,
			ViewCount:    0,
			CreatedAt:    time.Now().Format(time.RFC3339),
		},
	}
	db.Products = products
	nextProductID = 3
}

// ===== JWT FUNCTIONS =====

func generateJWT(user User) (string, error) {
	claims := Claims{
		UserID:  user.ID,
		TgID:    user.TgID,
		IsAdmin: user.IsAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour * 30)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func validateJWT(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// ===== MIDDLEWARE =====

func authenticateUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header kerak", http.StatusUnauthorized)
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
		claims, err := validateJWT(tokenString)
		if err != nil {
			http.Error(w, "Noto'g'ri token", http.StatusUnauthorized)
			return
		}

		r.Header.Set("User-ID", fmt.Sprintf("%d", claims.UserID))
		r.Header.Set("User-TgID", fmt.Sprintf("%d", claims.TgID))
		r.Header.Set("User-IsAdmin", fmt.Sprintf("%t", claims.IsAdmin))

		next(w, r)
	}
}

func requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return authenticateUser(func(w http.ResponseWriter, r *http.Request) {
		isAdmin := r.Header.Get("User-IsAdmin")
		if isAdmin != "true" {
			http.Error(w, "Admin huquqlari kerak", http.StatusForbidden)
			return
		}
		next(w, r)
	})
}

// ===== HELPER FUNCTIONS =====

func findUserByTgID(tgID int64) *User {
	for i := range db.Users {
		if db.Users[i].TgID == tgID {
			return &db.Users[i]
		}
	}
	return nil
}

func findUserByID(id uint) *User {
	for i := range db.Users {
		if db.Users[i].ID == id {
			return &db.Users[i]
		}
	}
	return nil
}

func findProductByID(id uint) *Product {
	for i := range db.Products {
		if db.Products[i].ID == id {
			return &db.Products[i]
		}
	}
	return nil
}

func findOrderByID(id uint) *Order {
	for i := range db.Orders {
		if db.Orders[i].ID == id {
			return &db.Orders[i]
		}
	}
	return nil
}

func findOrderIndex(id uint) int {
	for i, order := range db.Orders {
		if order.ID == id {
			return i
		}
	}
	return -1
}

func getCurrentUser(r *http.Request) *User {
	userIDStr := r.Header.Get("User-ID")
	if userIDStr == "" {
		return nil
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		return nil
	}

	return findUserByID(uint(userID))
}

func generateOrderNumber() string {
	now := time.Now()

	// Count today's orders
	today := now.Format("2006-01-02")
	todayCount := 0

	for _, order := range db.Orders {
		orderDate := order.CreatedAt[:10] // YYYY-MM-DD
		if orderDate == today {
			todayCount++
		}
	}

	// Format: 25-08-13-1 (yy-mm-dd-sequence)
	return fmt.Sprintf("%02d-%02d-%02d-%d",
		now.Year()%100, now.Month(), now.Day(), todayCount+1)
}

// ===== TELEGRAM FUNCTIONS =====

func sendTelegramMessage(chatID int64, text string) error {
	msg := TelegramMessage{
		ChatID:    chatID,
		Text:      text,
		ParseMode: "Markdown",
	}

	return sendTelegramRequest("sendMessage", msg)
}

func sendTelegramMessageWithKeyboard(chatID int64, text string, keyboard *InlineKeyboardMarkup) error {
	msg := TelegramMessage{
		ChatID:      chatID,
		Text:        text,
		ParseMode:   "Markdown",
		ReplyMarkup: keyboard,
	}

	return sendTelegramRequest("sendMessage", msg)
}

func sendTelegramRequest(method string, payload interface{}) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/%s", botToken, method)

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("telegram API error: %s", string(body))
	}

	return nil
}

func createConfirmationKeyboard(orderID uint) *InlineKeyboardMarkup {
	return &InlineKeyboardMarkup{
		InlineKeyboard: [][]InlineKeyboardButton{
			{
				{
					Text:         "✅ Tasdiqlash",
					CallbackData: fmt.Sprintf("confirm_order_%d", orderID),
				},
				{
					Text:         "❌ Rad etish",
					CallbackData: fmt.Sprintf("reject_order_%d", orderID),
				},
			},
		},
	}
}

func sendOrderConfirmationToUser(order Order) {
	message := fmt.Sprintf(`🛍 *Buyurtma tasdiqlash*

📦 *Buyurtma:* %s
💰 *Jami summa:* %.0f so'm
📍 *Manzil:* %s

📋 *Mahsulotlar:*`,
		order.OrderNumber,
		order.TotalPrice,
		order.DeliveryAddress)

	for _, product := range order.Products {
		message += fmt.Sprintf("\n• %s x%d (%s) - %.0f so'm",
			product.Name,
			product.Quantity,
			product.Size,
			product.Total)
	}

	message += "\n\n❓ Buyurtmani tasdiqlaysizmi?"

	keyboard := createConfirmationKeyboard(order.ID)
	sendTelegramMessageWithKeyboard(order.User.TgID, message, keyboard)
}

func sendOrderNotificationToAdmin(order Order, action string) {
	var message string

	switch action {
	case "confirmed":
		message = fmt.Sprintf(`✅ *Buyurtma tasdiqlandi!*

📦 *Buyurtma:* %s
👤 *Mijoz:* %s (%s)
📍 *Manzil:* %s
💰 *Summa:* %.0f so'm

📋 *Mahsulotlar:*`,
			order.OrderNumber,
			order.CustomerName,
			order.CustomerPhone,
			order.DeliveryAddress,
			order.TotalPrice)

	case "rejected":
		message = fmt.Sprintf(`❌ *Buyurtma rad etildi*

📦 *Buyurtma:* %s
👤 *Mijoz:* %s (%s)
💰 *Summa:* %.0f so'm

⚠️ Mijoz buyurtmani o'zi rad etdi.`,
			order.OrderNumber,
			order.CustomerName,
			order.CustomerPhone,
			order.TotalPrice)
	}

	for _, product := range order.Products {
		message += fmt.Sprintf("\n• %s x%d (%s) - %.0f so'm",
			product.Name,
			product.Quantity,
			product.Size,
			product.Total)
	}

	sendTelegramMessage(adminTelegramID, message)
}

func sendStatusUpdateToUser(order Order) {
	var message string

	switch order.Status {
	case "preparing":
		message = fmt.Sprintf(`👨‍🍳 *Buyurtmangiz tayyorlanmoqda*

📦 *Buyurtma:* %s
⏳ Buyurtmangiz hozir tayyorlanmoqda...`, order.OrderNumber)

	case "shipped":
		message = fmt.Sprintf(`🚚 *Buyurtmangiz yo'lda*

📦 *Buyurtma:* %s
🚛 Buyurtmangiz yetkazib berish uchun yuborildi!`, order.OrderNumber)

	case "delivered":
		message = fmt.Sprintf(`✅ *Buyurtma yetkazib berildi*

📦 *Buyurtma:* %s
🎉 Buyurtmangiz muvaffaqiyatli yetkazib berildi!

⭐ Bizni baholashni unutmang!`, order.OrderNumber)
	}

	if message != "" {
		sendTelegramMessage(order.User.TgID, message)
	}
}

// ===== API HANDLERS =====

// Auth Handlers
func registerUser(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Noto'g'ri ma'lumot formati", http.StatusBadRequest)
		return
	}

	// Check if user exists
	if findUserByTgID(req.TgID) != nil {
		http.Error(w, "Bu foydalanuvchi allaqachon ro'yxatdan o'tgan", http.StatusConflict)
		return
	}

	user := User{
		ID:          nextUserID,
		Login:       req.Login,
		TgID:        req.TgID,
		PhoneNumber: req.Login,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Username:    req.Username,
		IsAdmin:     req.TgID == adminTelegramID,
		IsActive:    true,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	nextUserID++

	db.Users = append(db.Users, user)
	saveUsers()

	token, err := generateJWT(user)
	if err != nil {
		http.Error(w, "Token yaratishda xatolik", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(AuthResponse{
		Success: true,
		Token:   token,
		User:    user,
		Message: "Muvaffaqiyatli ro'yxatdan o'tildi",
	})
}

func loginUser(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Noto'g'ri ma'lumot formati", http.StatusBadRequest)
		return
	}

	user := findUserByTgID(req.TgID)
	if user == nil {
		http.Error(w, "Foydalanuvchi topilmadi", http.StatusNotFound)
		return
	}

	// Update last login
	user.LastLogin = time.Now().Format(time.RFC3339)
	saveUsers()

	token, err := generateJWT(*user)
	if err != nil {
		http.Error(w, "Token yaratishda xatolik", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(AuthResponse{
		Success: true,
		Token:   token,
		User:    *user,
		Message: "Muvaffaqiyatli tizimga kirildi",
	})
}

func getCurrentUserInfo(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)
	if user == nil {
		http.Error(w, "Foydalanuvchi topilmadi", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// Category Handlers
func getCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(db.Categories)
}

// Product Handlers
func getProducts(w http.ResponseWriter, r *http.Request) {
	// Query parameters
	categoryIDStr := r.URL.Query().Get("category_id")
	featured := r.URL.Query().Get("featured")

	var filteredProducts []Product

	for _, product := range db.Products {
		if !product.IsActive {
			continue
		}

		// Filter by category
		if categoryIDStr != "" {
			categoryID, err := strconv.Atoi(categoryIDStr)
			if err == nil && product.CategoryID != uint(categoryID) {
				continue
			}
		}

		// Filter featured (first 6 products for now)
		if featured == "true" && len(filteredProducts) >= 6 {
			break
		}

		filteredProducts = append(filteredProducts, product)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(filteredProducts)
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Noto'g'ri ID", http.StatusBadRequest)
		return
	}

	product := findProductByID(uint(id))
	if product == nil {
		http.Error(w, "Mahsulot topilmadi", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func incrementProductView(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Noto'g'ri ID", http.StatusBadRequest)
		return
	}

	for i := range db.Products {
		if db.Products[i].ID == uint(id) {
			db.Products[i].ViewCount++
			saveProducts()
			break
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func searchProducts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	categoryStr := r.URL.Query().Get("category")
	minPriceStr := r.URL.Query().Get("min_price")
	maxPriceStr := r.URL.Query().Get("max_price")
	gender := r.URL.Query().Get("gender")
	color := r.URL.Query().Get("color")
	size := r.URL.Query().Get("size")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	// Parse parameters
	var categoryID uint
	if categoryStr != "" {
		if cat, err := strconv.Atoi(categoryStr); err == nil {
			categoryID = uint(cat)
		}
	}

	var minPrice, maxPrice float64
	if minPriceStr != "" {
		minPrice, _ = strconv.ParseFloat(minPriceStr, 64)
	}
	if maxPriceStr != "" {
		maxPrice, _ = strconv.ParseFloat(maxPriceStr, 64)
	}

	page := 1
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	limit := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// Filter products
	var filteredProducts []Product

	for _, product := range db.Products {
		if !product.IsActive {
			continue
		}

		// Text search
		if query != "" {
			found := false
			queryLower := strings.ToLower(query)

			if strings.Contains(strings.ToLower(product.Name), queryLower) ||
				strings.Contains(strings.ToLower(product.Description), queryLower) {
				found = true
			}

			for _, tag := range product.Tags {
				if strings.Contains(strings.ToLower(tag), queryLower) {
					found = true
					break
				}
			}

			if !found {
				continue
			}
		}

		// Category filter
		if categoryID > 0 && product.CategoryID != categoryID {
			continue
		}

		// Price filter
		if minPrice > 0 && product.Price < minPrice {
			continue
		}
		if maxPrice > 0 && product.Price > maxPrice {
			continue
		}

		// Gender filter
		if gender != "" && strings.ToLower(product.Gender) != strings.ToLower(gender) {
			continue
		}

		// Color filter
		if color != "" && strings.ToLower(product.Color) != strings.ToLower(color) {
			continue
		}

		// Size filter
		if size != "" {
			found := false
			for _, s := range product.SizeList {
				if strings.ToLower(s) == strings.ToLower(size) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		filteredProducts = append(filteredProducts, product)
	}

	// Pagination
	total := len(filteredProducts)
	totalPages := (total + limit - 1) / limit
	start := (page - 1) * limit
	end := start + limit

	if start >= total {
		filteredProducts = []Product{}
	} else {
		if end > total {
			end = total
		}
		filteredProducts = filteredProducts[start:end]
	}

	response := map[string]interface{}{
		"products":    filteredProducts,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": totalPages,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Order Handlers
func createQuickOrder(w http.ResponseWriter, r *http.Request) {
	var req QuickOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Noto'g'ri ma'lumot formati", http.StatusBadRequest)
		return
	}

	user := getCurrentUser(r)
	if user == nil {
		http.Error(w, "Foydalanuvchi topilmadi", http.StatusUnauthorized)
		return
	}

	// Calculate prices
	var totalPrice float64 = 0
	var orderProducts []OrderProductItem

	for _, item := range req.Products {
		product := findProductByID(item.ProductID)
		if product == nil {
			continue
		}

		itemTotal := product.Price * float64(item.Quantity)
		totalPrice += itemTotal

		orderProducts = append(orderProducts, OrderProductItem{
			ProductID: item.ProductID,
			Name:      product.Name,
			Price:     product.Price,
			Quantity:  item.Quantity,
			Size:      item.Size,
			Total:     itemTotal,
		})
	}

	deliveryFee := float64(10000) // 10,000 so'm
	finalTotal := totalPrice + deliveryFee

	// Create order
	order := Order{
		ID:              nextOrderID,
		OrderNumber:     generateOrderNumber(),
		UserID:          user.ID,
		User:            *user,
		Products:        orderProducts,
		SubTotal:        totalPrice,
		DeliveryFee:     deliveryFee,
		TotalPrice:      finalTotal,
		Status:          "waiting_confirmation",
		PaymentStatus:   "pending",
		DeliveryAddress: req.DeliveryAddress,
		CustomerName:    user.FirstName + " " + user.LastName,
		CustomerPhone:   user.PhoneNumber,
		CreatedAt:       time.Now().Format(time.RFC3339),
		UpdatedAt:       time.Now().Format(time.RFC3339),
	}
	nextOrderID++

	db.Orders = append(db.Orders, order)
	saveOrders()

	// Send telegram confirmation
	go sendOrderConfirmationToUser(order)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"order_id":     order.ID,
		"order_number": order.OrderNumber,
		"total_price":  finalTotal,
		"message":      "Buyurtma yaratildi! Telegram botda tasdiqlang.",
	})
}

func getOrders(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)
	if user == nil {
		http.Error(w, "Foydalanuvchi topilmadi", http.StatusNotFound)
		return
	}

	var orders []Order

	if user.IsAdmin {
		orders = db.Orders
	} else {
		for _, order := range db.Orders {
			if order.UserID == user.ID {
				orders = append(orders, order)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

func updateOrderStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Noto'g'ri ID", http.StatusBadRequest)
		return
	}

	var req StatusUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Noto'g'ri ma'lumot formati", http.StatusBadRequest)
		return
	}

	orderIndex := findOrderIndex(uint(id))
	if orderIndex == -1 {
		http.Error(w, "Buyurtma topilmadi", http.StatusNotFound)
		return
	}

	order := &db.Orders[orderIndex]
	order.Status = req.Status
	order.AdminNotes = req.AdminNotes
	order.UpdatedAt = time.Now().Format(time.RFC3339)

	saveOrders()

	// Send status update to user
	go sendStatusUpdateToUser(*order)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Status yangilandi",
	})
}

// Telegram Webhook
func telegramWebhook(w http.ResponseWriter, r *http.Request) {
	var update TelegramUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Handle callback queries (button presses)
	if update.CallbackQuery != nil {
		handleCallbackQuery(update.CallbackQuery)
	}

	// Handle text messages
	if update.Message != nil {
		handleMessage(update.Message)
	}

	w.WriteHeader(http.StatusOK)
}

func handleMessage(msg *TelegramMsg) {
	// Handle contact sharing
	if msg.Contact != nil {
		handleContactMessage(msg)
		return
	}

	// Handle text commands
	if msg.Text == "/start" {
		handleStartCommand(msg)
	}
}

func handleContactMessage(msg *TelegramMsg) {
	contact := msg.Contact
	userTgID := msg.From.ID

	// Create or update user
	user := findUserByTgID(userTgID)
	if user == nil {
		user = &User{
			ID:          nextUserID,
			Login:       contact.PhoneNumber,
			TgID:        userTgID,
			PhoneNumber: contact.PhoneNumber,
			FirstName:   contact.FirstName,
			LastName:    contact.LastName,
			Username:    msg.From.Username,
			IsAdmin:     userTgID == adminTelegramID,
			IsActive:    true,
			CreatedAt:   time.Now().Format(time.RFC3339),
		}
		nextUserID++
		db.Users = append(db.Users, *user)
	} else {
		user.PhoneNumber = contact.PhoneNumber
		user.FirstName = contact.FirstName
		user.LastName = contact.LastName
	}

	saveUsers()

	// Send login link
	message := fmt.Sprintf(`✅ *Ro'yxatdan o'tdingiz!*

👤 *Login:* %s
🔑 *Password:* %d

🌐 Saytga kirish uchun:
[🛒 Do'konga o'tish](https://yourdomain.com/login?phone=%s&password=%d)`,
		user.PhoneNumber,
		user.TgID,
		user.PhoneNumber,
		user.TgID)

	sendTelegramMessage(userTgID, message)
}

func handleStartCommand(msg *TelegramMsg) {
	message := `🛍 *Assalomu alaykum! Shop botiga xush kelibsiz!*

Buyurtma berish uchun telefon raqamingizni ulashing:`

	// Create contact request keyboard
	keyboard := &InlineKeyboardMarkup{
		InlineKeyboard: [][]InlineKeyboardButton{
			{
				{
					Text:         "📞 Telefon raqamni ulashish",
					CallbackData: "request_contact",
				},
			},
		},
	}

	sendTelegramMessageWithKeyboard(msg.From.ID, message, keyboard)
}

func handleCallbackQuery(callback *CallbackQuery) {
	data := callback.Data
	userTgID := callback.From.ID

	if strings.HasPrefix(data, "confirm_order_") {
		orderIDStr := strings.Replace(data, "confirm_order_", "", 1)
		if orderID, err := strconv.Atoi(orderIDStr); err == nil {
			confirmOrderByUser(uint(orderID), userTgID)
		}
	} else if strings.HasPrefix(data, "reject_order_") {
		orderIDStr := strings.Replace(data, "reject_order_", "", 1)
		if orderID, err := strconv.Atoi(orderIDStr); err == nil {
			rejectOrderByUser(uint(orderID), userTgID)
		}
	} else if data == "request_contact" {
		// Send contact request message
		message := `📱 Telefon raqamingizni ulashish uchun quyidagi tugmani bosing:

⚠️ Bu telegram mobil ilovasida ishlaydi. Agar siz kompyuterda bo'lsangiz, telefonda botni oching.`

		sendTelegramMessage(userTgID, message)
	}
}

func confirmOrderByUser(orderID uint, userTgID int64) {
	orderIndex := findOrderIndex(orderID)
	if orderIndex == -1 {
		return
	}

	order := &db.Orders[orderIndex]
	if order.User.TgID != userTgID {
		return
	}

	order.Status = "confirmed"
	order.UpdatedAt = time.Now().Format(time.RFC3339)
	saveOrders()

	message := fmt.Sprintf(`✅ *Buyurtma tasdiqlandi!*

📦 *Buyurtma:* %s
💰 *Summa:* %.0f so'm

🚚 Buyurtmangiz tez orada tayyorlanadi va yetkazib beriladi.

📞 Aloqa: @youradmin`,
		order.OrderNumber,
		order.TotalPrice)

	sendTelegramMessage(userTgID, message)

	// Notify admin
	go sendOrderNotificationToAdmin(*order, "confirmed")
}

func rejectOrderByUser(orderID uint, userTgID int64) {
	orderIndex := findOrderIndex(orderID)
	if orderIndex == -1 {
		return
	}

	order := &db.Orders[orderIndex]
	if order.User.TgID != userTgID {
		return
	}

	order.Status = "rejected_by_user"
	order.UpdatedAt = time.Now().Format(time.RFC3339)
	saveOrders()

	message := fmt.Sprintf(`❌ *Buyurtma rad etildi*

📦 *Buyurtma:* %s

Buyurtmangiz bekor qilindi. Yangi buyurtma berish uchun saytga boring.

🌐 [Saytga o'tish](https://yourdomain.com)`,
		order.OrderNumber)

	sendTelegramMessage(userTgID, message)

	// Notify admin
	go sendOrderNotificationToAdmin(*order, "rejected")
}

// Static file serving
func serveFiles(w http.ResponseWriter, r *http.Request) {
	http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads/"))).ServeHTTP(w, r)
}

// ===== ROUTES =====

func setupRoutes() *mux.Router {
	router := mux.NewRouter()

	// Static files
	router.PathPrefix("/uploads/").HandlerFunc(serveFiles)

	// Telegram webhook
	router.HandleFunc("/webhook/telegram", telegramWebhook).Methods("POST")

	// API routes
	api := router.PathPrefix("/api").Subrouter()

	// Auth
	api.HandleFunc("/auth/register", registerUser).Methods("POST")
	api.HandleFunc("/auth/login", loginUser).Methods("POST")
	api.HandleFunc("/auth/me", authenticateUser(getCurrentUserInfo)).Methods("GET")

	// Categories
	api.HandleFunc("/categories", getCategories).Methods("GET")

	// Products
	api.HandleFunc("/products", getProducts).Methods("GET")
	api.HandleFunc("/products/search", searchProducts).Methods("GET")
	api.HandleFunc("/products/{id}", getProduct).Methods("GET")
	api.HandleFunc("/products/{id}/view", incrementProductView).Methods("POST")

	// Orders
	api.HandleFunc("/orders/quick", authenticateUser(createQuickOrder)).Methods("POST")
	api.HandleFunc("/orders", authenticateUser(getOrders)).Methods("GET")
	api.HandleFunc("/orders/{id}/status", requireAdmin(updateOrderStatus)).Methods("PUT")

	return router
}

// ===== MAIN =====

func main() {
	// Initialize
	initDirectories()
	loadDatabase()

	// Setup routes
	router := setupRoutes()

	// Start server
	fmt.Println("🚀 Shop Backend Server ishga tushdi!")
	fmt.Printf("🌐 Server: http://localhost:8080\n")
	fmt.Printf("📊 Ma'lumotlar: data/ papkasida\n")
	fmt.Printf("📁 Rasmlar: %s\n", imagesDir)
	fmt.Printf("👑 Admin Telegram ID: %d\n", adminTelegramID)
	fmt.Printf("🤖 Bot Token: %s\n", botToken)
	fmt.Println("🔑 JWT Authentication yoqilgan")
	fmt.Println("📱 Telegram Bot Integration yoqilgan")

	log.Fatal(http.ListenAndServe(":8080", router))
}
