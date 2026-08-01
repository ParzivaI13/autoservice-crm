import { useEffect, useState } from 'react';
import api from '../api';
import { useAuth } from '../context/AuthContext';

interface User {
  id: number;
  login: string;
  role_id: number;
  role_name: string;
  employee_id: number | null;
  is_active: boolean;
}

interface Role {
  id: number;
  role_name: string;
}

interface Employee {
  id: number;
  full_name: string;
  position: string;
}

export default function UserManagement() {
  const { user } = useAuth();
  const [users, setUsers] = useState<User[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Form state
  const [newLogin, setNewLogin] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [selectedRoleId, setSelectedRoleId] = useState<number>(0);
  const [employeeNameInput, setEmployeeNameInput] = useState('');
  const [isCreating, setIsCreating] = useState(false);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [totalRecords, setTotalRecords] = useState(0);
  const [searchTerm, setSearchTerm] = useState('');
  const pageSize = 15;

  useEffect(() => {
    fetchUsers(page);
  }, [page]);

  useEffect(() => {
    const timer = setTimeout(() => {
      setPage(1);
      fetchUsers(1);
    }, 500);
    return () => clearTimeout(timer);
  }, [searchTerm]);

  useEffect(() => {
    fetchStaticData();
  }, []);

  const fetchUsers = async (targetPage: number) => {
    try {
      const res = await api.get(`/users?page=${targetPage}&size=${pageSize}&search=${searchTerm}`);
      setUsers(res.data.data || []);
      setTotalRecords(res.data.total);
      setTotalPages(Math.ceil(res.data.total / pageSize));
    } catch (err) {
      setError('Не вдалося завантажити список користувачів');
    }
  };

  const fetchStaticData = async () => {
    setLoading(true);
    try {
      const [rolesRes, empRes] = await Promise.all([
        api.get('/roles'),
        api.get('/employees')
      ]);
      setEmployees(empRes.data || []);
      
      let availableRoles = rolesRes.data;
      if (user?.role === 'Менеджер') {
        availableRoles = availableRoles.filter((r: Role) => r.role_name === 'Менеджер' || r.role_name === 'Механік');
      }
      setRoles(availableRoles);
      if (availableRoles.length > 0) setSelectedRoleId(availableRoles[0].id);
    } catch (err) {
      setError('Не вдалося завантажити допоміжні дані');
    } finally {
      setLoading(false);
    }
  };

  const handleCreateUser = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!employeeNameInput.trim()) {
      alert("Введіть або оберіть працівника");
      return;
    }
    
    // Find if it's an existing employee
    const existingEmp = employees.find(emp => emp.full_name.toLowerCase() === employeeNameInput.trim().toLowerCase());
    const empIdToSend = existingEmp ? existingEmp.id : 0;
    const empNameToSend = existingEmp ? "" : employeeNameInput.trim();

    try {
      await api.post('/users', {
        login: newLogin,
        password: newPassword,
        role_id: selectedRoleId,
        employee_id: empIdToSend,
        employee_name: empNameToSend
      });
      alert('Користувача створено!');
      setNewLogin('');
      setNewPassword('');
      setEmployeeNameInput('');
      setIsCreating(false);
      fetchUsers(1);
      setPage(1);
    } catch (err: any) {
      alert(err.response?.data?.error || 'Помилка створення');
    }
  };

  const handleDeleteUser = async (userId: number) => {
    if (!window.confirm("Ви впевнені, що хочете деактивувати цей акаунт? Користувач втратить доступ до системи, але всі історичні дані будуть збережені.")) {
      return;
    }
    try {
      await api.delete(`/users/${userId}`);
      alert("Акаунт деактивовано!");
      fetchUsers(page);
    } catch (err: any) {
      alert(err.response?.data?.error || "Помилка деактивації");
    }
  };

  if (loading) return <div className="p-8 text-gray-500">Завантаження...</div>;
  if (error) return <div className="p-8 text-red-500">{error}</div>;

  return (
    <div className="font-sans">
      <div className="flex flex-col md:flex-row justify-between items-start md:items-center gap-4 mb-6">
        <div>
          <h1 className="text-xl font-bold text-gray-800">Керування доступом</h1>
          <span className="text-xs text-gray-400">Знайдено {totalRecords} користувачів</span>
        </div>
        
        <div className="flex gap-3 w-full md:w-auto">
          <input 
            type="text" 
            placeholder="Пошук за логіном..."
            value={searchTerm}
            onChange={e => setSearchTerm(e.target.value)}
            className="p-2.5 bg-white border border-gray-100 rounded-xl text-sm outline-none focus:ring-2 focus:ring-blue-100 flex-1 md:w-64"
          />
          <button 
            onClick={() => setIsCreating(!isCreating)}
            className="bg-blue-600 text-white px-5 py-2.5 rounded-xl text-xs font-bold hover:bg-blue-700 transition-all whitespace-nowrap"
          >
            {isCreating ? 'Скасувати' : '+ Користувач'}
          </button>
        </div>
      </div>

      {isCreating && (
        <div className="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 mb-8 animate-in slide-in-from-top-4">
          <h2 className="text-sm font-bold text-gray-400 uppercase tracking-widest mb-4">Новий системний юзер</h2>
          <form onSubmit={handleCreateUser} className="grid grid-cols-1 md:grid-cols-5 gap-4 items-end">
            <div>
              <label className="block text-[10px] font-bold text-gray-400 uppercase mb-1">Працівник (Оберіть або введіть)</label>
              <input 
                list="employees-list"
                value={employeeNameInput}
                onChange={e => setEmployeeNameInput(e.target.value)}
                className="w-full p-2.5 bg-gray-50 border border-gray-100 rounded-lg text-sm outline-none focus:ring-2 focus:ring-blue-100"
                placeholder="ПІБ працівника..."
                required
              />
              <datalist id="employees-list">
                {employees.map(emp => (
                  <option key={emp.id} value={emp.full_name}>{emp.position}</option>
                ))}
              </datalist>
            </div>
            <div>
              <label className="block text-[10px] font-bold text-gray-400 uppercase mb-1">Логін</label>
              <input 
                type="text" 
                value={newLogin} 
                onChange={e => setNewLogin(e.target.value)}
                className="w-full p-2.5 bg-gray-50 border border-gray-100 rounded-lg text-sm outline-none focus:ring-2 focus:ring-blue-100"
                placeholder="Логін..."
                required
              />
            </div>
            <div>
              <label className="block text-[10px] font-bold text-gray-400 uppercase mb-1">Пароль</label>
              <input 
                type="password" 
                value={newPassword} 
                onChange={e => setNewPassword(e.target.value)}
                className="w-full p-2.5 bg-gray-50 border border-gray-100 rounded-lg text-sm outline-none focus:ring-2 focus:ring-blue-100"
                placeholder="••••••"
                required
              />
            </div>
            <div>
              <label className="block text-[10px] font-bold text-gray-400 uppercase mb-1">Роль</label>
              <select 
                value={selectedRoleId} 
                onChange={e => setSelectedRoleId(Number(e.target.value))}
                className="w-full p-2.5 bg-gray-50 border border-gray-100 rounded-lg text-sm outline-none focus:ring-2 focus:ring-blue-100"
              >
                {roles.map(r => <option key={r.id} value={r.id}>{r.role_name}</option>)}
              </select>
            </div>
            <button type="submit" className="bg-green-600 text-white h-[42px] rounded-lg text-xs font-bold hover:bg-green-700">
              Створити
            </button>
          </form>
        </div>
      )}

      <div className="panel p-0 overflow-hidden shadow-sm border border-gray-100">
        <table className="tbl w-full text-sm">
          <thead className="bg-gray-50 text-[10px] text-gray-400 uppercase font-bold">
            <tr>
              <th className="pl-6 py-4 text-left">ID</th>
              <th className="text-left">Логін</th>
              <th className="text-left">Роль</th>
              <th className="text-left">Співробітник</th>
              <th className="text-right pr-6">Дії</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-50">
            {users.map(u => {
              const emp = employees.find(e => e.id === u.employee_id);
              return (
              <tr key={u.id} className={`transition-colors ${u.is_active ? 'hover:bg-gray-50' : 'bg-gray-100/50 opacity-60'}`}>
                <td className="pl-6 py-4 text-gray-400">#{u.id}</td>
                <td className="font-bold text-gray-800">{u.login} {!u.is_active && <span className="text-[10px] text-red-400 font-normal ml-2">(Деактивовано)</span>}</td>
                <td>
                  <span className={`px-2 py-1 rounded-full text-[10px] font-bold uppercase ${
                    u.role_name === 'Керівник' ? 'bg-green-100 text-green-700' : 'bg-blue-50 text-blue-700'
                  }`}>
                    {u.role_name}
                  </span>
                </td>
                <td className="text-gray-500">{emp ? `${emp.full_name} (${emp.position})` : (u.employee_id ? `#${u.employee_id}` : '—')}</td>
                <td className="text-right pr-6 flex items-center justify-end gap-3 h-full">
                  <span className={`text-xs font-medium my-auto ${u.is_active ? 'text-green-500' : 'text-gray-400'}`}>
                    {u.is_active ? 'Активний' : 'Неактивний'}
                  </span>
                  {user?.role === 'Керівник' && user?.login !== u.login && u.is_active && (
                    <button 
                      onClick={() => handleDeleteUser(u.id)}
                      className="text-red-500 hover:text-red-700 p-1.5 hover:bg-red-50 rounded-lg transition-colors my-auto"
                      title="Деактивувати акаунт"
                    >
                      🚫
                    </button>
                  )}
                </td>
              </tr>
            )})}
          </tbody>
        </table>

        {/* Пагінація */}
        {totalPages > 1 && (
          <div className="p-4 bg-gray-50 border-t border-gray-100 flex items-center justify-center gap-6">
            <button 
              disabled={page === 1}
              onClick={() => setPage(p => p - 1)}
              className="px-4 py-2 rounded-xl border bg-white disabled:opacity-50 text-xs font-bold text-gray-600 hover:bg-gray-50 transition-all shadow-sm"
            >
              ← Попередня
            </button>
            <span className="text-xs font-bold text-gray-500 uppercase tracking-widest text-gray-400">
              Сторінка {page} з {totalPages}
            </span>
            <button 
              disabled={page === totalPages}
              onClick={() => setPage(p => p + 1)}
              className="px-4 py-2 rounded-xl border bg-white disabled:opacity-50 text-xs font-bold text-gray-600 hover:bg-gray-50 transition-all shadow-sm"
            >
              Наступна →
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
