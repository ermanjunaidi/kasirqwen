package handlers

import (
	"database/sql"
	"encoding/json"
	"kasirqwen/database"
	"kasirqwen/models"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ============ PRODUCTS HANDLERS ============

func GetProducts(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	search := r.URL.Query().Get("search")
	category := r.URL.Query().Get("category")
	warehouseID := r.URL.Query().Get("warehouse_id")

	// Default to user's warehouse if not specified and not owner
	if warehouseID == "" && claims.RoleName != "owner" {
		warehouseID = strconv.FormatInt(claims.WarehouseID, 10)
	}

	query := `
		SELECT p.id, p.name, p.price, p.category, COALESCE(p.barcode, '') as barcode, 
			   COALESCE(p.description, '') as description, p.is_active, p.created_at,
			   COALESCE(ps.stock, 0) as stock
		FROM products p
		LEFT JOIN product_stock ps ON p.id = ps.product_id AND ps.warehouse_id = ?
		WHERE p.is_active = 1`
	args := []interface{}{warehouseID}

	if search != "" {
		query += ` AND (p.name LIKE ? OR p.barcode LIKE ?)`
		args = append(args, "%"+search+"%", "%"+search+"%")
	}

	if category != "" {
		query += ` AND p.category = ?`
		args = append(args, category)
	}

	query += ` ORDER BY p.name ASC`

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		var p models.Product
		err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Category, &p.Barcode, &p.Description, &p.IsActive, &p.CreatedAt, &p.Stock)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		p.WarehouseID, _ = strconv.ParseInt(warehouseID, 10, 64)
		products = append(products, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func GetProductByID(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/products/")

	var product models.Product
	err := database.DB.QueryRow(`
		SELECT p.id, p.name, p.price, p.category, COALESCE(p.barcode, '') as barcode,
			   COALESCE(p.description, '') as description, p.is_active, p.created_at
		FROM products p WHERE p.id = ?
	`, id).Scan(&product.ID, &product.Name, &product.Price, &product.Category, &product.Barcode, &product.Description, &product.IsActive, &product.CreatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get stock for user's warehouse
	warehouseID := claims.WarehouseID
	if claims.RoleName == "owner" {
		whParam := r.URL.Query().Get("warehouse_id")
		if whParam != "" {
			warehouseID, _ = strconv.ParseInt(whParam, 10, 64)
		}
	}

	database.DB.QueryRow(`SELECT COALESCE(stock, 0) FROM product_stock WHERE product_id = ? AND warehouse_id = ?`, id, warehouseID).Scan(&product.Stock)
	product.WarehouseID = warehouseID

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func CreateProduct(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "products_write") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if product.Name == "" || product.Price == 0 {
		http.Error(w, "Name and price are required", http.StatusBadRequest)
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	result, err := tx.Exec(
		`INSERT INTO products (name, price, category, barcode, description, is_active) VALUES (?, ?, ?, ?, ?, ?)`,
		product.Name, product.Price, product.Category, product.Barcode, product.Description, product.IsActive,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			http.Error(w, "Barcode already exists", http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	product.ID = id

	// Initialize stock for all warehouses
	var warehouses []int64
	if claims.RoleName == "owner" && product.WarehouseID > 0 {
		warehouses = []int64{product.WarehouseID}
	} else {
		// Get all warehouses
		rows, err := database.DB.Query(`SELECT id FROM warehouses WHERE is_active = 1`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var whID int64
			rows.Scan(&whID)
			warehouses = append(warehouses, whID)
		}
	}

	// If no warehouses found, use default
	if len(warehouses) == 0 {
		warehouses = append(warehouses, 1)
	}

	for _, whID := range warehouses {
		_, err := tx.Exec(`INSERT INTO product_stock (product_id, warehouse_id, stock) VALUES (?, ?, ?)`, id, whID, product.Stock)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	err = tx.Commit()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(product)
}

func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "products_write") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/products/")

	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(
		`UPDATE products SET name = ?, price = ?, category = ?, barcode = ?, description = ?, is_active = ? WHERE id = ?`,
		product.Name, product.Price, product.Category, product.Barcode, product.Description, product.IsActive, id,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			http.Error(w, "Barcode already exists", http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "products_write") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/products/")

	// Soft delete
	_, err := database.DB.Exec(`UPDATE products SET is_active = 0 WHERE id = ?`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func GetCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`SELECT DISTINCT category FROM products WHERE category != '' AND is_active = 1`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	categories := []string{}
	for rows.Next() {
		var cat string
		rows.Scan(&cat)
		categories = append(categories, cat)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}

// ============ STOCK MANAGEMENT HANDLERS ============

func GetProductStock(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	productID := r.URL.Query().Get("product_id")
	warehouseID := r.URL.Query().Get("warehouse_id")

	query := `
		SELECT ps.id, ps.product_id, ps.warehouse_id, ps.stock, ps.min_stock, ps.updated_at,
			   p.name as product_name, w.name as warehouse_name
		FROM product_stock ps
		JOIN products p ON ps.product_id = p.id
		JOIN warehouses w ON ps.warehouse_id = w.id
		WHERE 1=1`
	args := []interface{}{}

	if productID != "" {
		query += ` AND ps.product_id = ?`
		args = append(args, productID)
	}

	if warehouseID != "" {
		query += ` AND ps.warehouse_id = ?`
		args = append(args, warehouseID)
	} else if claims.RoleName != "owner" {
		query += ` AND ps.warehouse_id = ?`
		args = append(args, claims.WarehouseID)
	}

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	stocks := []models.ProductStock{}
	for rows.Next() {
		var s models.ProductStock
		err := rows.Scan(&s.ID, &s.ProductID, &s.WarehouseID, &s.Stock, &s.MinStock, &s.UpdatedAt, &s.ProductName, &s.WarehouseName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		stocks = append(stocks, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stocks)
}

func AdjustStock(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "stock_write") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var req models.StockAdjustmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if !HasPermissionToWarehouse(claims, req.WarehouseID) {
		http.Error(w, "Forbidden: Cannot access this warehouse", http.StatusForbidden)
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Get current stock
	var currentStock int64
	err = tx.QueryRow(`SELECT stock FROM product_stock WHERE product_id = ? AND warehouse_id = ?`, req.ProductID, req.WarehouseID).Scan(&currentStock)
	if err == sql.ErrNoRows {
		// Initialize stock
		tx.Exec(`INSERT INTO product_stock (product_id, warehouse_id, stock) VALUES (?, ?, ?)`, req.ProductID, req.WarehouseID, 0)
		currentStock = 0
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Calculate new stock
	var newStock int64
	var movementType string
	if req.Type == "in" {
		newStock = currentStock + req.Quantity
		movementType = "in"
	} else {
		newStock = currentStock - req.Quantity
		if newStock < 0 {
			http.Error(w, "Insufficient stock", http.StatusBadRequest)
			return
		}
		movementType = "out"
	}

	// Update stock
	_, err = tx.Exec(`UPDATE product_stock SET stock = ?, updated_at = ? WHERE product_id = ? AND warehouse_id = ?`, newStock, time.Now(), req.ProductID, req.WarehouseID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Record stock movement
	tx.Exec(`INSERT INTO stock_movements (product_id, warehouse_id, user_id, movement_type, quantity, notes) VALUES (?, ?, ?, ?, ?, ?)`,
		req.ProductID, req.WarehouseID, claims.UserID, movementType, req.Quantity, req.Notes)

	tx.Commit()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func GetStockMovements(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	productID := r.URL.Query().Get("product_id")
	warehouseID := r.URL.Query().Get("warehouse_id")

	query := `
		SELECT sm.id, sm.product_id, sm.warehouse_id, sm.user_id, sm.movement_type, sm.quantity,
			   sm.reference_type, sm.reference_id, sm.notes, sm.created_at,
			   p.name as product_name, w.name as warehouse_name, u.name as user_name
		FROM stock_movements sm
		JOIN products p ON sm.product_id = p.id
		JOIN warehouses w ON sm.warehouse_id = w.id
		LEFT JOIN users u ON sm.user_id = u.id
		WHERE 1=1`
	args := []interface{}{}

	if productID != "" {
		query += ` AND sm.product_id = ?`
		args = append(args, productID)
	}

	if warehouseID != "" {
		query += ` AND sm.warehouse_id = ?`
		args = append(args, warehouseID)
	} else if claims.RoleName != "owner" {
		query += ` AND sm.warehouse_id = ?`
		args = append(args, claims.WarehouseID)
	}

	query += ` ORDER BY sm.created_at DESC LIMIT 100`

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	movements := []models.StockMovement{}
	for rows.Next() {
		var m models.StockMovement
		err := rows.Scan(&m.ID, &m.ProductID, &m.WarehouseID, &m.UserID, &m.MovementType, &m.Quantity, &m.ReferenceType, &m.ReferenceID, &m.Notes, &m.CreatedAt, &m.ProductName, &m.WarehouseName, &m.UserName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		movements = append(movements, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movements)
}
