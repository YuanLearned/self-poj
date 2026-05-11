package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"gin-demo/dal"
	"gin-demo/ent"
	"gin-demo/internal/database"
	"gin-demo/internal/response"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) func() {
	gin.SetMode(gin.TestMode)

	db, err := ent.Open("sqlite3", ":memory:?_fk=1")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	if err := db.Schema.Create(context.Background()); err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	database.DB = &database.Database{Client: db}

	return func() {
		db.Close()
	}
}

func TestCreateUser(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	r := gin.New()
	r.POST("/api/v1/users", CreateUser)

	reqBody := CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
		Age:      25,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var resp response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}

	if resp.Code != http.StatusCreated {
		t.Errorf("Expected code %d, got %d", http.StatusCreated, resp.Code)
	}

	if resp.Message != "User created successfully" {
		t.Errorf("Expected message 'User created successfully', got '%s'", resp.Message)
	}
}

func TestCreateProduct(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	r := gin.New()
	r.POST("/api/v1/products", CreateProduct)

	reqBody := CreateProductRequest{
		Name:        "Laptop",
		Description: "High performance laptop",
		Price:       999.99,
		Stock:       10,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var resp response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}

	if resp.Code != http.StatusCreated {
		t.Errorf("Expected code %d, got %d", http.StatusCreated, resp.Code)
	}

	if resp.Message != "Product created successfully" {
		t.Errorf("Expected message 'Product created successfully', got '%s'", resp.Message)
	}
}

func TestGetProduct(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	productDAL := dal.NewProductDAL(database.GetClient())
	product, err := productDAL.CreateProduct(context.Background(), "Test Product", "Description", 99.99, 5)
	if err != nil {
		t.Fatalf("Failed to create test product: %v", err)
	}

	r := gin.New()
	r.GET("/api/v1/products/:id", GetProduct)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/"+product.ID, nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestListProducts(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	productDAL := dal.NewProductDAL(database.GetClient())
	_, err := productDAL.CreateProduct(context.Background(), "Product 1", "Description 1", 10.00, 1)
	if err != nil {
		t.Fatalf("Failed to create test product: %v", err)
	}
	_, err = productDAL.CreateProduct(context.Background(), "Product 2", "Description 2", 20.00, 2)
	if err != nil {
		t.Fatalf("Failed to create test product: %v", err)
	}

	r := gin.New()
	r.GET("/api/v1/products", ListProducts)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}

	if resp.Code != http.StatusOK {
		t.Errorf("Expected code %d, got %d", http.StatusOK, resp.Code)
	}

	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Error("Expected data to be a map")
		return
	}

	if count, ok := data["total"].(float64); !ok || int(count) != 2 {
		t.Errorf("Expected count 2, got %v", data["total"])
	}
}

func TestUpdateProduct(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	productDAL := dal.NewProductDAL(database.GetClient())
	product, err := productDAL.CreateProduct(context.Background(), "Original Name", "Description", 50.00, 5)
	if err != nil {
		t.Fatalf("Failed to create test product: %v", err)
	}

	r := gin.New()
	r.PUT("/api/v1/products/:id", UpdateProduct)

	reqBody := UpdateProductRequest{
		Name:  "Updated Name",
		Price: 75.00,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/products/"+product.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestDeleteProduct(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	productDAL := dal.NewProductDAL(database.GetClient())
	product, err := productDAL.CreateProduct(context.Background(), "To Delete", "Description", 10.00, 1)
	if err != nil {
		t.Fatalf("Failed to create test product: %v", err)
	}

	r := gin.New()
	r.DELETE("/api/v1/products/:id", DeleteProduct)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/products/"+product.ID, nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}
