package handlers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"kasirqwen/database"
	"kasirqwen/models"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Simple token storage (in production, use Redis or database)
var activeTokens = make(map[string]TokenClaims)

// TokenClaims represents the claims in a token
type TokenClaims struct {
	UserID      int64  `json:"user_id"`
	Username    string `json:"username"`
	RoleID      int64  `json:"role_id"`
	RoleName    string `json:"role_name"`
	WarehouseID int64  `json:"warehouse_id"`
	ExpiresAt   int64  `json:"expires_at"`
}

// ============ AUTH HANDLERS ============

func Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Username == "" || req.Password == "" {
		http.Error(w, "Username and password are required", http.StatusBadRequest)
		return
	}

	// Get user from database
	var user models.User
	var hashedPassword string
	err := database.DB.QueryRow(`
		SELECT u.id, u.username, u.password, u.name, COALESCE(u.email, '') as email, COALESCE(u.phone, '') as phone, u.role_id, u.warehouse_id, u.is_active,
			   r.name as role_name, w.name as warehouse_name
		FROM users u
		LEFT JOIN roles r ON u.role_id = r.id
		LEFT JOIN warehouses w ON u.warehouse_id = w.id
		WHERE u.username = ?
	`, req.Username).Scan(
		&user.ID, &user.Username, &hashedPassword, &user.Name, &user.Email, &user.Phone, &user.RoleID, &user.WarehouseID, &user.IsActive,
		&user.RoleName, &user.WarehouseName,
	)

	if err == sql.ErrNoRows {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Check if user is active
	if !user.IsActive {
		http.Error(w, "User account is inactive", http.StatusUnauthorized)
		return
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.Password)); err != nil {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	// Generate token
	token := generateToken(user.ID, user.Username, user.RoleID, user.RoleName, user.WarehouseID)

	response := models.LoginResponse{
		Token:     token,
		User:      user,
		ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func Logout(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	token = strings.TrimPrefix(token, "Bearer ")
	delete(activeTokens, token)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var user models.User
	err := database.DB.QueryRow(`
		SELECT u.id, u.username, u.name, COALESCE(u.email, '') as email, COALESCE(u.phone, '') as phone, u.role_id, u.warehouse_id, u.is_active, u.created_at,
			   r.name as role_name, w.name as warehouse_name
		FROM users u
		LEFT JOIN roles r ON u.role_id = r.id
		LEFT JOIN warehouses w ON u.warehouse_id = w.id
		WHERE u.id = ?
	`, claims.UserID).Scan(
		&user.ID, &user.Username, &user.Name, &user.Email, &user.Phone,
		&user.RoleID, &user.WarehouseID, &user.IsActive, &user.CreatedAt,
		&user.RoleName, &user.WarehouseName,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// ============ USER MANAGEMENT HANDLERS ============

func GetUsers(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "users_read") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	rows, err := database.DB.Query(`
		SELECT u.id, u.username, u.name, COALESCE(u.email, '') as email, COALESCE(u.phone, '') as phone, u.role_id, u.warehouse_id, u.is_active, u.created_at,
			   r.name as role_name, w.name as warehouse_name
		FROM users u
		LEFT JOIN roles r ON u.role_id = r.id
		LEFT JOIN warehouses w ON u.warehouse_id = w.id
		ORDER BY u.created_at DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Username, &user.Name, &user.Email, &user.Phone,
			&user.RoleID, &user.WarehouseID, &user.IsActive, &user.CreatedAt,
			&user.RoleName, &user.WarehouseName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		users = append(users, user)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "users_write") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if user.Username == "" || user.Name == "" {
		http.Error(w, "Username and name are required", http.StatusBadRequest)
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	result, err := database.DB.Exec(
		`INSERT INTO users (username, password, name, email, phone, role_id, warehouse_id, is_active) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		user.Username, string(hashedPassword), user.Name, user.Email, user.Phone,
		user.RoleID, user.WarehouseID, user.IsActive,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			http.Error(w, "Username already exists", http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	user.ID = id

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "users_write") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/users/")

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(
		`UPDATE users SET name = ?, email = ?, phone = ?, role_id = ?, warehouse_id = ?, is_active = ? WHERE id = ?`,
		user.Name, user.Email, user.Phone, user.RoleID, user.WarehouseID, user.IsActive, id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || !HasPermission(claims, "users_write") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/users/")

	_, err := database.DB.Exec(`DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func ChangePassword(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Verify old password
	var hashedPassword string
	err := database.DB.QueryRow(`SELECT password FROM users WHERE id = ?`, claims.UserID).Scan(&hashedPassword)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.OldPassword)); err != nil {
		http.Error(w, "Old password is incorrect", http.StatusBadRequest)
		return
	}

	// Update password
	newHashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = database.DB.Exec(`UPDATE users SET password = ? WHERE id = ?`, string(newHashedPassword), claims.UserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// ============ ROLE HANDLERS ============

func GetRoles(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`SELECT id, name, description, permissions, created_at FROM roles ORDER BY id`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	roles := []models.Role{}
	for rows.Next() {
		var role models.Role
		err := rows.Scan(&role.ID, &role.Name, &role.Description, &role.Permissions, &role.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		roles = append(roles, role)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(roles)
}

// ============ WAREHOUSE HANDLERS ============

func GetWarehouses(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var rows *sql.Rows
	var err error

	// Only owner can see all warehouses
	if claims.RoleName == "owner" {
		rows, err = database.DB.Query(`SELECT id, name, code, address, phone, is_active, created_at FROM warehouses ORDER BY name`)
	} else {
		// Others can only see active warehouses
		rows, err = database.DB.Query(`SELECT id, name, code, address, phone, is_active, created_at FROM warehouses WHERE is_active = 1 ORDER BY name`)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	warehouses := []models.Warehouse{}
	for rows.Next() {
		var wh models.Warehouse
		err := rows.Scan(&wh.ID, &wh.Name, &wh.Code, &wh.Address, &wh.Phone, &wh.IsActive, &wh.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		warehouses = append(warehouses, wh)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(warehouses)
}

func CreateWarehouse(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || claims.RoleName != "owner" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var wh models.Warehouse
	if err := json.NewDecoder(r.Body).Decode(&wh); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(
		`INSERT INTO warehouses (name, code, address, phone, is_active) VALUES (?, ?, ?, ?, ?)`,
		wh.Name, wh.Code, wh.Address, wh.Phone, wh.IsActive,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			http.Error(w, "Warehouse code already exists", http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	wh.ID = id

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(wh)
}

func UpdateWarehouse(w http.ResponseWriter, r *http.Request) {
	claims := GetClaimsFromRequest(r)
	if claims == nil || claims.RoleName != "owner" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/warehouses/")

	var wh models.Warehouse
	if err := json.NewDecoder(r.Body).Decode(&wh); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(
		`UPDATE warehouses SET name = ?, code = ?, address = ?, phone = ?, is_active = ? WHERE id = ?`,
		wh.Name, wh.Code, wh.Address, wh.Phone, wh.IsActive, id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(wh)
}

// ============ HELPER FUNCTIONS ============

func generateToken(userID int64, username string, roleID int64, roleName string, warehouseID int64) string {
	b := make([]byte, 32)
	rand.Read(b)
	token := base64.URLEncoding.EncodeToString(b)

	activeTokens[token] = TokenClaims{
		UserID:      userID,
		Username:    username,
		RoleID:      roleID,
		RoleName:    roleName,
		WarehouseID: warehouseID,
		ExpiresAt:   time.Now().Add(24 * time.Hour).Unix(),
	}

	return token
}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		token = strings.TrimPrefix(token, "Bearer ")
		claims, exists := activeTokens[token]
		if !exists {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		if time.Now().Unix() > claims.ExpiresAt {
			delete(activeTokens, token)
			http.Error(w, "Token expired", http.StatusUnauthorized)
			return
		}

		// Add claims to context
		ctx := context.WithValue(r.Context(), "claims", claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetClaimsFromRequest(r *http.Request) *TokenClaims {
	claims, ok := r.Context().Value("claims").(TokenClaims)
	if !ok {
		return nil
	}
	return &claims
}

func HasPermission(claims *TokenClaims, permission string) bool {
	if claims.RoleName == "owner" {
		return true
	}

	// Get role permissions from database
	var permissions string
	err := database.DB.QueryRow(`SELECT permissions FROM roles WHERE id = ?`, claims.RoleID).Scan(&permissions)
	if err != nil {
		return false
	}

	if permissions == "all" {
		return true
	}

	permList := strings.Split(permissions, ",")
	for _, p := range permList {
		if p == permission {
			return true
		}
	}
	return false
}

func HasPermissionToWarehouse(claims *TokenClaims, warehouseID int64) bool {
	if claims.RoleName == "owner" {
		return true
	}
	return claims.WarehouseID == warehouseID
}

// Exported functions for token management
func GetActiveToken(token string) (TokenClaims, bool) {
	claims, exists := activeTokens[token]
	return claims, exists
}

func DeleteActiveToken(token string) {
	delete(activeTokens, token)
}
