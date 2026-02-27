package handlers

import (
	"database/sql"
	"encoding/json"
	"kasirqwen/database"
	"kasirqwen/models"
	"net/http"
	"strings"
)

// ============ CUSTOMERS HANDLERS ============

func GetCustomers(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	search := r.URL.Query().Get("search")

	query := `
		SELECT id, name, COALESCE(phone, '') as phone, COALESCE(email, '') as email, 
			   COALESCE(address, '') as address, points, COALESCE(notes, '') as notes, is_active, created_at
		FROM customers WHERE is_active = 1`
	args := []interface{}{}

	if search != "" {
		query += ` AND (name LIKE ? OR phone LIKE ? OR email LIKE ?)`
		args = append(args, "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	query += ` ORDER BY name ASC`

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	customers := []models.Customer{}
	for rows.Next() {
		var c models.Customer
		var phone, email, address sql.NullString
		err := rows.Scan(&c.ID, &c.Name, &phone, &email, &address, &c.Points, &c.Notes, &c.IsActive, &c.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if phone.Valid {
			c.Phone = phone.String
		}
		if email.Valid {
			c.Email = email.String
		}
		if address.Valid {
			c.Address = address.String
		}
		customers = append(customers, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customers)
}

func GetCustomerByID(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/customers/")

	var c models.Customer
	var phone, email, address sql.NullString
	err := database.DB.QueryRow(`
		SELECT id, name, phone, email, address, points, notes, is_active, created_at
		FROM customers WHERE id = ?
	`, id).Scan(&c.ID, &c.Name, &phone, &email, &address, &c.Points, &c.Notes, &c.IsActive, &c.CreatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Customer not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if phone.Valid {
		c.Phone = phone.String
	}
	if email.Valid {
		c.Email = email.String
	}
	if address.Valid {
		c.Address = address.String
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func CreateCustomer(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "products_write") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var customer models.Customer
	if err := json.NewDecoder(r.Body).Decode(&customer); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if customer.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(
		`INSERT INTO customers (name, phone, email, address, points, notes, is_active) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		customer.Name, customer.Phone, customer.Email, customer.Address, customer.Points, customer.Notes, customer.IsActive,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	customer.ID = id

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(customer)
}

func UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "products_write") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/customers/")

	var customer models.Customer
	if err := json.NewDecoder(r.Body).Decode(&customer); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(
		`UPDATE customers SET name = ?, phone = ?, email = ?, address = ?, points = ?, notes = ?, is_active = ? WHERE id = ?`,
		customer.Name, customer.Phone, customer.Email, customer.Address, customer.Points, customer.Notes, customer.IsActive, id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customer)
}

func DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "products_write") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/customers/")

	// Soft delete
	_, err := database.DB.Exec(`UPDATE customers SET is_active = 0 WHERE id = ?`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}
