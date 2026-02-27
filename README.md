# 🛒 KasirQwen - Sistem Kasir Lengkap

Sistem Point of Sale (POS) berbasis web yang lengkap dengan dukungan multi-gudang, manajemen roles, dan kontrol akses.

## ✨ Fitur Utama

### 🔐 Authentication & Authorization
- Login dengan token-based authentication
- 3 Roles: **Owner**, **Staff**, **Kasir**
- Role-based access control (RBAC)
- Session management

### 🏢 Multi-Gudang (Multi-Warehouse)
- Dukungan banyak gudang
- Stok terpisah per gudang
- Transaksi terikat dengan gudang
- Pergerakan stok (stock movements)

### 📦 Point of Sale
- Tampilan produk dengan grid yang responsif
- Pencarian produk berdasarkan nama atau barcode
- Filter berdasarkan kategori
- Keranjang belanja dengan update quantity real-time
- Multiple metode pembayaran (Tunai, Transfer, QRIS, Kartu)
- Perhitungan kembalian otomatis
- Struk belanja dengan format print-ready

### 📋 Manajemen Produk
- CRUD Produk (Create, Read, Update, Delete)
- Kategori produk
- Barcode produk
- Stok per gudang
- Indikator stok menipis

### 📊 Manajemen Stok
- Lihat stok per gudang
- Stock adjustment (masuk/keluar)
- Riwayat pergerakan stok
- Minimum stock alert

### 🧾 Riwayat Transaksi
- Daftar semua transaksi
- Filter berdasarkan tanggal dan gudang
- Detail transaksi lengkap dengan items
- Cetak ulang struk

### 📊 Laporan & Statistik
- Dashboard dengan statistik real-time
- Total pendapatan
- Jumlah transaksi
- Laporan penjualan per hari
- Top 10 produk terlaris
- Indikator stok menipis

### 👥 Manajemen User (Owner Only)
- CRUD User
- Assign role dan gudang
- Activate/deactivate user

## 🚀 Instalasi

### Prerequisites
- Node.js >= 18.x (untuk frontend)
- Go >= 1.21 (untuk backend)

### Langkah Instalasi

1. Install semua dependencies:
```bash
npm run install:all
```

Atau manual:
```bash
# Install frontend
cd frontend && npm install

# Install backend dependencies
cd backend/go && go mod tidy
```

2. Build backend Go:
```bash
npm run build:backend
```

3. Jalankan aplikasi (Development):
```bash
npm run dev
```

Ini akan menjalankan:
- Backend server (Go) di http://localhost:3001
- Frontend dev server di http://localhost:3000

4. Atau jalankan terpisah:
```bash
# Terminal 1 - Backend
cd backend/go && ./server

# Terminal 2 - Frontend
cd frontend && npm run dev
```

## 📁 Struktur Project

```
kasirqwen/
├── backend/
│   └── go/
│       ├── cmd/
│       │   └── main.go          # Go entry point + routing
│       ├── database/
│       │   └── db.go            # Database connection & schema
│       ├── handlers/
│       │   ├── auth.go          # Authentication & user handlers
│       │   ├── products.go      # Product & stock handlers
│       │   └── transactions.go  # Transaction & report handlers
│       ├── models/
│       │   └── models.go        # Data models
│       ├── go.mod
│       └── kasir.db             # SQLite database (auto-created)
├── frontend/
│   ├── src/
│   │   ├── AuthContext.jsx      # Authentication context
│   │   ├── Login.jsx            # Login page
│   │   ├── App.jsx              # Main component dengan navigation
│   │   ├── Pos.jsx              # Point of Sale component
│   │   ├── Products.jsx         # Product management component
│   │   ├── Transactions.jsx     # Transaction history component
│   │   ├── Reports.jsx          # Reports & statistics component
│   │   ├── Users.jsx            # User management (Owner only)
│   │   ├── Warehouses.jsx       # Warehouse management (Owner only)
│   │   ├── Stock.jsx            # Stock management component
│   │   ├── main.jsx             # React entry point
│   │   └── index.css            # Global styles
│   ├── index.html
│   └── package.json
└── package.json
```

