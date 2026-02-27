package models

import "time"

// User represents a user in the system
type User struct {
	ID            int64     `json:"id"`
	Username      string    `json:"username"`
	Password      string    `json:"-"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	RoleID        int64     `json:"role_id"`
	RoleName      string    `json:"role_name,omitempty"`
	WarehouseID   int64     `json:"warehouse_id"`
	WarehouseName string    `json:"warehouse_name,omitempty"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}

// Role represents a user role
type Role struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions string    `json:"permissions"`
	CreatedAt   time.Time `json:"created_at"`
}

// Warehouse represents a storage location
type Warehouse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Address   string    `json:"address"`
	Phone     string    `json:"phone"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

// Product represents a product in the system
type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Price       int64     `json:"price"`
	Category    string    `json:"category"`
	Barcode     string    `json:"barcode"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	Stock       int64     `json:"stock,omitempty"`       // Current warehouse stock
	WarehouseID int64     `json:"warehouse_id,omitempty"` // Current warehouse
}

// ProductStock represents stock of a product in a warehouse
type ProductStock struct {
	ID         int64     `json:"id"`
	ProductID  int64     `json:"product_id"`
	WarehouseID int64    `json:"warehouse_id"`
	Stock      int64     `json:"stock"`
	MinStock   int64     `json:"min_stock"`
	UpdatedAt  time.Time `json:"updated_at"`
	ProductName    string `json:"product_name,omitempty"`
	WarehouseName  string `json:"warehouse_name,omitempty"`
}

// Transaction represents a sales transaction
type Transaction struct {
	ID            int64     `json:"id"`
	InvoiceNumber string    `json:"invoice_number"`
	UserID        int64     `json:"user_id"`
	UserName      string    `json:"user_name,omitempty"`
	WarehouseID   int64     `json:"warehouse_id"`
	WarehouseName string    `json:"warehouse_name,omitempty"`
	TotalAmount   int64     `json:"total_amount"`
	PaymentAmount int64     `json:"payment_amount"`
	ChangeAmount  int64     `json:"change_amount"`
	PaymentMethod string    `json:"payment_method"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
}

// TransactionItem represents an item in a transaction
type TransactionItem struct {
	ID            int64  `json:"id"`
	TransactionID int64  `json:"transaction_id"`
	ProductID     int64  `json:"product_id"`
	Quantity      int64  `json:"quantity"`
	Price         int64  `json:"price"`
	Subtotal      int64  `json:"subtotal"`
	Name          string `json:"name,omitempty"`
	Barcode       string `json:"barcode,omitempty"`
}

// TransactionRequest represents a transaction creation request
type TransactionRequest struct {
	Items         []CartItem `json:"items"`
	PaymentAmount int64      `json:"paymentAmount"`
	PaymentMethod string     `json:"paymentMethod"`
	WarehouseID   int64      `json:"warehouseId"`
	UserID        int64      `json:"userId"`
}

// CartItem represents an item in the cart
type CartItem struct {
	ID       int64 `json:"id"`
	Quantity int64 `json:"quantity"`
	Price    int64 `json:"price"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse represents a login response
type LoginResponse struct {
	Token     string `json:"token"`
	User      User   `json:"user"`
	ExpiresAt int64  `json:"expires_at"`
}

// DashboardStats represents dashboard statistics
type DashboardStats struct {
	TotalTransactions int64 `json:"total_transactions"`
	TotalRevenue      int64 `json:"total_revenue"`
	TotalPayment      int64 `json:"total_payment"`
	TotalChange       int64 `json:"total_change"`
	ProductCount      int64 `json:"product_count"`
	LowStockProducts  int64 `json:"low_stock_products"`
}

// SalesReport represents a sales report entry
type SalesReport struct {
	Date             string `json:"date"`
	TransactionCount int64  `json:"transaction_count"`
	TotalSales       int64  `json:"total_sales"`
	TotalPayment     int64  `json:"total_payment"`
	TotalChange      int64  `json:"total_change"`
}

// TopProduct represents a top selling product
type TopProduct struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Barcode      string `json:"barcode"`
	TotalSold    int64  `json:"total_sold"`
	TotalRevenue int64  `json:"total_revenue"`
}

// StockMovement represents a stock movement record
type StockMovement struct {
	ID            int64     `json:"id"`
	ProductID     int64     `json:"product_id"`
	ProductName   string    `json:"product_name"`
	WarehouseID   int64     `json:"warehouse_id"`
	WarehouseName string    `json:"warehouse_name"`
	UserID        int64     `json:"user_id"`
	UserName      string    `json:"user_name"`
	MovementType  string    `json:"movement_type"`
	Quantity      int64     `json:"quantity"`
	ReferenceType string    `json:"reference_type"`
	ReferenceID   int64     `json:"reference_id"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
}

// StockAdjustmentRequest represents a stock adjustment request
type StockAdjustmentRequest struct {
	ProductID   int64  `json:"product_id"`
	WarehouseID int64  `json:"warehouse_id"`
	Quantity    int64  `json:"quantity"`
	Type        string `json:"type"` // "in" or "out"
	Notes       string `json:"notes"`
}

// Customer represents a customer
type Customer struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	Address   string    `json:"address"`
	Points    int64     `json:"points"`
	Notes     string    `json:"notes"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}
