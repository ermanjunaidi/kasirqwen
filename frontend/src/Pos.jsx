import { useState, useEffect } from 'react';
import { useAuth } from './AuthContext';

const API_URL = '/api';

function Pos() {
  const { user, token } = useAuth();
  const [products, setProducts] = useState([]);
  const [customers, setCustomers] = useState([]);
  const [selectedCustomer, setSelectedCustomer] = useState('');
  const [cart, setCart] = useState([]);
  const [search, setSearch] = useState('');
  const [category, setCategory] = useState('');
  const [categories, setCategories] = useState([]);
  const [paymentAmount, setPaymentAmount] = useState('');
  const [paymentMethod, setPaymentMethod] = useState('cash');
  const [showReceipt, setShowReceipt] = useState(false);
  const [lastTransaction, setLastTransaction] = useState(null);

  const headers = {
    'Authorization': `Bearer ${token}`,
    'Content-Type': 'application/json'
  };

  useEffect(() => {
    fetchProducts();
    fetchCategories();
    fetchCustomers();
  }, []);

  const fetchProducts = async () => {
    const params = new URLSearchParams();
    if (search) params.append('search', search);
    if (category) params.append('category', category);

    const res = await fetch(`${API_URL}/products?${params}`, { headers });
    const data = await res.json();
    setProducts(data);
  };

  const fetchCategories = async () => {
    const res = await fetch(`${API_URL}/categories`, { headers });
    const data = await res.json();
    setCategories(data);
  };

  const fetchCustomers = async () => {
    const res = await fetch(`${API_URL}/customers`, { headers });
    const data = await res.json();
    setCustomers(data);
  };

  useEffect(() => {
    fetchProducts();
  }, [search, category]);

  const addToCart = (product) => {
    if (product.stock <= 0) return;
    
    setCart(prev => {
      const existing = prev.find(item => item.id === product.id);
      if (existing) {
        if (existing.quantity >= product.stock) return prev;
        return prev.map(item => 
          item.id === product.id 
            ? { ...item, quantity: item.quantity + 1 }
            : item
        );
      }
      return [...prev, { ...product, quantity: 1 }];
    });
  };

  const updateQuantity = (productId, delta) => {
    setCart(prev => {
      return prev.map(item => {
        if (item.id === productId) {
          const newQty = item.quantity + delta;
          const product = products.find(p => p.id === productId);
          if (newQty <= 0) return item;
          if (newQty > product.stock) return item;
          return { ...item, quantity: newQty };
        }
        return item;
      }).filter(item => item.quantity > 0);
    });
  };

  const removeFromCart = (productId) => {
    setCart(prev => prev.filter(item => item.id !== productId));
  };

  const clearCart = () => {
    setCart([]);
    setPaymentAmount('');
    setSelectedCustomer('');
  };

  const totalAmount = cart.reduce((sum, item) => sum + (item.price * item.quantity), 0);
  const changeAmount = paymentAmount ? parseInt(paymentAmount) - totalAmount : 0;

  const handleCheckout = async () => {
    if (cart.length === 0) {
      alert('Keranjang kosong!');
      return;
    }

    const payment = parseInt(paymentAmount) || 0;
    if (payment < totalAmount) {
      alert('Pembayaran tidak cukup!');
      return;
    }

    try {
      const res = await fetch(`${API_URL}/transactions`, {
        method: 'POST',
        headers,
        body: JSON.stringify({
          items: cart.map(item => ({ id: item.id, quantity: item.quantity, price: item.price })),
          paymentAmount: payment,
          paymentMethod,
          warehouseId: user.warehouse_id,
          userId: user.id,
          customerId: selectedCustomer ? parseInt(selectedCustomer) : null
        })
      });

      if (!res.ok) {
        const error = await res.json();
        throw new Error(error.error || 'Transaction failed');
      }

      const result = await res.json();
      setLastTransaction(result);
      setShowReceipt(true);
      clearCart();
      fetchProducts();
    } catch (error) {
      alert('Error: ' + error.message);
    }
  };

  const formatRupiah = (amount) => {
    return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', minimumFractionDigits: 0 }).format(amount);
  };

  return (
    <div>
      <h1 className="page-title">📦 Point of Sale</h1>
      
      <div className="pos-container">
        <div>
          <div className="search-bar">
            <input
              type="text"
              placeholder="Cari produk..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
            <select value={category} onChange={(e) => setCategory(e.target.value)}>
              <option value="">Semua Kategori</option>
              {categories.map(cat => (
                <option key={cat} value={cat}>{cat}</option>
              ))}
            </select>
          </div>

          <div className="products-grid">
            {products.map(product => (
              <div
                key={product.id}
                className={`product-card ${product.stock <= 0 ? 'out-of-stock' : ''}`}
                onClick={() => addToCart(product)}
              >
                <h3>{product.name}</h3>
                <div className="price">{formatRupiah(product.price)}</div>
                <div className="stock">
                  Stok: {product.stock} {product.stock <= 0 && '(Habis)'}
                </div>
              </div>
            ))}
          </div>

          {products.length === 0 && (
            <div className="empty-state">
              <div className="icon">📦</div>
              <p>Tidak ada produk ditemukan</p>
            </div>
          )}
        </div>

        <div className="cart">
          <h2>🛒 Keranjang</h2>
          
          <div className="cart-items">
            {cart.map(item => (
              <div key={item.id} className="cart-item">
                <div className="cart-item-info">
                  <div className="cart-item-name">{item.name}</div>
                  <div className="cart-item-price">{formatRupiah(item.price)}</div>
                </div>
                <div className="cart-item-quantity">
                  <button onClick={() => updateQuantity(item.id, -1)}>-</button>
                  <span>{item.quantity}</span>
                  <button onClick={() => updateQuantity(item.id, 1)}>+</button>
                  <button className="cart-item-remove" onClick={() => removeFromCart(item.id)}>×</button>
                </div>
              </div>
            ))}
          </div>

          {cart.length === 0 ? (
            <div className="empty-state">
              <p>Keranjang kosong</p>
            </div>
          ) : (
            <>
              <div className="cart-summary">
                <div className="cart-row">
                  <span>Subtotal</span>
                  <span>{formatRupiah(totalAmount)}</span>
                </div>
                <div className="cart-row total">
                  <span>Total</span>
                  <span>{formatRupiah(totalAmount)}</span>
                </div>
              </div>

              <div className="payment-input">
                <label>Pelanggan (Opsional)</label>
                <select
                  value={selectedCustomer}
                  onChange={(e) => setSelectedCustomer(e.target.value)}
                  style={{ width: '100%', marginTop: '5px' }}
                >
                  <option value="">-- Umum --</option>
                  {customers.map(c => (
                    <option key={c.id} value={c.id}>{c.name}</option>
                  ))}
                </select>
              </div>

              <div className="payment-input">
                <label>Metode Pembayaran</label>
                <select 
                  value={paymentMethod} 
                  onChange={(e) => setPaymentMethod(e.target.value)}
                  style={{ width: '100%', marginTop: '5px' }}
                >
                  <option value="cash">Tunai</option>
                  <option value="transfer">Transfer</option>
                  <option value="qris">QRIS</option>
                  <option value="card">Kartu</option>
                </select>
              </div>

              <div className="payment-input">
                <label>Jumlah Pembayaran</label>
                <input
                  type="number"
                  placeholder="Masukkan jumlah..."
                  value={paymentAmount}
                  onChange={(e) => setPaymentAmount(e.target.value)}
                />
              </div>

              {changeAmount >= 0 && paymentAmount && (
                <div className="change-display">
                  <div className="label">Kembalian</div>
                  <div className="amount">{formatRupiah(changeAmount)}</div>
                </div>
              )}

              <div style={{ display: 'flex', gap: '10px' }}>
                <button className="btn btn-secondary" onClick={clearCart} style={{ flex: 1 }}>
                  Batal
                </button>
                <button 
                  className="btn btn-success" 
                  onClick={handleCheckout}
                  style={{ flex: 2 }}
                  disabled={paymentAmount && parseInt(paymentAmount) < totalAmount}
                >
                  Bayar {formatRupiah(totalAmount)}
                </button>
              </div>
            </>
          )}
        </div>
      </div>

      {showReceipt && lastTransaction && (
        <div className="modal-overlay" onClick={() => setShowReceipt(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <div className="receipt">
              <div className="receipt-header">
                <h2>🛒 KasirQwen</h2>
                <p>Jalan Contoh No. 123</p>
                <p>Telp: 0812-3456-7890</p>
              </div>
              
              <div style={{ marginBottom: '15px' }}>
                <div>No: {lastTransaction.invoiceNumber}</div>
                <div>Tanggal: {new Date().toLocaleString('id-ID')}</div>
              </div>

              <div className="receipt-items">
                {lastTransaction.items.map((item, idx) => (
                  <div key={idx} className="receipt-item">
                    <div>
                      <div>{item.name}</div>
                      <div style={{ fontSize: '12px', color: '#666' }}>
                        {item.quantity} x {formatRupiah(item.price)}
                      </div>
                    </div>
                    <div>{formatRupiah(item.price * item.quantity)}</div>
                  </div>
                ))}
              </div>

              <div className="receipt-totals">
                <div className="receipt-row">
                  <span>Subtotal</span>
                  <span>{formatRupiah(lastTransaction.totalAmount)}</span>
                </div>
                <div className="receipt-row">
                  <span>Pembayaran ({lastTransaction.paymentMethod})</span>
                  <span>{formatRupiah(lastTransaction.paymentAmount)}</span>
                </div>
                <div className="receipt-row">
                  <span>Kembalian</span>
                  <span>{formatRupiah(lastTransaction.changeAmount)}</span>
                </div>
                <div className="receipt-row final">
                  <span>TOTAL</span>
                  <span>{formatRupiah(lastTransaction.totalAmount)}</span>
                </div>
              </div>

              <div className="receipt-footer">
                <p>Terima kasih atas kunjungan Anda!</p>
                <p>Barang yang sudah dibeli tidak dapat ditukar</p>
              </div>
            </div>

            <div className="modal-actions" style={{ marginTop: '20px' }}>
              <button className="btn btn-secondary" onClick={() => window.print()}>🖨️ Cetak</button>
              <button className="btn btn-primary" onClick={() => setShowReceipt(false)}>Tutup</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default Pos;
