import { useEffect, useState } from 'react';
import api from '../api';
import ArrivalModal from './modals/ArrivalModal';

interface InventoryItem {
  article: string;
  name: string;
  batch_id: number;
  quantity: number;
  cost_price: number;
  critical_level: number;
  status: string;
}

export default function Inventory() {
  const [items, setItems] = useState<InventoryItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [isArrivalOpen, setIsArrivalOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [totalRecords, setTotalRecords] = useState(0);
  const pageSize = 20;

  const fetchInventory = (targetPage: number) => {
    setLoading(true);
    api.get(`/inventory?page=${targetPage}&size=${pageSize}&search=${searchQuery}`)
      .then((response) => {
        setItems(response.data.data || []);
        setTotalRecords(response.data.total);
        setTotalPages(Math.ceil(response.data.total / pageSize));
        setLoading(false);
      })
      .catch((err) => {
        console.error(err);
        setError('Не вдалося завантажити дані складу.');
        setLoading(false);
      });
  };

  useEffect(() => {
    const timer = setTimeout(() => {
      setPage(1);
      fetchInventory(1);
    }, 500);
    return () => clearTimeout(timer);
  }, [searchQuery]);

  useEffect(() => {
    fetchInventory(page);
  }, [page]);

  const getRowClass = (status: string) => {
    if (status === 'Відсутній' || status === 'Критично') return 'bg-red-50/50';
    if (status === 'Мало') return 'bg-orange-50/50';
    return '';
  };

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'Норма': return <span className="status-pill s-done">{status}</span>;
      case 'Мало': return <span className="status-pill s-low">{status}</span>;
      case 'Критично':
      case 'Відсутній': return <span className="status-pill s-critical">{status}</span>;
      default: return <span className="status-pill s-draft">{status}</span>;
    }
  };

  if (loading && page === 1 && !searchQuery && items.length === 0) return <div className="p-8 text-gray-500 text-center">Завантаження складу...</div>;
  if (error) return <div className="p-8 text-red-500">{error}</div>;

  return (
    <div className="font-sans">
      <ArrivalModal
        isOpen={isArrivalOpen}
        onClose={() => setIsArrivalOpen(false)}
        onSuccess={() => fetchInventory(1)}
      />

      <div className="flex flex-col md:flex-row items-start md:items-center justify-between gap-4 mb-6">
        <div>
          <h1 className="text-xl font-bold text-gray-800">Склад та логістика</h1>
          <span className="text-[13px] text-gray-400">
            {totalRecords} позицій знайдено
          </span>
        </div>

        <div className="flex items-center gap-3 w-full md:w-auto">
          <div className="relative flex-1 md:w-64">
            <span className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400">🔍</span>
            <input
              type="text"
              placeholder="Пошук за артикулом або назвою..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="w-full pl-9 pr-4 py-2.5 bg-white border border-gray-100 rounded-xl text-sm outline-none focus:ring-2 focus:ring-blue-100 transition-all shadow-sm"
            />
          </div>

          <button
            onClick={() => setIsArrivalOpen(true)}
            className="bg-blue-600 text-white px-5 py-2.5 rounded-xl text-xs font-bold hover:bg-blue-700 shadow-lg shadow-blue-100 transition-all whitespace-nowrap"
          >
            + Нове надходження
          </button>
        </div>
      </div>

      <div className="panel p-0 overflow-hidden shadow-sm border border-gray-100">
        <table className="tbl w-full">
          <thead className="bg-gray-50 text-[11px] text-gray-400 uppercase font-bold">
            <tr>
              <th className="pl-6 py-4">Артикул</th>
              <th>Назва</th>
              <th className="text-center">Партія</th>
              <th className="text-center">К-сть</th>
              <th className="text-right">Собівартість</th>
              <th className="pr-6">Статус</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-50">
            {items.map((item, idx) => {
              const isMissing = item.batch_id === 0;

              return (
                <tr key={idx} className={`hover:bg-gray-50/50 transition-colors ${getRowClass(item.status)}`}>
                  <td className="pl-6 py-4 font-mono text-xs text-gray-400">{item.article}</td>
                  <td className="font-medium text-gray-800">{item.name}</td>
                  <td className="text-center text-[10px] font-bold text-gray-400">
                    {isMissing ? '—' : `П-${item.batch_id.toString().padStart(4, '0')}`}
                  </td>
                  <td className="text-center font-bold text-gray-700">
                    {isMissing ? '0' : item.quantity} шт
                  </td>
                  <td className="text-right font-mono text-green-700 font-bold">
                    {isMissing ? '—' : `₴${item.cost_price.toLocaleString('uk-UA')}`}
                  </td>
                  <td className="pr-6">{getStatusBadge(item.status)}</td>
                </tr>
              );
            })}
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
            <span className="text-xs font-bold text-gray-500 uppercase tracking-widest">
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