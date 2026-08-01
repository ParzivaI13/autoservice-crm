import { useEffect, useState } from 'react';
import api from '../api';
import { useAuth } from '../context/AuthContext';
import { useNavigate } from 'react-router-dom';

// Описуємо структуру даних, що приходить від бекенду
interface OrderListItem {
  id: number;
  car_info: string;
  client_name: string;
  status: string;
  total_amount: number;
  created_at: string;
}

export default function OrderList() {
  const [orders, setOrders] = useState<OrderListItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const { user } = useAuth();
  const navigate = useNavigate();

  // Стан для фільтрів
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');
  const [statusFilter, setStatusFilter] = useState('Усі');

  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [totalRecords, setTotalRecords] = useState(0);
  const [searchTerm, setSearchTerm] = useState('');
  const [sortBy, setSortBy] = useState('created_at');
  const [sortOrder, setSortOrder] = useState('desc');
  const pageSize = 20;

  const fetchOrders = (targetPage: number) => {
    setLoading(true);
    api.get(`/orders?page=${targetPage}&size=${pageSize}&search=${searchTerm}&status=${statusFilter}&startDate=${startDate}&endDate=${endDate}&sortBy=${sortBy}&sortOrder=${sortOrder}`)
      .then((response) => {
        setOrders(response.data.data || []);
        setTotalRecords(response.data.total);
        setTotalPages(Math.ceil(response.data.total / pageSize));
        setLoading(false);
      })
      .catch((err) => {
        console.error(err);
        setError('Не вдалося завантажити список нарядів.');
        setLoading(false);
      });
  };

  useEffect(() => {
    const timer = setTimeout(() => {
      setPage(1);
      fetchOrders(1);
    }, 500);
    return () => clearTimeout(timer);
  }, [searchTerm, startDate, endDate, statusFilter, sortBy, sortOrder]);

  useEffect(() => {
    fetchOrders(page);
  }, [page]);

  if (loading && page === 1 && !searchTerm && orders.length === 0) return <div className="p-8 text-gray-500 text-center">Завантаження нарядів...</div>;

  // Допоміжна функція для форматування дати
  const formatDate = (dateString: string) => {
    const date = new Date(dateString);
    return date.toLocaleDateString('uk-UA', {
      day: '2-digit', month: '2-digit', year: 'numeric',
      hour: '2-digit', minute: '2-digit'
    });
  };

  // Стилі для статусів
  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'В роботі': return <span className="status-pill s-active">{status}</span>;
      case 'Виконано': return <span className="status-pill s-done">{status}</span>;
      case 'Чернетка': return <span className="status-pill s-draft">{status}</span>;
      default: return <span className="status-pill">{status}</span>;
    }
  };

  if (loading) return <div className="p-8 text-gray-500">Завантаження нарядів...</div>;
  if (error) return <div className="p-8 text-red-500">{error}</div>;

  return (
    <div className="font-sans">

      {/* Панель керування та фільтрів */}
      <div className="bg-white p-5 rounded-2xl shadow-sm border border-gray-100 mb-6 flex flex-wrap items-center justify-between gap-4">

        <div className="flex flex-wrap items-center gap-4">
          <div className="md:w-64">
            <label className="block text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-1">Пошук</label>
            <input
              type="text"
              placeholder="№, клієнт або авто..."
              className="w-full p-2 border border-gray-200 rounded-lg text-sm outline-none focus:ring-2 focus:ring-blue-100"
              value={searchTerm}
              onChange={e => setSearchTerm(e.target.value)}
            />
          </div>
          <div>
            <label className="block text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-1">Період від</label>
            <input
              type="date"
              className="p-2 border border-gray-200 rounded-lg text-sm outline-none focus:ring-2 focus:ring-blue-100"
              value={startDate}
              onChange={e => { setStartDate(e.target.value); setPage(1); }}
            />
          </div>
          <div>
            <label className="block text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-1">До</label>
            <input
              type="date"
              className="p-2 border border-gray-200 rounded-lg text-sm outline-none focus:ring-2 focus:ring-blue-100"
              value={endDate}
              onChange={e => { setEndDate(e.target.value); setPage(1); }}
            />
          </div>
          <div>
            <label className="block text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-1">Статус</label>
            <select
              className="p-2 border border-gray-200 rounded-lg text-sm outline-none focus:ring-2 focus:ring-blue-100"
              value={statusFilter}
              onChange={e => { setStatusFilter(e.target.value); setPage(1); }}
            >
              <option value="Усі">Усі статуси</option>
              <option value="Чернетка">Чернетка</option>
              <option value="В роботі">В роботі</option>
              <option value="Виконано">Виконано</option>
            </select>
          </div>

          <div>
            <label className="block text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-1">Сортувати за</label>
            <div className="flex gap-1">
              <select
                className="p-2 border border-gray-200 rounded-lg text-sm outline-none focus:ring-2 focus:ring-blue-100"
                value={sortBy}
                onChange={e => { setSortBy(e.target.value); setPage(1); }}
              >
                <option value="created_at">Датою створення</option>
                <option value="id">Номером</option>
                <option value="total_amount">Сумою</option>
              </select>
              <button
                onClick={() => setSortOrder(sortOrder === 'asc' ? 'desc' : 'asc')}
                className="p-2 bg-gray-50 border border-gray-200 rounded-lg hover:bg-gray-100 transition-all"
                title={sortOrder === 'asc' ? 'За спаданням' : 'За зростанням'}
              >
                {sortOrder === 'asc' ? '↑' : '↓'}
              </button>
            </div>
          </div>

          {(startDate || endDate || statusFilter !== 'Усі' || searchTerm || sortBy !== 'created_at' || sortOrder !== 'desc') && (
            <div className="self-end pb-1">
              <button
                onClick={() => {
                  setStartDate(''); setEndDate(''); setStatusFilter('Усі');
                  setSearchTerm(''); setSortBy('created_at'); setSortOrder('desc');
                  setPage(1);
                }}
                className="text-xs text-red-500 font-bold hover:underline"
              >
                Скинути
              </button>
            </div>
          )}
        </div>

        {/* Кнопку створення показуємо тільки менеджерам або керівникам */}
        {(user?.role === 'Менеджер' || user?.role === 'Керівник') && (
          <div className="self-end">
            <button
              onClick={() => navigate('/orders/new')}
              className="bg-blue-600 text-white px-5 py-2.5 rounded-xl text-xs font-bold hover:bg-blue-700 shadow-lg shadow-blue-100 transition-all"
            >
              + Новий наряд
            </button>
          </div>
        )}
      </div>

      <div className="mb-4">
        <span className="text-[13px] text-gray-500">
          Знайдено {totalRecords} нарядів
        </span>
      </div>

      <div className="panel p-0 overflow-hidden shadow-sm border border-gray-100">
        <table className="tbl w-full">
          <thead className="bg-gray-50">
            <tr>
              <th className="pl-5 py-3 text-left">№ Наряду</th>
              <th className="text-left">Дата створення</th>
              <th className="text-left">Клієнт</th>
              <th className="text-left">Автомобіль</th>
              <th className="text-right">Сума</th>
              <th className="text-center">Статус</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {orders.length === 0 ? (
              <tr>
                <td colSpan={7} className="p-8 text-center text-gray-400 italic">Нарядів не знайдено</td>
              </tr>
            ) : (
              orders.map((order) => (
                <tr key={order.id} className="hover:bg-gray-50 border-b border-gray-100 transition-colors">
                  <td className="pl-5 py-4 font-medium text-blue-600">
                    СН-{order.id.toString().padStart(4, '0')}
                  </td>
                  <td className="text-gray-500 text-xs">{formatDate(order.created_at)}</td>
                  <td className="font-medium text-gray-800">{order.client_name}</td>
                  <td className="text-gray-600 text-sm">{order.car_info}</td>
                  <td className="font-bold text-gray-900 text-right">
                    {order.total_amount > 0 ? `₴${order.total_amount.toLocaleString('uk-UA')}` : '—'}
                  </td>
                  <td className="text-center">{getStatusBadge(order.status)}</td>
                  <td className="pr-5 text-right flex justify-end gap-2 items-center py-4">
                    <button
                      onClick={() => navigate(`/orders/view/${order.id}`)}
                      className="text-[10px] font-black text-blue-600 bg-blue-50 px-3 py-1.5 rounded-lg uppercase tracking-wider hover:bg-blue-600 hover:text-white transition-all"
                    >
                      Деталі
                    </button>
                    <button
                      onClick={() => navigate(`/orders/edit/${order.id}`)}
                      className="p-1.5 text-gray-300 hover:text-gray-800 hover:bg-gray-100 rounded-lg transition-colors"
                      title="Редагувати"
                    >
                      ✏️
                    </button>
                  </td>
                </tr>
              ))
            )}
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