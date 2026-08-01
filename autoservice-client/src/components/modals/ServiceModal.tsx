import { useEffect, useState } from 'react';
import api from '../../api';

interface ServiceItem {
  id: number;
  name: string;
  standard_hours: number;
  price: number;
}

interface ServiceModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSelect: (service: ServiceItem) => void;
}

export default function ServiceModal({ isOpen, onClose, onSelect }: ServiceModalProps) {
  const [services, setServices] = useState<ServiceItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');

  // Для створення нової послуги
  const [isCreating, setIsCreating] = useState(false);
  const [newName, setNewName] = useState('');
  const [newHours, setNewHours] = useState('1.0');
  const [newPrice, setNewPrice] = useState('600');

  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const pageSize = 10;

  useEffect(() => {
    if (isOpen) {
      setPage(1);
      fetchServices(1);
    }
  }, [isOpen, searchTerm]);

  useEffect(() => {
    if (isOpen) {
      fetchServices(page);
    }
  }, [page]);

  const fetchServices = (targetPage: number) => {
    setLoading(true);
    api.get(`/services?page=${targetPage}&size=${pageSize}&search=${searchTerm}`)
      .then(res => {
        setServices(res.data.data || []);
        setTotalPages(Math.ceil(res.data.total / pageSize));
      })
      .catch(err => console.error('Помилка завантаження послуг:', err))
      .finally(() => setLoading(false));
  };

  const handleCreateService = async () => {
    if (!newName) return alert('Вкажіть назву');
    try {
      await api.post('/services', {
        name: newName,
        standard_hours: parseFloat(newHours),
        price: parseFloat(newPrice)
      });
      alert('Послугу створено!');
      fetchServices(1);
      setIsCreating(false);
      setNewName('');
    } catch (err) {
      alert('Помилка створення');
    }
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black/40 z-50 flex items-center justify-center p-4">
      <div className="bg-white rounded-2xl shadow-2xl w-full max-w-2xl flex flex-col max-h-[85vh] overflow-hidden">
        <div className="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50/50">
          <h2 className="text-sm font-bold text-gray-800 uppercase tracking-widest">Каталог послуг</h2>
          <button onClick={onClose} className="text-gray-400 hover:text-red-500 transition-colors">&times;</button>
        </div>

        <div className="p-6 border-b border-gray-50 flex gap-4">
          <input
            type="text"
            placeholder="Пошук послуги..."
            className="flex-1 p-3 border border-gray-100 rounded-xl bg-gray-50 outline-none focus:bg-white focus:ring-2 focus:ring-blue-100 transition-all"
            value={searchTerm}
            onChange={e => setSearchTerm(e.target.value)}
          />
          <button
            onClick={() => { setIsCreating(!isCreating); setNewName(searchTerm); }}
            className={`px-4 py-2 rounded-xl text-xs font-bold transition-all ${isCreating ? 'bg-gray-100 text-gray-500' : 'bg-blue-600 text-white shadow-lg shadow-blue-100'}`}
          >
            {isCreating ? 'Скасувати' : '+ Новий тип'}
          </button>
        </div>

        {isCreating && (
          <div className="p-6 bg-blue-50 border-b border-blue-100 animate-in slide-in-from-top-2">
            <h3 className="text-[11px] font-bold text-blue-800 uppercase mb-3">Створення нового виду послуги</h3>
            <div className="grid grid-cols-12 gap-3">
              <div className="col-span-6">
                <input type="text" placeholder="Назва" value={newName} onChange={e => setNewName(e.target.value)} className="w-full p-2 border border-blue-200 rounded-lg text-sm" />
              </div>
              <div className="col-span-2">
                <input type="number" step="0.1" placeholder="Год" value={newHours} onChange={e => setNewHours(e.target.value)} className="w-full p-2 border border-blue-200 rounded-lg text-sm" />
              </div>
              <div className="col-span-2">
                <input type="number" placeholder="Ціна" value={newPrice} onChange={e => setNewPrice(e.target.value)} className="w-full p-2 border border-blue-200 rounded-lg text-sm" />
              </div>
              <div className="col-span-2">
                <button onClick={handleCreateService} className="w-full h-full bg-blue-600 text-white rounded-lg font-bold text-[10px]">OK</button>
              </div>
            </div>
          </div>
        )}

        <div className="flex-1 overflow-y-auto">
          {loading ? (
            <div className="p-20 text-center text-gray-400 italic">Завантаження...</div>
          ) : (
            <>
              <table className="w-full">
                <thead className="bg-gray-50 text-[10px] text-gray-400 uppercase font-bold sticky top-0">
                  <tr>
                    <th className="text-left p-4">Послуга</th>
                    <th className="w-24 text-center p-4">Год.</th>
                    <th className="w-32 text-right p-4">Ціна</th>
                    <th className="w-20 p-4"></th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-50">
                  {services.map(s => (
                    <tr key={s.id} className="hover:bg-blue-50/30 transition-colors group">
                      <td className="p-4 font-medium text-gray-700">{s.name}</td>
                      <td className="p-4 text-center text-gray-500">{s.standard_hours}</td>
                      <td className="p-4 text-right font-mono text-gray-600">₴{s.price}</td>
                      <td className="p-4 text-right">
                        <button
                          onClick={() => { onSelect(s); onClose(); }}
                          className="bg-gray-100 text-gray-600 px-3 py-1.5 rounded-lg text-[10px] font-bold opacity-0 group-hover:opacity-100 hover:bg-blue-600 hover:text-white transition-all"
                        >
                          ОБРАТИ
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
              {services.length === 0 && (
                <div className="p-20 text-center text-gray-300 italic text-sm">Нічого не знайдено.</div>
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