## 🛠️ Tech Stack

### Backend
- **Go 1.21+** - Programming language
- **net/http** - Standard library HTTP server
- **database/sql** - SQL interface
- **go-sqlite3** - SQLite driver
- **bcrypt** - Password hashing

### Frontend
- **React 18** - UI library
- **Vite** - Build tool & dev server
- **Context API** - State management
- **CSS3** - Styling

## 📊 Database Schema

### Roles
- id, name, description, permissions

### Warehouses
- id, name, code, address, phone, is_active

### Users
- id, username, password, name, email, phone, role_id, warehouse_id, is_active

### Products
- id, name, price, category, barcode, description, is_active

### Product Stock
- id, product_id, warehouse_id, stock, min_stock

### Transactions
- id, invoice_number, user_id, warehouse_id, total_amount, payment_amount, change_amount, payment_method, notes

### Transaction Items
- id, transaction_id, product_id, quantity, price, subtotal

### Stock Movements
- id, product_id, warehouse_id, user_id, movement_type, quantity, reference_type, reference_id, notes

## 🔌 API Endpoints

### Authentication
- `POST /api/login` - Login
- `POST /api/logout` - Logout
- `GET /api/me` - Get current user

### Users (Owner/Staff)
- `GET /api/users` - Get all users
- `POST /api/users` - Create user
- `PUT /api/users/:id` - Update user
- `DELETE /api/users/:id` - Delete user

### Warehouses (Owner)
- `GET /api/warehouses` - Get all warehouses
- `POST /api/warehouses` - Create warehouse
- `PUT /api/warehouses/:id` - Update warehouse

### Products
- `GET /api/products` - Get all products
- `GET /api/products/:id` - Get product by ID
- `POST /api/products` - Create product
- `PUT /api/products/:id` - Update product
- `DELETE /api/products/:id` - Delete product

### Stock
- `GET /api/stock` - Get stock levels
- `POST /api/stock` - Adjust stock
- `GET /api/stock-movements` - Get stock movements

### Transactions
- `POST /api/transactions` - Create transaction
- `GET /api/transactions` - Get all transactions
- `GET /api/transactions/:id` - Get transaction detail

### Reports
- `GET /api/reports/dashboard` - Dashboard statistics
- `GET /api/reports/sales` - Sales report
- `GET /api/reports/top-products` - Top selling products

## 👥 Default Login

```
Username: admin
Password: admin123
Role: Owner
```

## 📝 Penggunaan

1. **Login**: Buka aplikasi, login dengan credentials default
2. **Tambah User** (Owner): Buka menu "Users", tambahkan user baru
3. **Tambah Gudang** (Owner): Buka menu "Gudang", tambahkan gudang
4. **Tambah Produk**: Buka menu "Produk", klik "Tambah Produk"
5. **Adjust Stok**: Buka menu "Stok", sesuaikan stok
6. **Kasir**: Buka menu "Kasir", klik produk untuk menambah ke keranjang
7. **Checkout**: Masukkan jumlah pembayaran, klik "Bayar"
8. **Lihat Transaksi**: Buka menu "Transaksi" untuk melihat riwayat
9. **Laporan**: Buka menu "Laporan" untuk melihat statistik

## 🖨️ Print Struk

Struk otomatis siap untuk dicetak. Klik tombol "Cetak" pada modal struk untuk print.

## 🔒 Role Permissions

| Permission | Owner | Staff | Kasir |
|------------|-------|-------|-------|
| POS | ✅ | ✅ | ✅ |
| Products | ✅ | ✅ | ❌ |
| Stock | ✅ | ✅ | ❌ |
| Transactions | ✅ | ✅ | ✅ |
| Reports | ✅ | ✅ | ❌ |
| Users | ✅ | ❌ | ❌ |
| Warehouses | ✅ | ❌ | ❌ |

## 📄 License

ISC
