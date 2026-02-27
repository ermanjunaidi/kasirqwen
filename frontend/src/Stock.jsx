import { useState, useEffect } from 'react';
import { useAuth } from './AuthContext';

const API_URL = '/api';

function Stock() {
  const { user, token } = useAuth();
  const [stocks, setStocks] = useState([]);
  const [products, setProducts] = useState([]);
  const [movements, setMovements] = useState([]);
  const [showAdjustModal, setShowAdjustModal] = useState(false);
  const [showMovementModal, setShowMovementModal] = useState(false);
  const [selectedStock, setSelectedStock] = useState(null);
  const [adjustForm, setAdjustForm] = useState({
    product_id: '',
    quantity: '',
    type: 'in',
    notes: ''
  });

  const headers = { 'Authorization': `Bearer ${token}` };

  useEffect(() => {
    fetchStocks();
    fetchProducts();
    fetchMovements();
  }, []);

  const fetchStocks = async () => {
    const res = await fetch(`${API_URL}/stock`, { headers });
    const data = await res.json();
    setStocks(data);
  };

  const fetchProducts = async () => {
    const res = await fetch(`${API_URL}/products`, { headers });
    const data = await res.json();
    setProducts(data);
  };

  const fetchMovements = async () => {
    const res = await fetch(`${API_URL}/stock-movements`, { headers });
    const data = await res.json();
    setMovements(data);
  };

  const openAdjustModal = (stock = null) => {
    if (stock) {
      setSelectedStock(stock);
      setAdjustForm({
        product_id: stock.product_id,
        quantity: '',
        type: 'in',
        notes: ''
      });
    } else {
      setSelectedStock(null);
      setAdjustForm({
        product_id: products[0]?.id || '',
        quantity: '',
        type: 'in',
        notes: ''
      });
    }
    setShowAdjustModal(true);
  };

  const handleAdjust = async (e) => {
    e.preventDefault();

    const warehouseId = selectedStock ? selectedStock.warehouse_id : user.warehouse_id;

    try {
      const res = await fetch(`${API_URL}/stock`, {
        method: 'POST',
        headers: { ...headers, 'Content-Type': 'application/json' },
        body: JSON.stringify({
          product_id: parseInt(adjustForm.product_id),
          warehouse_id: warehouseId,
          quantity: parseInt(adjustForm.quantity),
          type: adjustForm.type,
          notes: adjustForm.notes
        })
      });

      if (!res.ok) {
        const error = await res.json();
        throw new Error(error.error);
      }

      setShowAdjustModal(false);
      fetchStocks();
      fetchMovements();
    } catch (error) {
      alert('Error: ' + error.message);
    }
  };

  const formatRupiah = (amount) => {
    return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', minimumFractionDigits: 0 }).format(amount);
  };

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
        <h1 className="page-title">📦 Manajemen Stok</h1>
        <button className="btn btn-primary" onClick={() => openAdjustModal()}>+ Adjust Stok</button>
      </div>

      <div className="stats-grid" style={{ marginBottom: '20px' }}>
        <div className="stat-card">
          <div className="label">Total Produk</div>
          <div className="value">{stocks.length}</div>
        </div>
        <div className="stat-card warning">
          <div className="label">Stok Rendah</div>
          <div className="value">{stocks.filter(s => s.stock <= s.min_stock).length}</div>
        </div>
      </div>

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '20px' }}>
        <div className="card">
          <h2 style={{ marginBottom: '15px' }}>📦 Stok Saat Ini</h2>
          <div className="table-container">
            <table>
              <thead>
                <tr>
                  <th>Produk</th>
                  <th>Gudang</th>
                  <th>Stok</th>
                  <th>Min</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {stocks.map((stock) => (
                  <tr key={stock.id}>
                    <td>{stock.product_name}</td>
                    <td>{stock.warehouse_name}</td>
                    <td>
                      <strong style={{ color: stock.stock <= stock.min_stock ? '#e74c3c' : '#27ae60' }}>
                        {stock.stock}
                      </strong>
                    </td>
                    <td>{stock.min_stock}</td>
                    <td>
                      {stock.stock <= stock.min_stock ? (
                        <span className="badge badge-danger">Rendah</span>
                      ) : stock.stock <= stock.min_stock * 2 ? (
                        <span className="badge badge-warning">Cukup</span>
                      ) : (
                        <span className="badge badge-success">Aman</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

        <div className="card">
          <h2 style={{ marginBottom: '15px' }}>📊 Riwayat Pergerakan</h2>
          <div className="table-container">
            <table>
              <thead>
                <tr>
                  <th>Tanggal</th>
                  <th>Produk</th>
                  <th>Type</th>
                  <th>Qty</th>
                  <th>User</th>
                </tr>
              </thead>
              <tbody>
                {movements.slice(0, 10).map((m) => (
                  <tr key={m.id}>
                    <td>{new Date(m.created_at).toLocaleDateString('id-ID')}</td>
                    <td>{m.product_name}</td>
                    <td>
                      <span className={`badge ${m.movement_type === 'in' ? 'badge-success' : 'badge-danger'}`}>
                        {m.movement_type === 'in' ? '↗️ Masuk' : '↘️ Keluar'}
                      </span>
                    </td>
                    <td><strong>{m.quantity}</strong></td>
                    <td>{m.user_name || 'System'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>

      {showAdjustModal && (
        <div className="modal-overlay" onClick={() => setShowAdjustModal(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <h2>{selectedStock ? 'Adjust Stok' : 'Tambah Stok Baru'}</h2>
            
            <form onSubmit={handleAdjust}>
              {!selectedStock && (
                <div className="form-group">
                  <label>Produk *</label>
                  <select
                    value={adjustForm.product_id}
                    onChange={(e) => setAdjustForm({ ...adjustForm, product_id: e.target.value })}
                    required
                  >
                    <option value="">Pilih Produk</option>
                    {products.map(p => (
                      <option key={p.id} value={p.id}>{p.name}</option>
                    ))}
                  </select>
                </div>
              )}

              {selectedStock && (
                <div className="form-group">
                  <label>Produk</label>
                  <input type="text" value={selectedStock.product_name} disabled />
                </div>
              )}

              <div className="form-row">
                <div className="form-group">
                  <label>Tipe *</label>
                  <select
                    value={adjustForm.type}
                    onChange={(e) => setAdjustForm({ ...adjustForm, type: e.target.value })}
                    required
                  >
                    <option value="in">Stok Masuk</option>
                    <option value="out">Stok Keluar</option>
                  </select>
                </div>

                <div className="form-group">
                  <label>Jumlah *</label>
                  <input
                    type="number"
                    value={adjustForm.quantity}
                    onChange={(e) => setAdjustForm({ ...adjustForm, quantity: e.target.value })}
                    required
                    min="1"
                  />
                </div>
              </div>

              <div className="form-group">
                <label>Catatan</label>
                <textarea
                  value={adjustForm.notes}
                  onChange={(e) => setAdjustForm({ ...adjustForm, notes: e.target.value })}
                  rows="3"
                  style={{ width: '100%', padding: '10px', border: '1px solid #ddd', borderRadius: '8px' }}
                  placeholder="Keterangan tambahan..."
                />
              </div>

              <div className="modal-actions">
                <button type="button" className="btn btn-secondary" onClick={() => setShowAdjustModal(false)}>
                  Batal
                </button>
                <button type="submit" className="btn btn-primary">
                  Simpan
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

export default Stock;
