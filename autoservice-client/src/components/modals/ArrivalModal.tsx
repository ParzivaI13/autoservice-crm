import { useState } from 'react';
import api from '../../api';

interface ArrivalModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSuccess: () => void;
}

export default function ArrivalModal({ isOpen, onClose, onSuccess }: ArrivalModalProps) {
  const [article, setArticle] = useState('');
  const [name, setName] = useState('');
  const [qty, setQty] = useState('');
  const [price, setPrice] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!article || !name || !qty || !price) return alert('Заповніть усі поля');

    setIsSubmitting(true);
    try {
      await api.post('/inventory/arrival', {
        article,
        name,
        quantity: parseInt(qty),
        cost_price: parseFloat(price)
      });
      alert('Прихід успішно зареєстровано!');
      onSuccess();
      onClose();
      // Очистка
      setArticle('');
      setName('');
      setQty('');
      setPrice('');
    } catch (err) {
      alert('Помилка реєстрації');
    } finally {
      setIsSubmitting(false);
    }
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black/40 z-50 flex items-center justify-center p-4">
      <div className="bg-white rounded-2xl shadow-2xl w-full max-w-md overflow-hidden animate-in zoom-in-95 duration-200">
        <div className="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50/50">
          <h2 className="text-sm font-bold text-gray-800 uppercase tracking-widest">Прихідна накладна</h2>
          <button onClick={onClose} className="text-gray-400 hover:text-red-500 transition-colors">&times;</button>
        </div>

        <form onSubmit={handleSubmit} className="p-8 space-y-5">
          <div>
            <label className="block text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-1.5 ml-1">Артикул запчастини</label>
            <input 
              type="text" 
              required
              className="w-full p-3 border border-gray-100 rounded-xl bg-gray-50 outline-none focus:bg-white focus:ring-4 focus:ring-blue-50 transition-all font-mono"
              placeholder="Напр: 17801-21050"
              value={article}
              onChange={e => setArticle(e.target.value)}
            />
          </div>

          <div>
            <label className="block text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-1.5 ml-1">Назва (Бренд + Найменування)</label>
            <input 
              type="text" 
              required
              className="w-full p-3 border border-gray-100 rounded-xl bg-gray-50 outline-none focus:bg-white focus:ring-4 focus:ring-blue-50 transition-all"
              placeholder="Напр: Toyota Фільтр повітряний"
              value={name}
              onChange={e => setName(e.target.value)}
            />
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-1.5 ml-1">Кількість (шт)</label>
              <input 
                type="number" 
                required
                className="w-full p-3 border border-gray-100 rounded-xl bg-gray-50 outline-none focus:bg-white focus:ring-4 focus:ring-blue-50 transition-all font-bold"
                placeholder="0"
                value={qty}
                onChange={e => setQty(e.target.value)}
              />
            </div>
            <div>
              <label className="block text-[10px] font-bold text-gray-400 uppercase tracking-widest mb-1.5 ml-1">Собівартість (₴)</label>
              <input 
                type="number" 
                step="0.01"
                required
                className="w-full p-3 border border-gray-100 rounded-xl bg-gray-50 outline-none focus:bg-white focus:ring-4 focus:ring-blue-50 transition-all font-mono"
                placeholder="0.00"
                value={price}
                onChange={e => setPrice(e.target.value)}
              />
            </div>
          </div>

          <button 
            type="submit" 
            disabled={isSubmitting}
            className="w-full bg-blue-600 text-white py-4 rounded-2xl font-bold text-lg hover:bg-blue-700 shadow-xl shadow-blue-100 transition-all disabled:opacity-50"
          >
            {isSubmitting ? 'Реєстрація...' : 'Провести прихід'}
          </button>
        </form>
      </div>
    </div>
  );
}
