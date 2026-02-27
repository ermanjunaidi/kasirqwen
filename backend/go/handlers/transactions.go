package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"kasirqwen/database"
	"kasirqwen/models"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ============ TRANSACTIONS HANDLERS ============

func CreateTransaction(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "pos_write") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var req models.TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "No items in transaction", http.StatusBadRequest)
		return
	}

	// Use user's warehouse if not specified
	warehouseID := req.WarehouseID
	if warehouseID == 0 {
		warehouseID = claims.WarehouseID
	}

	if !HasPermissionToWarehouse(claims, warehouseID) {
		http.Error(w, "Forbidden: Cannot access this warehouse", http.StatusForbidden)
		return
	}

	var totalAmount int64 = 0
	for _, item := range req.Items {
		totalAmount += item.Price * item.Quantity
	}

	changeAmount := req.PaymentAmount - totalAmount
	if changeAmount < 0 {
		http.Error(w, "Insufficient payment", http.StatusBadRequest)
		return
	}

	// Generate invoice number
	now := time.Now()
	invoiceNumber := fmt.Sprintf("INV-%d%02d%02d-%02d%02d%02d",
		now.Year(), now.Month(), now.Day(),
		now.Hour(), now.Minute(), now.Second(),
	)

	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Check stock availability and reserve
	for _, item := range req.Items {
		var currentStock int64
		err := tx.QueryRow(`SELECT COALESCE(stock, 0) FROM product_stock WHERE product_id = ? AND warehouse_id = ?`, item.ID, warehouseID).Scan(&currentStock)
		if err == sql.ErrNoRows {
			http.Error(w, fmt.Sprintf("Product not found in warehouse: %d", item.ID), http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if currentStock < item.Quantity {
			http.Error(w, fmt.Sprintf("Insufficient stock for product %d", item.ID), http.StatusBadRequest)
			return
		}
	}

	// Insert transaction
	result, err := tx.Exec(
		`INSERT INTO transactions (invoice_number, user_id, warehouse_id, total_amount, payment_amount, change_amount, payment_method, notes) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		invoiceNumber, claims.UserID, warehouseID, totalAmount, req.PaymentAmount, changeAmount, req.PaymentMethod, "",
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	transactionID, _ := result.LastInsertId()

	// Insert transaction items and update stock
	for _, item := range req.Items {
		_, err := tx.Exec(
			`INSERT INTO transaction_items (transaction_id, product_id, quantity, price, subtotal) VALUES (?, ?, ?, ?, ?)`,
			transactionID, item.ID, item.Quantity, item.Price, item.Price*item.Quantity,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Update stock
		_, err = tx.Exec(`UPDATE product_stock SET stock = stock - ?, updated_at = ? WHERE product_id = ? AND warehouse_id = ?`, item.Quantity, time.Now(), item.ID, warehouseID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Record stock movement
		tx.Exec(`INSERT INTO stock_movements (product_id, warehouse_id, user_id, movement_type, quantity, reference_type, reference_id) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			item.ID, warehouseID, claims.UserID, "out", item.Quantity, "transaction", transactionID)
	}

	tx.Commit()

	response := map[string]interface{}{
		"id":            transactionID,
		"invoiceNumber": invoiceNumber,
		"totalAmount":   totalAmount,
		"paymentAmount": req.PaymentAmount,
		"changeAmount":  changeAmount,
		"items":         req.Items,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func GetTransactions(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	startDate := r.URL.Query().Get("startDate")
	endDate := r.URL.Query().Get("endDate")
	warehouseID := r.URL.Query().Get("warehouse_id")

	query := `
		SELECT t.id, t.invoice_number, t.user_id, t.warehouse_id, t.total_amount, t.payment_amount, t.change_amount, t.payment_method, t.notes, t.created_at,
			   u.name as user_name, w.name as warehouse_name
		FROM transactions t
		JOIN users u ON t.user_id = u.id
		JOIN warehouses w ON t.warehouse_id = w.id
		WHERE 1=1`
	args := []interface{}{}

	// Filter by warehouse
	if warehouseID != "" {
		query += ` AND t.warehouse_id = ?`
		args = append(args, warehouseID)
	} else if claims.RoleName != "owner" {
		query += ` AND t.warehouse_id = ?`
		args = append(args, claims.WarehouseID)
	}

	if startDate != "" {
		query += ` AND date(t.created_at) >= date(?)`
		args = append(args, startDate)
	}

	if endDate != "" {
		query += ` AND date(t.created_at) <= date(?)`
		args = append(args, endDate)
	}

	query += ` ORDER BY t.created_at DESC`

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	transactions := []models.Transaction{}
	for rows.Next() {
		var t models.Transaction
		err := rows.Scan(&t.ID, &t.InvoiceNumber, &t.UserID, &t.WarehouseID, &t.TotalAmount, &t.PaymentAmount, &t.ChangeAmount, &t.PaymentMethod, &t.Notes, &t.CreatedAt, &t.UserName, &t.WarehouseName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		transactions = append(transactions, t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}

func GetTransactionByID(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/transactions/")

	var t models.Transaction
	err := database.DB.QueryRow(`
		SELECT t.id, t.invoice_number, t.user_id, t.warehouse_id, t.total_amount, t.payment_amount, t.change_amount, t.payment_method, t.notes, t.created_at,
			   u.name as user_name, w.name as warehouse_name
		FROM transactions t
		JOIN users u ON t.user_id = u.id
		JOIN warehouses w ON t.warehouse_id = w.id
		WHERE t.id = ?
	`, id).Scan(&t.ID, &t.InvoiceNumber, &t.UserID, &t.WarehouseID, &t.TotalAmount, &t.PaymentAmount, &t.ChangeAmount, &t.PaymentMethod, &t.Notes, &t.CreatedAt, &t.UserName, &t.WarehouseName)

	if err == sql.ErrNoRows {
		http.Error(w, "Transaction not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Check permission
	if !HasPermissionToWarehouse(claims, t.WarehouseID) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	rows, err := database.DB.Query(
		`SELECT ti.id, ti.transaction_id, ti.product_id, ti.quantity, ti.price, ti.subtotal, p.name, COALESCE(p.barcode, '') as barcode FROM transaction_items ti JOIN products p ON ti.product_id = p.id WHERE ti.transaction_id = ?`,
		id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	items := []models.TransactionItem{}
	for rows.Next() {
		var item models.TransactionItem
		err := rows.Scan(&item.ID, &item.TransactionID, &item.ProductID, &item.Quantity, &item.Price, &item.Subtotal, &item.Name, &item.Barcode)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		items = append(items, item)
	}

	response := map[string]interface{}{
		"id":             t.ID,
		"invoice_number": t.InvoiceNumber,
		"user_id":        t.UserID,
		"user_name":      t.UserName,
		"warehouse_id":   t.WarehouseID,
		"warehouse_name": t.WarehouseName,
		"total_amount":   t.TotalAmount,
		"payment_amount": t.PaymentAmount,
		"change_amount":  t.ChangeAmount,
		"payment_method": t.PaymentMethod,
		"notes":          t.Notes,
		"created_at":     t.CreatedAt,
		"items":          items,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ============ REPORTS HANDLERS ============

func GetDashboard(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	startDate := r.URL.Query().Get("startDate")
	endDate := r.URL.Query().Get("endDate")
	warehouseID := r.URL.Query().Get("warehouse_id")

	whereClause := "WHERE 1=1"
	args := []interface{}{}

	if startDate != "" {
		whereClause += " AND date(created_at) >= date(?)"
		args = append(args, startDate)
	}

	if endDate != "" {
		whereClause += " AND date(created_at) <= date(?)"
		args = append(args, endDate)
	}

	// Filter by warehouse
	if warehouseID != "" {
		whereClause += " AND warehouse_id = ?"
		args = append(args, warehouseID)
	} else if claims.RoleName != "owner" {
		whereClause += " AND warehouse_id = ?"
		args = append(args, claims.WarehouseID)
	}

	var stats models.DashboardStats
	err := database.DB.QueryRow(
		fmt.Sprintf(`SELECT COUNT(*), COALESCE(SUM(total_amount), 0), COALESCE(SUM(payment_amount), 0), COALESCE(SUM(change_amount), 0) FROM transactions %s`, whereClause),
		args...,
	).Scan(&stats.TotalTransactions, &stats.TotalRevenue, &stats.TotalPayment, &stats.TotalChange)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get product count
	database.DB.QueryRow(`SELECT COUNT(*) FROM products WHERE is_active = 1`).Scan(&stats.ProductCount)

	// Get low stock products
	lowStockQuery := `SELECT COUNT(DISTINCT ps.product_id) FROM product_stock ps WHERE ps.stock <= ps.min_stock`
	if claims.RoleName != "owner" {
		lowStockQuery += fmt.Sprintf(` AND ps.warehouse_id = %d`, claims.WarehouseID)
	}
	database.DB.QueryRow(lowStockQuery).Scan(&stats.LowStockProducts)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func GetSalesReport(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	startDate := r.URL.Query().Get("startDate")
	endDate := r.URL.Query().Get("endDate")
	warehouseID := r.URL.Query().Get("warehouse_id")

	query := `
		SELECT DATE(t.created_at) as date, COUNT(*) as transaction_count, 
		SUM(t.total_amount) as total_sales, SUM(t.payment_amount) as total_payment, 
		SUM(t.change_amount) as total_change
		FROM transactions t WHERE 1=1`
	args := []interface{}{}

	if startDate != "" {
		query += " AND date(t.created_at) >= date(?)"
		args = append(args, startDate)
	}

	if endDate != "" {
		query += " AND date(t.created_at) <= date(?)"
		args = append(args, endDate)
	}

	if warehouseID != "" {
		query += " AND t.warehouse_id = ?"
		args = append(args, warehouseID)
	} else if claims.RoleName != "owner" {
		query += " AND t.warehouse_id = ?"
		args = append(args, claims.WarehouseID)
	}

	query += " GROUP BY DATE(t.created_at) ORDER BY date DESC"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	reports := []models.SalesReport{}
	for rows.Next() {
		var rpt models.SalesReport
		err := rows.Scan(&rpt.Date, &rpt.TransactionCount, &rpt.TotalSales, &rpt.TotalPayment, &rpt.TotalChange)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		reports = append(reports, rpt)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reports)
}

func GetTopProducts(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	warehouseID := r.URL.Query().Get("warehouse_id")

	query := `
		SELECT p.id, p.name, COALESCE(p.barcode, '') as barcode, SUM(ti.quantity) as total_sold, SUM(ti.subtotal) as total_revenue
		FROM transaction_items ti 
		JOIN products p ON ti.product_id = p.id
		JOIN transactions t ON ti.transaction_id = t.id
		WHERE 1=1`
	args := []interface{}{}

	if warehouseID != "" {
		query += " AND t.warehouse_id = ?"
		args = append(args, warehouseID)
	} else if claims.RoleName != "owner" {
		query += " AND t.warehouse_id = ?"
		args = append(args, claims.WarehouseID)
	}

	query += " GROUP BY p.id ORDER BY total_sold DESC LIMIT ?"

	rows, err := database.DB.Query(query, append(args, limit)...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	products := []models.TopProduct{}
	for rows.Next() {
		var p models.TopProduct
		err := rows.Scan(&p.ID, &p.Name, &p.Barcode, &p.TotalSold, &p.TotalRevenue)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		products = append(products, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}
