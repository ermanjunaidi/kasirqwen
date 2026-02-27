import { useState, useEffect } from 'react';
import { useAuth } from './AuthContext';

const API_URL = '/api';

function Customers() {
  const { token } = useAuth();
  const [customers, setCustomers] = useState([]);
  const [search, setSearch] = useState('');
  const [showModal, setShowModal] = useState(false);
  const [editingCustomer, setEditingCustomer] = useState(null);
  const [errorMessage, setErrorMessage] = useState('');
  const [formData, setFormData] = useState({
    name: '',
    phone: '',
    email: '',
    address: '',
    points: 0,
    notes: '',
    is_active: true
  });

  const headers = { 'Authorization': `Bearer ${token}` };

  useEffect(() => {
    fetchCustomers();
  }, [search]);

  const parseResponse = async (res) => {
    const text = await res.text();
    if (!text) return null;
    try {
      return JSON.parse(text);
    } catch {
      return text;
    }
  };

  const fetchCustomers = async () => {
    try {
      const params = new URLSearchParams();
      if (search) params.append('search', search);

      const res = await fetch(`${API_URL}/customers?${params}`, { headers });
      const data = await parseResponse(res);
      if (!res.ok) {
        const message = typeof data === 'string' ? data : data?.error || 'Gagal memuat pelanggan';
        throw new Error(message);
      }
      setCustomers(Array.isArray(data) ? data : []);
    } catch (error) {
      setErrorMessage(error.message);
      setCustomers([]);
    }
  };

  const openModal = (customer = null) => {
    if (customer) {
      setEditingCustomer(customer);
      setFormData({
        name: customer.name,
        phone: customer.phone || '',
        email: customer.email || '',
        address: customer.address || '',
        points: customer.points,
        notes: customer.notes || '',
        is_active: customer.is_active
      });
    } else {
      setEditingCustomer(null);
      setFormData({
        name: '',
        phone: '',
        email: '',
        address: '',
        points: 0,
        notes: '',
        is_active: true
      });
    }
    setErrorMessage('');
    setShowModal(true);
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setErrorMessage('');
    
    try {
      const url = editingCustomer 
        ? `${API_URL}/customers/${editingCustomer.id}`
        : `${API_URL}/customers`;
      
      const method = editingCustomer ? 'PUT' : 'POST';
      
      const res = await fetch(url, {
        method,
        headers: { ...headers, 'Content-Type': 'application/json' },
        body: JSON.stringify(formData)
      });

      if (!res.ok) {
        const error = await parseResponse(res);
        const message = typeof error === 'string' ? error : error?.error || 'Gagal menyimpan pelanggan';
        throw new Error(message);
      }

      setShowModal(false);
      fetchCustomers();
    } catch (error) {
      setErrorMessage(error.message);
    }
  };

  const handleDelete = async (id) => {
    if (!confirm('Yakin ingin menghapus pelanggan ini?')) return;
    
    const res = await fetch(`${API_URL}/customers/${id}`, { method: 'DELETE', headers });
    const data = await parseResponse(res);
    if (!res.ok) {
      const message = typeof data === 'string' ? data : data?.error || 'Gagal menghapus pelanggan';
      setErrorMessage(message);
      return;
    }
    fetchCustomers();
  };

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
        <h1 className="page-title">👥 Manajemen Pelanggan</h1>
        <button className="btn btn-primary" onClick={() => openModal()}>+ Tambah Pelanggan</button>
      </div>

      <div className="card">
        {errorMessage && (
          <div
            style={{
              background: '#fdecea',
              color: '#b71c1c',
              border: '1px solid #f5c2c7',
              padding: '10px 12px',
              borderRadius: '8px',
              marginBottom: '12px'
            }}
          >
            {errorMessage}
          </div>
        )}
        <div className="search-bar">
          <input
            type="text"
            placeholder="Cari pelanggan (nama, telepon, email)..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            style={{ flex: 1 }}
          />
        </div>

        <div className="table-container">
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Nama</th>
                <th>Telepon</th>
                <th>Email</th>
                <th>Alamat</th>
                <th>Points</th>
                <th>Aksi</th>
              </tr>
            </thead>
            <tbody>
              {customers.map((customer) => (
                <tr key={customer.id}>
                  <td>{customer.id}</td>
                  <td><strong>{customer.name}</strong></td>
                  <td>{customer.phone || '-'}</td>
                  <td>{customer.email || '-'}</td>
                  <td>{customer.address || '-'}</td>
                  <td>
                    <span className="badge badge-success">{customer.points}</span>
                  </td>
                  <td>
                    <button 
                      className="btn btn-primary" 
                      onClick={() => openModal(customer)}
                      style={{ marginRight: '5px' }}
                    >
                      Edit
                    </button>
                    <button 
                      className="btn btn-danger"
                      onClick={() => handleDelete(customer.id)}
                    >
                      Hapus
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {customers.length === 0 && (
          <div className="empty-state">
            <div className="icon">👥</div>
            <p>Belum ada pelanggan</p>
          </div>
        )}
      </div>

      {showModal && (
        <div className="modal-overlay" onClick={() => setShowModal(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <h2>{editingCustomer ? 'Edit Pelanggan' : 'Tambah Pelanggan Baru'}</h2>
            {errorMessage && (
              <div
                style={{
                  background: '#fdecea',
                  color: '#b71c1c',
                  border: '1px solid #f5c2c7',
                  padding: '10px 12px',
                  borderRadius: '8px',
                  margin: '10px 0 16px 0'
                }}
              >
                {errorMessage}
              </div>
            )}
            
            <form onSubmit={handleSubmit}>
              <div className="form-group">
                <label>Nama Pelanggan *</label>
                <input
                  type="text"
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  required
                  placeholder="Nama lengkap"
                />
              </div>

              <div className="form-row">
                <div className="form-group">
                  <label>Telepon</label>
                  <input
                    type="text"
                    value={formData.phone}
                    onChange={(e) => setFormData({ ...formData, phone: e.target.value })}
                    placeholder="08xx-xxxx-xxxx"
                  />
                </div>

                <div className="form-group">
                  <label>Email</label>
                  <input
                    type="email"
                    value={formData.email}
                    onChange={(e) => setFormData({ ...formData, email: e.target.value })}
                    placeholder="email@example.com"
                  />
                </div>
              </div>

              <div className="form-group">
                <label>Alamat</label>
                <textarea
                  value={formData.address}
                  onChange={(e) => setFormData({ ...formData, address: e.target.value })}
                  rows="3"
                  style={{ width: '100%', padding: '10px', border: '1px solid #ddd', borderRadius: '8px' }}
                  placeholder="Alamat lengkap"
                />
              </div>

              <div className="form-row">
                <div className="form-group">
                  <label>Points</label>
                  <input
                    type="number"
                    value={formData.points}
                    onChange={(e) => setFormData({ ...formData, points: parseInt(e.target.value) || 0 })}
                    min="0"
                  />
                </div>

                <div className="form-group">
                  <label>
                    <input
                      type="checkbox"
                      checked={formData.is_active}
                      onChange={(e) => setFormData({ ...formData, is_active: e.target.checked })}
                    />
                    {' '}Aktif
                  </label>
                </div>
              </div>

              <div className="form-group">
                <label>Catatan</label>
                <textarea
                  value={formData.notes}
                  onChange={(e) => setFormData({ ...formData, notes: e.target.value })}
                  rows="2"
                  style={{ width: '100%', padding: '10px', border: '1px solid #ddd', borderRadius: '8px' }}
                  placeholder="Catatan tambahan..."
                />
              </div>

              <div className="modal-actions">
                <button type="button" className="btn btn-secondary" onClick={() => setShowModal(false)}>
                  Batal
                </button>
                <button type="submit" className="btn btn-primary">
                  {editingCustomer ? 'Update' : 'Simpan'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

export default Customers;
