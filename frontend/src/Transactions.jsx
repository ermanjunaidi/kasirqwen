import { useState, useEffect } from 'react';
import { useAuth } from './AuthContext';

const API_URL = '/api';

function Transactions() {
  const { token } = useAuth();
  const [transactions, setTransactions] = useState([]);
  const [selectedTransaction, setSelectedTransaction] = useState(null);
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');

  const headers = { 'Authorization': `Bearer ${token}` };

  useEffect(() => {
    fetchTransactions();
  }, [startDate, endDate]);

  const fetchTransactions = async () => {
    const params = new URLSearchParams();
    if (startDate) params.append('startDate', startDate);
    if (endDate) params.append('endDate', endDate);

    const res = await fetch(`${API_URL}/transactions?${params}`, { headers });
    const data = await res.json();
    setTransactions(data);
  };

  const viewDetails = async (id) => {
    const res = await fetch(`${API_URL}/transactions/${id}`, { headers });
    const data = await res.json();
    setSelectedTransaction(data);
  };

  const formatRupiah = (amount) => {
    return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', minimumFractionDigits: 0 }).format(amount);
  };

  const formatDate = (dateString) => {
    return new Date(dateString).toLocaleString('id-ID');
  };

  return (
    <div>
      <h1 className="page-title">🧾 Riwayat Transaksi</h1>

      <div className="card">
        <div className="filter-bar">
          <input
            type="date"
            value={startDate}
            onChange={(e) => setStartDate(e.target.value)}
            placeholder="Dari Tanggal"
          />
          <input
            type="date"
            value={endDate}
            onChange={(e) => setEndDate(e.target.value)}
            placeholder="Sampai Tanggal"
          />
          <button className="btn btn-secondary" onClick={() => { setStartDate(''); setEndDate(''); }}>
            Reset
          </button>
        </div>

        <div className="table-container">
          <table>
            <thead>
              <tr>
                <th>No Invoice</th>
                <th>Tanggal</th>
                <th>Kasir</th>
                <th>Gudang</th>
                <th>Metode</th>
                <th>Total</th>
                <th>Pembayaran</th>
                <th>Kembalian</th>
                <th>Aksi</th>
              </tr>
            </thead>
            <tbody>
              {transactions.map((trx) => (
                <tr key={trx.id}>
                  <td>{trx.invoice_number}</td>
                  <td>{formatDate(trx.created_at)}</td>
                  <td>{trx.user_name || '-'}</td>
                  <td>{trx.warehouse_name || '-'}</td>
                  <td>
                    <span className="badge badge-success">{trx.payment_method}</span>
                  </td>
                  <td>{formatRupiah(trx.total_amount)}</td>
                  <td>{formatRupiah(trx.payment_amount)}</td>
                  <td>{formatRupiah(trx.change_amount)}</td>
                  <td>
                    <button 
                      className="btn btn-primary"
                      onClick={() => viewDetails(trx.id)}
                    >
                      Detail
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {transactions.length === 0 && (
          <div className="empty-state">
            <div className="icon">🧾</div>
            <p>Belum ada transaksi</p>
          </div>
        )}
      </div>

      {selectedTransaction && (
        <div className="modal-overlay" onClick={() => setSelectedTransaction(null)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <div className="receipt">
              <div className="receipt-header">
                <h2>🛒 KasirQwen</h2>
                <p>Jalan Contoh No. 123</p>
                <p>Telp: 0812-3456-7890</p>
              </div>
              
              <div style={{ marginBottom: '15px' }}>
                <div>No: {selectedTransaction.invoice_number}</div>
                <div>Tanggal: {formatDate(selectedTransaction.created_at)}</div>
                {selectedTransaction.user_name && <div>Kasir: {selectedTransaction.user_name}</div>}
              </div>

              <div className="receipt-items">
                {selectedTransaction.items.map((item, idx) => (
                  <div key={idx} className="receipt-item">
                    <div>
                      <div>{item.name}</div>
                      <div style={{ fontSize: '12px', color: '#666' }}>
                        {item.quantity} x {formatRupiah(item.price)}
                      </div>
                    </div>
                    <div>{formatRupiah(item.subtotal)}</div>
                  </div>
                ))}
              </div>

              <div className="receipt-totals">
                <div className="receipt-row">
                  <span>Subtotal</span>
                  <span>{formatRupiah(selectedTransaction.total_amount)}</span>
                </div>
                <div className="receipt-row">
                  <span>Pembayaran ({selectedTransaction.payment_method})</span>
                  <span>{formatRupiah(selectedTransaction.payment_amount)}</span>
                </div>
                <div className="receipt-row">
                  <span>Kembalian</span>
                  <span>{formatRupiah(selectedTransaction.change_amount)}</span>
                </div>
                <div className="receipt-row final">
                  <span>TOTAL</span>
                  <span>{formatRupiah(selectedTransaction.total_amount)}</span>
                </div>
              </div>

              <div className="receipt-footer">
                <p>Terima kasih atas kunjungan Anda!</p>
              </div>
            </div>

            <div className="modal-actions" style={{ marginTop: '20px' }}>
              <button className="btn btn-secondary" onClick={() => window.print()}>🖨️ Cetak</button>
              <button className="btn btn-primary" onClick={() => setSelectedTransaction(null)}>Tutup</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default Transactions;
