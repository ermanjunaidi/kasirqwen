package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "./kasir.db")
	if err != nil {
		log.Fatal(err)
	}

	// Create tables
	createTableSQL := `
	-- Roles table
	CREATE TABLE IF NOT EXISTS roles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL,
		description TEXT,
		permissions TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	-- Warehouses table
	CREATE TABLE IF NOT EXISTS warehouses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		code TEXT UNIQUE NOT NULL,
		address TEXT,
		phone TEXT,
		is_active INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	-- Users table
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		name TEXT NOT NULL,
		email TEXT,
		phone TEXT,
		role_id INTEGER NOT NULL,
		warehouse_id INTEGER,
		is_active INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (role_id) REFERENCES roles(id),
		FOREIGN KEY (warehouse_id) REFERENCES warehouses(id)
	);

	-- Products table with warehouse support
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price INTEGER NOT NULL,
		category TEXT,
		barcode TEXT UNIQUE,
		description TEXT,
		is_active INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	-- Product stock per warehouse
	CREATE TABLE IF NOT EXISTS product_stock (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		product_id INTEGER NOT NULL,
		warehouse_id INTEGER NOT NULL,
		stock INTEGER DEFAULT 0,
		min_stock INTEGER DEFAULT 5,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (product_id) REFERENCES products(id),
		FOREIGN KEY (warehouse_id) REFERENCES warehouses(id),
		UNIQUE(product_id, warehouse_id)
	);

	-- Transactions table with warehouse and user
	CREATE TABLE IF NOT EXISTS transactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		invoice_number TEXT UNIQUE NOT NULL,
		user_id INTEGER NOT NULL,
		warehouse_id INTEGER NOT NULL,
		total_amount INTEGER NOT NULL,
		payment_amount INTEGER NOT NULL,
		change_amount INTEGER NOT NULL,
		payment_method TEXT DEFAULT 'cash',
		notes TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (warehouse_id) REFERENCES warehouses(id)
	);

	-- Transaction items table
	CREATE TABLE IF NOT EXISTS transaction_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		transaction_id INTEGER NOT NULL,
		product_id INTEGER NOT NULL,
		quantity INTEGER NOT NULL,
		price INTEGER NOT NULL,
		subtotal INTEGER NOT NULL,
		FOREIGN KEY (transaction_id) REFERENCES transactions(id),
		FOREIGN KEY (product_id) REFERENCES products(id)
	);

	-- Customers table
	CREATE TABLE IF NOT EXISTS customers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		phone TEXT,
		email TEXT,
		address TEXT,
		points INTEGER DEFAULT 0,
		notes TEXT,
		is_active INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_customers_name ON customers(name);
	CREATE INDEX IF NOT EXISTS idx_customers_phone ON customers(phone);

	-- Stock movements for tracking
	CREATE TABLE IF NOT EXISTS stock_movements (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		product_id INTEGER NOT NULL,
		warehouse_id INTEGER NOT NULL,
		user_id INTEGER,
		movement_type TEXT NOT NULL,
		quantity INTEGER NOT NULL,
		reference_type TEXT,
		reference_id INTEGER,
		notes TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (product_id) REFERENCES products(id),
		FOREIGN KEY (warehouse_id) REFERENCES warehouses(id),
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	-- Create indexes
	CREATE INDEX IF NOT EXISTS idx_transactions_created ON transactions(created_at);
	CREATE INDEX IF NOT EXISTS idx_transaction_items_transaction ON transaction_items(transaction_id);
	CREATE INDEX IF NOT EXISTS idx_transaction_items_product ON transaction_items(product_id);
	CREATE INDEX IF NOT EXISTS idx_product_stock_product ON product_stock(product_id);
	CREATE INDEX IF NOT EXISTS idx_product_stock_warehouse ON product_stock(warehouse_id);
	CREATE INDEX IF NOT EXISTS idx_stock_movements_product ON stock_movements(product_id);
	CREATE INDEX IF NOT EXISTS idx_stock_movements_warehouse ON stock_movements(warehouse_id);
	`

	_, err = DB.Exec(createTableSQL)
	if err != nil {
		log.Fatal(err)
	}

	// Insert default roles
	insertDefaultRoles()

	// Insert default warehouse
	insertDefaultWarehouse()

	// Insert default admin user
	insertDefaultUser()

	log.Println("Database initialized successfully")
}

func insertDefaultRoles() {
	roles := []struct {
		name        string
		description string
		permissions string
	}{
		{"owner", "Pemilik bisnis", "all"},
		{"staff", "Staff operasional", "products_read,products_write,transactions_read,reports_read,stock_read,stock_write"},
		{"kasir", "Kasir", "pos_read,pos_write,transactions_read"},
	}

	for _, role := range roles {
		DB.Exec(`INSERT OR IGNORE INTO roles (name, description, permissions) VALUES (?, ?, ?)`,
			role.name, role.description, role.permissions)
	}
}

func insertDefaultWarehouse() {
	DB.Exec(`INSERT OR IGNORE INTO warehouses (name, code, address, phone) VALUES (?, ?, ?, ?)`,
		"Gudang Utama", "WH001", "Jl. Contoh No. 123", "0812-3456-7890")
}

func insertDefaultUser() {
	// Check if admin user exists
	var count int
	DB.QueryRow(`SELECT COUNT(*) FROM users WHERE username = 'admin'`).Scan(&count)
	if count == 0 {
		// Get owner role ID
		var roleID int64
		DB.QueryRow(`SELECT id FROM roles WHERE name = 'owner'`).Scan(&roleID)

		// Hash password
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)

		DB.Exec(`INSERT INTO users (username, password, name, email, phone, role_id, warehouse_id) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			"admin", string(hashedPassword), "Administrator", "admin@kasirqwen.com", "0812-3456-7890", roleID, 1)
	}
}
