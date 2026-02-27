import { useState, useEffect } from 'react';
import { useAuth } from './AuthContext';

const API_URL = '/api';

function Reports() {
  const { token } = useAuth();
  const [dashboard, setDashboard] = useState(null);
  const [salesReport, setSalesReport] = useState([]);
  const [topProducts, setTopProducts] = useState([]);
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');

  const headers = { 'Authorization': `Bearer ${token}` };

  useEffect(() => {
    fetchDashboard();
    fetchSalesReport();
    fetchTopProducts();
  }, [startDate, endDate]);

  const fetchDashboard = async () => {
    const params = new URLSearchParams();
    if (startDate) params.append('startDate', startDate);
    if (endDate) params.append('endDate', endDate);

    const res = await fetch(`${API_URL}/reports/dashboard?${params}`, { headers });
    const data = await res.json();
    setDashboard(data);
  };

  const fetchSalesReport = async () => {
    const params = new URLSearchParams();
    if (startDate) params.append('startDate', startDate);
    if (endDate) params.append('endDate', endDate);

    const res = await fetch(`${API_URL}/reports/sales?${params}`, { headers });
    const data = await res.json();
    setSalesReport(data);
  };

  const fetchTopProducts = async () => {
    const res = await fetch(`${API_URL}/reports/top-products?limit=10`, { headers });
    const data = await res.json();
    setTopProducts(data);
  };

  const formatRupiah = (amount) => {
    return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', minimumFractionDigits: 0 }).format(amount);
  };

  const formatDate = (dateString) => {
    return new Date(dateString).toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' });
  };

  return (
    <div>
      <h1 className="page-title">📊 Laporan & Statistik</h1>

      <div className="filter-bar" style={{ marginBottom: '20px' }}>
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

      {dashboard && (
        <div className="stats-grid">
          <div className="stat-card success">
            <div className="label">Total Pendapatan</div>
            <div className="value">{formatRupiah(dashboard.total_revenue)}</div>
          </div>
          <div className="stat-card">
            <div className="label">Total Transaksi</div>
            <div className="value">{dashboard.total_transactions}</div>
          </div>
          <div className="stat-card">
            <div className="label">Total Produk</div>
            <div className="value">{dashboard.product_count || dashboard.productCount}</div>
          </div>
          <div className="stat-card danger">
            <div className="label">Stok Menipis</div>
            <div className="value">{dashboard.low_stock_products || dashboard.lowStockProducts}</div>
          </div>
        </div>
      )}

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '20px' }}>
        <div className="card">
          <h2 style={{ marginBottom: '15px' }}>📈 Laporan Penjualan</h2>
          <div className="table-container">
            <table>
              <thead>
                <tr>
                  <th>Tanggal</th>
                  <th>Transaksi</th>
                  <th>Total</th>
                </tr>
              </thead>
              <tbody>
                {salesReport.map((report, idx) => (
                  <tr key={idx}>
                    <td>{formatDate(report.date)}</td>
                    <td>{report.transaction_count}</td>
                    <td>{formatRupiah(report.total_sales)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {salesReport.length === 0 && (
            <div className="empty-state">
              <p>Belum ada data penjualan</p>
            </div>
          )}
        </div>

        <div className="card">
          <h2 style={{ marginBottom: '15px' }}>🏆 Produk Terlaris</h2>
          <div className="table-container">
            <table>
              <thead>
                <tr>
                  <th>Produk</th>
                  <th>Terjual</th>
                  <th>Pendapatan</th>
                </tr>
              </thead>
              <tbody>
                {topProducts.map((product, idx) => (
                  <tr key={idx}>
                    <td>{product.name}</td>
                    <td>{product.total_sold}</td>
                    <td>{formatRupiah(product.total_revenue)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {topProducts.length === 0 && (
            <div className="empty-state">
              <p>Belum ada data produk</p>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

export default Reports;
