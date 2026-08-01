import { useEffect, useState } from 'react';
import api from '../api';

// Описуємо структуру даних, яку ми очікуємо від Go
interface MechanicStat {
  mechanic_name: string;
  orders_count: number;
  total_hours: number;
}

interface AuditLog {
  id: number;
  table_name: string;
  record_id: number;
  action_type: string;
  old_data: string;
  new_data: string;
  db_user: string;
  changed_at: string;
}

interface DashboardMetrics {
  active_orders: number;
  cars_in_repair: number;
  deficit_parts: number;
  monthly_revenue: number;
  mechanic_stats?: MechanicStat[];
  audit_logs?: AuditLog[];
}

export default function Dashboard() {
  const [metrics, setMetrics] = useState<DashboardMetrics | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  
  const [period, setPeriod] = useState('month'); // 'week', 'month', 'year', 'all'
  const [customStart, setCustomStart] = useState('');
  const [customEnd, setCustomEnd] = useState('');

  // Pagination for Audit Logs
  const [auditLogs, setAuditLogs] = useState<AuditLog[]>([]);
  const [auditPage, setAuditPage] = useState(1);
  const [auditTotalPages, setAuditTotalPages] = useState(1);
  const [auditSearch, setAuditSearch] = useState('');
  const [auditLoading, setAuditLoading] = useState(false);
  const auditPageSize = 15;

  const fetchAuditLogs = (targetPage: number) => {
    setAuditLoading(true);
    api.get(`/audit-logs?page=${targetPage}&size=${auditPageSize}&search=${auditSearch}`)
      .then(res => {
        setAuditLogs(res.data.data || []);
        setAuditTotalPages(Math.ceil(res.data.total / auditPageSize));
      })
      .catch(err => console.error('Помилка завантаження аудиту:', err))
      .finally(() => setAuditLoading(false));
  };

  useEffect(() => {
    const timer = setTimeout(() => {
      setAuditPage(1);
      fetchAuditLogs(1);
    }, 500);
    return () => clearTimeout(timer);
  }, [auditSearch]);

  useEffect(() => {
    fetchAuditLogs(auditPage);
  }, [auditPage]);

  const fetchMetrics = () => {
    setLoading(true);
    let url = '/dashboard';
    
    // Обчислюємо дати
    let start = '';
    let end = new Date().toISOString().split('T')[0]; // сьогодні

    if (period === 'week') {
      const d = new Date();
      d.setDate(d.getDate() - 7);
      start = d.toISOString().split('T')[0];
    } else if (period === 'month') {
      const d = new Date();
      d.setMonth(d.getMonth() - 1);
      start = d.toISOString().split('T')[0];
    } else if (period === 'year') {
      const d = new Date();
      d.setFullYear(d.getFullYear() - 1);
      start = d.toISOString().split('T')[0];
    } else if (period === 'custom') {
      start = customStart;
      end = customEnd;
    }

    if (start && end) {
      url += `?startDate=${start}&endDate=${end}`;
    }

    api.get(url)
      .then((response) => {
        setMetrics(response.data);
        setLoading(false);
      })
      .catch((err) => {
        console.error(err);
        setError('Не вдалося завантажити дані. Перевірте, чи запущено Go-сервер.');
        setLoading(false);
      });
  };

  useEffect(() => {
    fetchMetrics();
  }, [period, customStart, customEnd]);

  if (loading && !metrics) return <div className="p-8 text-xl text-gray-500">Завантаження аналітики...</div>;
  if (error) return <div className="p-8 text-xl text-red-500">{error}</div>;

  return (
    <div className="p-8 font-sans">
      <div className="flex justify-between items-center mb-8">
        <h1 className="text-3xl font-bold text-gray-800">Дашборд Керівника</h1>
        
        {/* Фільтр періоду */}
        <div className="flex items-center gap-4 bg-white p-2 rounded-xl shadow-sm border border-gray-100">
          <select 
            value={period} 
            onChange={(e) => setPeriod(e.target.value)}
            className="p-2 outline-none text-sm font-medium text-gray-700 bg-transparent"
          >
            <option value="week">За останні 7 днів</option>
            <option value="month">За останній місяць</option>
            <option value="year">За останній рік</option>
            <option value="all">За весь час</option>
            <option value="custom">Власний період</option>
          </select>
          
          {period === 'custom' && (
            <div className="flex items-center gap-2 border-l pl-4 border-gray-100">
              <input type="date" className="p-1 text-sm outline-none" value={customStart} onChange={e => setCustomStart(e.target.value)} />
              <span className="text-gray-400">-</span>
              <input type="date" className="p-1 text-sm outline-none" value={customEnd} onChange={e => setCustomEnd(e.target.value)} />
            </div>
          )}
        </div>
      </div>
      
      <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
        {/* Картка 1: Активні наряди */}
        <div className="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 relative overflow-hidden group hover:shadow-md transition-all">
          <div className="absolute top-0 left-0 w-1 h-full bg-blue-500"></div>
          <p className="text-[11px] text-gray-400 font-bold uppercase tracking-widest">Активні наряди</p>
          <p className="text-4xl font-black text-gray-800 mt-2">{metrics?.active_orders}</p>
        </div>

        {/* Картка 2: В ремонті */}
        <div className="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 relative overflow-hidden group hover:shadow-md transition-all">
          <div className="absolute top-0 left-0 w-1 h-full bg-yellow-400"></div>
          <p className="text-[11px] text-gray-400 font-bold uppercase tracking-widest">Машин в ремонті</p>
          <p className="text-4xl font-black text-gray-800 mt-2">{metrics?.cars_in_repair}</p>
        </div>

        {/* Картка 3: Дефіцит */}
        <div className="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 relative overflow-hidden group hover:shadow-md transition-all">
          <div className="absolute top-0 left-0 w-1 h-full bg-red-500"></div>
          <p className="text-[11px] text-gray-400 font-bold uppercase tracking-widest">Дефіцит запчастин</p>
          <p className="text-4xl font-black text-gray-800 mt-2">{metrics?.deficit_parts}</p>
        </div>

        {/* Картка 4: Виторг */}
        <div className="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 relative overflow-hidden group hover:shadow-md transition-all">
          <div className="absolute top-0 left-0 w-1 h-full bg-green-500"></div>
          <p className="text-[11px] text-gray-400 font-bold uppercase tracking-widest">Виторг за період</p>
          <p className="text-4xl font-black text-green-600 mt-2 tracking-tighter">
            ₴{metrics?.monthly_revenue.toLocaleString('uk-UA')}
          </p>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8 mt-8">
        {/* Статистика механіків */}
        <div className="bg-white p-6 rounded-2xl shadow-sm border border-gray-100">
          <h2 className="text-xl font-bold text-gray-800 mb-4">Статистика механіків</h2>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b text-gray-500">
                  <th className="py-3 font-medium">Механік</th>
                  <th className="py-3 font-medium text-center">К-ть нарядів</th>
                  <th className="py-3 font-medium text-right">Відпрацьовано годин</th>
                </tr>
              </thead>
              <tbody>
                {metrics?.mechanic_stats && metrics.mechanic_stats.length > 0 ? (
                  metrics.mechanic_stats.map((stat, idx) => (
                    <tr key={idx} className="border-b last:border-0 hover:bg-gray-50">
                      <td className="py-3 font-medium text-gray-800">{stat.mechanic_name}</td>
                      <td className="py-3 text-center">{stat.orders_count}</td>
                      <td className="py-3 text-right font-bold text-blue-600">{stat.total_hours} год</td>
                    </tr>
                  ))
                ) : (
                  <tr>
                    <td colSpan={3} className="py-4 text-center text-gray-500">Немає даних за обраний період</td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </div>

        {/* Журнал аудиту */}
        <div className="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 flex flex-col h-full">
          <div className="flex justify-between items-center mb-4">
            <h2 className="text-xl font-bold text-gray-800">Журнал аудиту</h2>
            <input 
              type="text" 
              placeholder="Пошук (таблиця, дія, юзер)..."
              value={auditSearch}
              onChange={e => setAuditSearch(e.target.value)}
              className="text-xs p-2 border border-gray-100 rounded-lg outline-none focus:ring-2 focus:ring-blue-50 w-48"
            />
          </div>
          
          <div className="flex-1 overflow-x-auto min-h-[300px]">
            <table className="w-full text-left text-sm">
              <thead className="sticky top-0 bg-white">
                <tr className="border-b text-gray-500">
                  <th className="py-3 font-medium">Час</th>
                  <th className="py-3 font-medium">Користувач</th>
                  <th className="py-3 font-medium">Дія</th>
                  <th className="py-3 font-medium">Таблиця / ID</th>
                </tr>
              </thead>
              <tbody>
                {auditLoading ? (
                  <tr><td colSpan={4} className="py-20 text-center text-gray-400 italic">Оновлення...</td></tr>
                ) : auditLogs.length > 0 ? (
                  auditLogs.map((log) => (
                    <tr key={log.id} className="border-b last:border-0 hover:bg-gray-50">
                      <td className="py-3 text-xs text-gray-500 whitespace-nowrap">{log.changed_at}</td>
                      <td className="py-3 font-medium">{log.db_user}</td>
                      <td className="py-3">
                        <span className={`px-2 py-1 rounded-full text-[10px] font-bold ${
                          log.action_type === 'INSERT' ? 'bg-green-100 text-green-700' :
                          log.action_type === 'UPDATE' ? 'bg-blue-100 text-blue-700' :
                          'bg-red-100 text-red-700'
                        }`}>
                          {log.action_type}
                        </span>
                      </td>
                      <td className="py-3 text-xs text-gray-600">
                        {log.table_name} <span className="text-gray-400">#{log.record_id}</span>
                      </td>
                    </tr>
                  ))
                ) : (
                  <tr>
                    <td colSpan={4} className="py-4 text-center text-gray-500">Журнал порожній</td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>

          {/* Пагінація аудиту */}
          {auditTotalPages > 1 && (
            <div className="mt-4 pt-4 border-t border-gray-50 flex justify-between items-center">
              <button 
                disabled={auditPage === 1}
                onClick={() => setAuditPage(p => p - 1)}
                className="text-[10px] font-bold text-blue-600 disabled:text-gray-300 uppercase"
              >
                ← Назад
              </button>
              <span className="text-[10px] text-gray-400 font-bold">Стор. {auditPage} / {auditTotalPages}</span>
              <button 
                disabled={auditPage === auditTotalPages}
                onClick={() => setAuditPage(p => p + 1)}
                className="text-[10px] font-bold text-blue-600 disabled:text-gray-300 uppercase"
              >
                Далі →
              </button>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}