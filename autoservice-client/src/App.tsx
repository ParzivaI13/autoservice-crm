import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { AuthProvider, useAuth } from './context/AuthContext';
import Layout from './components/Layout';
import Dashboard from './components/Dashboard';
import Login from './components/Login';
import Inventory from './components/Inventory';
import OrderList from './components/OrderList';
import { type ReactNode } from 'react';
import OrderForm from './components/OrderForm';
import OrderDetails from './components/OrderDetails';
import UserManagement from './components/UserManagement';
import Clients from './components/Clients';

// Спеціальний компонент-охоронець
function ProtectedRoute({ children }: { children: ReactNode }) {
  const { user } = useAuth();
  
  if (!user) return <Navigate to="/login" replace />;
  return children;
}

// Сама структура сайту
function AppRoutes() {
  const { user } = useAuth();

  return (
    <Routes>
      {/* Відкрита сторінка */}
      <Route path="/login" element={user ? <Navigate to="/" replace /> : <Login />} />
      
      {/* Захищена зона */}
      <Route path="/" element={<ProtectedRoute><Layout /></ProtectedRoute>}>
        <Route index element={<Dashboard />} />
        <Route path="clients" element={<Clients />} />
        <Route path="orders" element={<OrderList />} />
        <Route path="orders/new" element={<OrderForm />} />
        <Route path="orders/edit/:id" element={<OrderForm />} />
        <Route path="orders/view/:id" element={<OrderDetails />} />
        <Route path="users" element={<UserManagement />} />
        <Route path="inventory" element={<Inventory />} />
      </Route>
    </Routes>
  );
}

// Головний компонент
export default function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <AppRoutes />
      </BrowserRouter>
    </AuthProvider>
  );
}