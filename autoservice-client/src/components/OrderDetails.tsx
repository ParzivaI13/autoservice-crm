import { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import api from '../api';

interface OrderDetail {
  id: number;
  car_info: string;
  car_plate: string;
  client_name: string;
  status: string;
  total_amount: number;
  mileage: number;
  created_at: string;
  services: { name: string; fact_hours: number; price: number; mechanic_name?: string }[];
  parts: { name: string; article: string; qty: number; price: number }[];
}

export default function OrderDetails() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [order, setOrder] = useState<OrderDetail | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    // Перевіряємо чи повернулись з оплати Stripe
    const params = new URLSearchParams(window.location.search);
    const sessionId = params.get('session_id');
    
    if (sessionId) {
      setLoading(true);
      api.post(`/orders/${id}/pay/verify-stripe?session_id=${sessionId}`)
        .then(() => {
          alert('Платіж успішно підтверджено!');
          // Видаляємо session_id з URL, щоб не перевіряти повторно
          window.history.replaceState({}, document.title, window.location.pathname);
          fetchOrder();
        })
        .catch(err => {
          alert('Не вдалося підтвердити платіж. ' + (err.response?.data?.error || ''));
          window.history.replaceState({}, document.title, window.location.pathname);
          fetchOrder();
        });
    } else {
      fetchOrder();
    }
  }, [id]);

  const fetchOrder = () => {
    setLoading(true);
    api.get(`/orders/${id}`)
      .then(res => {
        setOrder(res.data);
        setLoading(false);
      })
      .catch(err => {
        console.error(err);
        alert('Не вдалося завантажити деталі наряду');
        navigate('/orders');
      });
  };

  const handlePayCash = async () => {
    if (!window.confirm('Підтверджуєте оплату готівкою?')) return;
    try {
      await api.post(`/orders/${id}/pay/cash`);
      alert('Оплату успішно проведено!');
      fetchOrder();
    } catch (err: any) {
      alert(err.response?.data?.error || 'Помилка оплати');
    }
  };

  const handlePayStripe = async () => {
    try {
      const res = await api.post(`/orders/${id}/pay/stripe`);
      if (res.data.url) {
        window.location.href = res.data.url;
      }
    } catch (err: any) {
      alert(err.response?.data?.error || 'Помилка створення платежу');
    }
  };

  if (loading || !order) return <div className="p-10 text-center text-gray-500">Завантаження деталей...</div>;

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('uk-UA', {
      day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit'
    });
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'Виконано': return 'bg-green-100 text-green-700';
      case 'В роботі': return 'bg-blue-100 text-blue-700';
      default: return 'bg-gray-100 text-gray-700';
    }
  };

  return (
    <div className="max-w-4xl mx-auto py-8 px-4 font-sans animate-in fade-in duration-500">
      {/* Шапка з кнопками */}
      <div className="flex items-center justify-between mb-8 no-print">
        <button onClick={() => navigate('/orders')} className="text-gray-400 hover:text-gray-800 flex items-center gap-2 text-sm font-medium transition-colors">
          ← Назад до списку
        </button>
        <div className="flex gap-3">
          {order.status !== 'Виконано' && (
            <button onClick={() => navigate(`/orders/edit/${order.id}`)} className="px-4 py-2 bg-blue-600 text-white rounded-xl text-sm font-bold hover:bg-blue-700 shadow-lg shadow-blue-100 transition-all">
              ✏️ Редагувати
            </button>
          )}
        </div>
      </div>

      {/* Основна картка (Бланк наряду) */}
      <div className="bg-white rounded-3xl shadow-2xl shadow-gray-100 border border-gray-100 overflow-hidden print:shadow-none print:border-none">
        
        {/* Хедер бланку */}
        <div className="bg-gray-900 p-10 text-white flex justify-between items-start">
          <div>
            <div className="text-blue-400 font-black text-2xl mb-1 tracking-tighter">VERY GOOD SERVICE</div>
            <div className="text-[10px] uppercase tracking-[0.2em] opacity-50">Акт виконаних робіт / Кошторис</div>
          </div>
          <div className="text-right">
            <div className="text-3xl font-black mb-1">СН-{order.id.toString().padStart(4, '0')}</div>
            <div className="text-xs opacity-60">{formatDate(order.created_at)}</div>
          </div>
        </div>

        <div className="p-10">
          {/* Інфо блоки */}
          <div className="grid grid-cols-2 gap-12 mb-12">
            <div>
              <h3 className="text-[10px] font-black text-gray-400 uppercase tracking-widest mb-4">Замовник</h3>
              <div className="text-lg font-bold text-gray-800 mb-1">{order.client_name}</div>
              <div className={`inline-block px-3 py-1 rounded-full text-[10px] font-bold uppercase ${getStatusColor(order.status)}`}>
                Статус: {order.status}
              </div>
            </div>
            <div className="text-right">
              <h3 className="text-[10px] font-black text-gray-400 uppercase tracking-widest mb-4">Транспортний засіб</h3>
              <div className="text-lg font-bold text-gray-800">{order.car_info}</div>
              <div className="text-sm text-gray-500 font-mono">VIN: {order.car_plate}</div>
              <div className="text-sm text-gray-500 mt-1"><span className="font-bold text-gray-400">Пробіг:</span> {order.mileage.toLocaleString()} км</div>
            </div>
          </div>

          {/* Таблиця робіт */}
          <div className="mb-10">
            <h3 className="text-[11px] font-black text-gray-900 uppercase mb-4 flex items-center gap-2">
              <span className="w-6 h-6 bg-blue-50 text-blue-600 rounded-lg flex items-center justify-center text-[10px]">1</span>
              Виконані роботи
            </h3>
            <table className="w-full">
              <thead className="bg-gray-50 text-[10px] text-gray-400 uppercase font-bold">
                <tr>
                  <th className="text-left p-3 rounded-l-lg">Опис послуги</th>
                  <th className="text-left p-3">Залучений механік</th>
                  <th className="w-24 text-center p-3">Години</th>
                  <th className="w-32 text-right p-3">Ціна</th>
                  <th className="w-32 text-right p-3 rounded-r-lg">Сума</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-50">
                {order.services.map((s, idx) => (
                  <tr key={idx}>
                    <td className="p-4 text-sm font-medium text-gray-700">{s.name}</td>
                    <td className="p-4 text-sm text-gray-500">{s.mechanic_name || '—'}</td>
                    <td className="p-4 text-center text-sm text-gray-500">{s.fact_hours}</td>
                    <td className="p-4 text-right text-sm text-gray-500">₴{s.price.toLocaleString()}</td>
                    <td className="p-4 text-right text-sm font-bold text-gray-800">₴{(s.fact_hours * s.price).toLocaleString()}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* Таблиця запчастин */}
          <div className="mb-10">
            <h3 className="text-[11px] font-black text-gray-900 uppercase mb-4 flex items-center gap-2">
              <span className="w-6 h-6 bg-green-50 text-green-600 rounded-lg flex items-center justify-center text-[10px]">2</span>
              Використані запчастини та матеріали
            </h3>
            <table className="w-full">
              <thead className="bg-gray-50 text-[10px] text-gray-400 uppercase font-bold">
                <tr>
                  <th className="text-left p-3 rounded-l-lg">Найменування / Артикул</th>
                  <th className="w-24 text-center p-3">К-сть</th>
                  <th className="w-32 text-right p-3">Ціна</th>
                  <th className="w-32 text-right p-3 rounded-r-lg">Сума</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-50">
                {order.parts.map((p, idx) => (
                  <tr key={idx}>
                    <td className="p-4">
                      <div className="text-sm font-medium text-gray-700">{p.name}</div>
                      <div className="text-[9px] text-gray-400 font-mono">{p.article}</div>
                    </td>
                    <td className="p-4 text-center text-sm text-gray-500">{p.qty}</td>
                    <td className="p-4 text-right text-sm text-gray-500">₴{p.price.toLocaleString()}</td>
                    <td className="p-4 text-right text-sm font-bold text-gray-800">₴{(p.qty * p.price).toLocaleString()}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* Підсумок */}
          <div className="flex justify-end pt-8 border-t-2 border-gray-100">
            <div className="w-80 space-y-3">
              <div className="flex justify-between text-sm">
                <span className="text-gray-400">Всього за роботи:</span>
                <span className="font-bold">₴{order.services.reduce((sum, s) => sum + (s.fact_hours * s.price), 0).toLocaleString()}</span>
              </div>
              <div className="flex justify-between text-sm">
                <span className="text-gray-400">Всього за деталі:</span>
                <span className="font-bold">₴{order.parts.reduce((sum, p) => sum + (p.qty * p.price), 0).toLocaleString()}</span>
              </div>
              <div className="flex justify-between items-center pt-4 border-t border-gray-100 mb-6">
                <span className="text-lg font-black text-gray-900">Разом:</span>
                <span className="text-3xl font-black text-blue-600 tracking-tighter">₴{order.total_amount.toLocaleString('uk-UA')}</span>
              </div>

              {order.status !== 'Виконано' && (
                <div className="grid grid-cols-1 gap-2 no-print">
                  <button onClick={handlePayStripe} className="w-full bg-[#635BFF] text-white py-3 rounded-xl font-bold hover:bg-[#4b45d6] transition-colors shadow-lg flex justify-center items-center gap-2">
                    <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 24 24"><path d="M13.976 9.15c-2.172-.806-3.356-1.143-3.356-2.077 0-.838.761-1.312 1.953-1.312 1.731 0 3.864.71 5.378 1.621l1.503-4.004C17.65 2.128 15.025 1.25 12.33 1.25c-4.47 0-7.382 2.164-7.382 5.586 0 5.485 7.625 4.417 7.625 6.643 0 1.054-1.045 1.554-2.316 1.554-1.921 0-4.577-.92-6.208-2.106l-1.554 4.095c2.096 1.488 4.965 2.228 7.66 2.228 4.671 0 7.585-2.203 7.585-5.717 0-5.321-7.764-4.253-7.764-6.383z"/></svg>
                    Оплатити карткою
                  </button>
                  <button onClick={handlePayCash} className="w-full bg-green-500 text-white py-3 rounded-xl font-bold hover:bg-green-600 transition-colors shadow-lg flex justify-center items-center gap-2">
                    💵 Оплатити готівкою
                  </button>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
      
    </div>
  );
}
