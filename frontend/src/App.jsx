import { useState } from 'react';
import { useAuth } from './AuthContext';
import Login from './Login';
import Pos from './Pos';
import Products from './Products';
import Transactions from './Transactions';
import Reports from './Reports';
import Users from './Users';
import Warehouses from './Warehouses';
import Stock from './Stock';
import Customers from './Customers';

function App() {
  const { user, logout, loading } = useAuth();
  const [activeTab, setActiveTab] = useState('pos');
  const [sidebarOpen, setSidebarOpen] = useState(true);

  if (loading) {
    return <div className="loading">Loading...</div>;
  }

  if (!user) {
    return <Login />;
  }

  const getMenuItems = () => {
    const items = [
      { id: 'pos', label: '📦 Kasir', roles: ['owner', 'staff', 'kasir'] },
      { id: 'products', label: '📋 Produk', roles: ['owner', 'staff'] },
      { id: 'customers', label: '👥 Pelanggan', roles: ['owner', 'staff'] },
      { id: 'stock', label: '📦 Stok', roles: ['owner', 'staff'] },
      { id: 'transactions', label: '🧾 Transaksi', roles: ['owner', 'staff', 'kasir'] },
      { id: 'reports', label: '📊 Laporan', roles: ['owner', 'staff'] },
    ];

    if (user.role_name === 'owner') {
      items.push(
        { id: 'users', label: '👥 Users', roles: ['owner'] },
        { id: 'warehouses', label: '🏢 Gudang', roles: ['owner'] }
      );
    }

    return items.filter(item => item.roles.includes(user.role_name));
  };

  const menuItems = getMenuItems();

  return (
    <div className="app">
      <nav className={`sidebar ${sidebarOpen ? 'open' : 'closed'}`}>
        <div className="sidebar-header">
          <div className="logo">
            <h1>🛒 KasirQwen</h1>
          </div>
          <button className="sidebar-close" onClick={() => setSidebarOpen(false)}>
            ✕
          </button>
        </div>

        <div className="user-info">
          <div className="user-name">{user.name}</div>
          <div className="user-role">{user.role_name} • {user.warehouse_name}</div>
        </div>

        <ul className="nav-menu">
          {menuItems.map(item => (
            <li key={item.id} className={activeTab === item.id ? 'active' : ''}>
              <button onClick={() => setActiveTab(item.id)}>{item.label}</button>
            </li>
          ))}
        </ul>

        <div className="sidebar-footer">
          <button onClick={logout}>🚪 Logout</button>
        </div>
      </nav>

      <main className={`main-content ${sidebarOpen ? 'open' : 'expanded'}`}>
        <header className="top-bar">
          <button className="menu-toggle" onClick={() => setSidebarOpen(!sidebarOpen)}>
            ☰
          </button>
          <span style={{ fontWeight: 500, color: '#2c3e50' }}>
            {menuItems.find(m => m.id === activeTab)?.label || 'Dashboard'}
          </span>
        </header>

        <div className="page-content">
          {activeTab === 'pos' && <Pos />}
          {activeTab === 'products' && <Products />}
          {activeTab === 'customers' && <Customers />}
          {activeTab === 'stock' && <Stock />}
          {activeTab === 'transactions' && <Transactions />}
          {activeTab === 'reports' && <Reports />}
          {activeTab === 'users' && user.role_name === 'owner' && <Users />}
          {activeTab === 'warehouses' && user.role_name === 'owner' && <Warehouses />}
        </div>
      </main>
    </div>
  );
}

export default App;
