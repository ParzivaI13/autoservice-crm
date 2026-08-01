import { useEffect, useState } from 'react';
import api from '../../api';

interface InventoryItem {
  article: string;
  name: string;
  batch_id: number;
  quantity: number;
  cost_price: number;
}

interface InventoryModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSelect: (part: InventoryItem) => void;
}

export default function InventoryModal({ isOpen, onClose, onSelect }: InventoryModalProps) {
  const [items, setItems] = useState<InventoryItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const pageSize = 15;

  const fetchItems = (targetPage: number) => {
    setLoading(true);
    api.get(`/inventory?page=${targetPage}&size=${pageSize}&search=${searchTerm}`)
      .then(res => {
        // На відміну від головної сторінки, тут ми хочемо тільки ті, що є на складі (batch_id != 0)
        // Але наш бекенд вже фільтрує по search. 
        // В InventoryModal зазвичай потрібні тільки доступні запчастини.
        setItems(res.data.data || []);
        setTotalPages(Math.ceil(res.data.total / pageSize));
      })
      .catch(err => console.error('Помилка завантаження складу:', err))
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    if (isOpen) {
      const timer = setTimeout(() => {
        setPage(1);
        fetchItems(1);
      }, 500);
      return () => clearTimeout(timer);
    }
  }, [isOpen, searchTerm]);

  useEffect(() => {
    if (isOpen) {
      fetchItems(page);
    }
  }, [page]);

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black/40 z-50 flex items-center justify-center p-4">
      <div className="bg-white rounded-2xl shadow-2xl w-full max-w-4xl flex flex-col max-h-[85vh] overflow-hidden">
        <div className="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50/50">
          <h2 className="text-sm font-bold text-gray-800 uppercase tracking-widest">Складські залишки</h2>
          <button onClick={onClose} className="text-gray-400 hover:text-red-500 transition-colors">&times;</button>
        </div>

        <div className="p-6 border-b border-gray-50">
          <input
            type="text"
            placeholder="Пошук деталі за назвою або артикулом..."
            className="w-full p-4 border border-gray-100 rounded-xl bg-gray-50 outline-none focus:bg-white focus:ring-4 focus:ring-blue-50 transition-all"
            value={searchTerm}
            onChange={e => setSearchTerm(e.target.value)}
          />
        </div>

        <div className="flex-1 overflow-y-auto">
          {loading ? (
            <div className="p-20 text-center text-gray-400 italic">Завантаження...</div>
          ) : (
            <>
              <table className="w-full">
                <thead className="bg-gray-50 text-[10px] text-gray-400 uppercase font-bold sticky top-0 shadow-sm">
                  <tr>
                    <th className="text-left p-4">Артикул</th>
                    <th className="text-left p-4">Назва</th>
                    <th className="w-24 text-center p-4">Партія</th>
                    <th className="w-24 text-center p-4">На складі</th>
                    <th className="w-32 text-right p-4">Собівартість</th>
                    <th className="w-20 p-4"></th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-50">
                  {items.map((item, idx) => (
                    <tr key={idx} className="hover:bg-blue-50/30 transition-colors group">
                      <td className="p-4 font-mono text-xs text-gray-400">{item.article}</td>
                      <td className="p-4 font-medium text-gray-700">{item.name}</td>
                      <td className="p-4 text-center text-[10px] font-bold text-gray-400">П-{item.batch_id.toString().padStart(4, '0')}</td>
                      <td className="p-4 text-center font-bold text-blue-600">{item.quantity} шт</td>
                      <td className="p-4 text-right font-mono text-gray-500">₴{item.cost_price}</td>
                      <td className="p-4 text-right">
                        <button
                          onClick={() => { onSelect(item); onClose(); }}
                          className="bg-gray-100 text-gray-600 px-3 py-1.5 rounded-lg text-[10px] font-bold opacity-0 group-hover:opacity-100 hover:bg-blue-600 hover:text-white transition-all"
                        >
                          ОБРАТИ
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
              {items.length === 0 && (
                <div className="p-20 text-center text-gray-300 italic text-sm">Нічого не знайдено на складі.</div>
              )}
            </>
          )}
        </div>

        {/* Пагінація */}
        {totalPages > 1 && (
          <div className="px-6 py-3 bg-gray-50 border-t border-gray-100 flex justify-between items-center">
            <button
              disabled={page === 1}
              onClick={() => setPage(p => p - 1)}
              className="text-[10px] font-bold text-blue-600 disabled:text-gray-300 uppercase tracking-widest"
            >
              ← Попередня
            </button>
            <span className="text-[10px] font-bold text-gray-400 uppercase">
              Стор. {page} з {totalPages}
            </span>
            <button
              disabled={page === totalPages}
              onClick={() => setPage(p => p + 1)}
              className="text-[10px] font-bold text-blue-600 disabled:text-gray-300 uppercase tracking-widest"
            >
              Наступна →
            </button>
          </div>
        )}
      </div>
    </div>
  );
}