import { useEffect, useState } from 'react';
import api from '../api';
import { useNavigate } from 'react-router-dom';

interface Car {
  id: number;
  brand: string;
  model: string;
  year: number;
  license_plate: string;
}

interface Client {
  id: number;
  full_name: string;
  phone: string;
  cars: Car[];
}

interface OrderHistoryItem {
  id: number;
  status: string;
  total_amount: number;
  mileage: number;
  created_at: string;
}

export default function Clients() {
  const [clients, setClients] = useState<Client[]>([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [totalRecords, setTotalRecords] = useState(0);
  const [loading, setLoading] = useState(true);
  const [selectedClient, setSelectedClient] = useState<Client | null>(null);
  const [selectedCar, setSelectedCar] = useState<Car | null>(null);
  const [carHistory, setCarHistory] = useState<OrderHistoryItem[]>([]);
  const [isEditing, setIsEditing] = useState(false);
  const [editName, setEditName] = useState('');
  const [editPhone, setEditPhone] = useState('');
  const [historyLoading, setHistoryLoading] = useState(false);

  const pageSize = 15;
  const navigate = useNavigate();

  useEffect(() => {
    const timer = setTimeout(() => {
      setPage(1); // Скидаємо на першу сторінку при пошуку
      fetchClients(1);
    }, 500);
    return () => clearTimeout(timer);
  }, [searchQuery]);

  useEffect(() => {
    fetchClients(page);
  }, [page]);

  const fetchClients = async (targetPage: number) => {
    setLoading(true);
    try {
      const res = await api.get(`/clients?page=${targetPage}&size=${pageSize}&search=${searchQuery}`);
      setClients(res.data.data || []);
      setTotalRecords(res.data.total);
      setTotalPages(Math.ceil(res.data.total / pageSize));
    } catch (err) {
      console.error('Помилка завантаження клієнтів', err);
    } finally {
      setLoading(false);
    }
  };

  const handleSelectClient = (client: Client) => {
    setSelectedClient(client);
    setSelectedCar(null);
    setCarHistory([]);
    setIsEditing(false);
    setEditName(client.full_name);
    setEditPhone(client.phone);
  };

  const handleUpdateClient = async () => {
    if (!selectedClient) return;
    try {
      await api.put(`/clients/${selectedClient.id}`, {
        full_name: editName,
        phone: editPhone
      });
      alert('Дані клієнта оновлено');
      setIsEditing(false);
      fetchClients(page);
      setSelectedClient({ ...selectedClient, full_name: editName, phone: editPhone });
    } catch (err) {
      alert('Помилка оновлення клієнта');
    }
  };

  const handleSelectCar = async (car: Car) => {
    setSelectedCar(car);
    setHistoryLoading(true);
    try {
      const res = await api.get(`/cars/${car.id}/history`);
      setCarHistory(res.data || []);
    } catch (err) {
      console.error('Помилка завантаження історії', err);
    } finally {
      setHistoryLoading(false);
    }
  };

  const handlePrintHistory = () => {
    const printContent = document.getElementById('history-print-area');
    if (!printContent) return;

    const windowPrint = window.open('', '', 'left=0,top=0,width=800,height=900,toolbar=0,scrollbars=0,status=0');
    if (!windowPrint) return;

    windowPrint.document.write(`
      <html>
        <head>
          <title>Історія обслуговування</title>
          <style>
            body { font-family: sans-serif; padding: 20px; color: #333; }
            h1 { font-size: 24px; margin-bottom: 5px; }
            h2 { font-size: 16px; color: #666; margin-bottom: 20px; border-bottom: 1px solid #ccc; padding-bottom: 10px; }
            table { width: 100%; border-collapse: collapse; margin-top: 20px; }
            th, td { border: 1px solid #ddd; padding: 10px; text-align: left; font-size: 14px; }
            th { background-color: #f9f9f9; }
            .badge { display: inline-block; padding: 3px 8px; border-radius: 12px; font-size: 11px; font-weight: bold; }
          </style>
        </head>
        <body>
          <h1>Звіт про історію обслуговування</h1>
          <h2>Автомобіль: ${selectedCar?.brand} ${selectedCar?.model} (${selectedCar?.year}) | Держ. номер: ${selectedCar?.license_plate} <br/> Клієнт: ${selectedClient?.full_name}</h2>
          ${printContent.innerHTML}
          <div style="margin-top: 40px; font-size: 12px; color: #999; text-align: center;">
            Згенеровано AutoService CRM &copy; ${new Date().getFullYear()}
          </div>
        </body>
      </html>
    `);
    windowPrint.document.close();
    windowPrint.focus();
    setTimeout(() => {
      windowPrint.print();
      windowPrint.close();
    }, 250);
  };

  if (loading && page === 1 && !searchQuery && clients.length === 0) return <div className="p-8 text-gray-500 text-center">Завантаження клієнтів...</div>;

  return (
    <div className="font-sans flex h-[calc(100vh-100px)] gap-6">
      {/* Ліва колонка: Список клієнтів */}
      <div className="w-1/3 bg-white rounded-2xl shadow-sm border border-gray-100 flex flex-col overflow-hidden">
        <div className="p-4 border-b border-gray-100 bg-gray-50/50">
          <div className="flex justify-between items-center mb-3">
            <h2 className="text-sm font-bold text-gray-800 uppercase tracking-widest">Клієнти</h2>
            <span className="text-[10px] text-gray-400 font-bold">{totalRecords} всього</span>
          </div>
          <input
            type="text"
            placeholder="Пошук за ім'ям або телефоном..."
            value={searchQuery}
            onChange={e => setSearchQuery(e.target.value)}
            className="w-full p-2.5 bg-white border border-gray-200 rounded-lg text-sm outline-none focus:ring-2 focus:ring-blue-100 transition-all"
          />
        </div>
        <div className="flex-1 overflow-y-auto">
          {clients.length === 0 ? (
            <div className="p-8 text-center text-gray-400 text-sm">Нічого не знайдено</div>
          ) : (
            clients.map(client => (
              <div
                key={client.id}
                onClick={() => handleSelectClient(client)}
                className={`p-4 border-b border-gray-50 cursor-pointer transition-colors ${selectedClient?.id === client.id ? 'bg-blue-50 border-l-4 border-l-blue-500' : 'hover:bg-gray-50 border-l-4 border-l-transparent'
                  }`}
              >
                <div className="font-bold text-gray-800">{client.full_name}</div>
                <div className="text-xs text-gray-500 mt-1">{client.phone}</div>
                <div className="text-[10px] text-blue-600 font-medium mt-2 bg-blue-100/50 inline-block px-2 py-0.5 rounded-full">
                  Авто: {client.cars.length}
                </div>
              </div>
            ))
          )}
        </div>

        {/* Пагінація */}
        {totalPages > 1 && (
          <div className="p-3 bg-gray-50 border-t border-gray-100 flex items-center justify-between gap-2">
            <button
              disabled={page === 1}
              onClick={() => setPage(p => p - 1)}
              className="p-1.5 rounded-lg border bg-white disabled:opacity-50 text-xs font-bold text-gray-600 hover:bg-gray-50 transition-all"
            >
              ←
            </button>
            <span className="text-[11px] font-bold text-gray-500 uppercase tracking-tight">
              Стор. {page} з {totalPages}
            </span>
            <button
              disabled={page === totalPages}
              onClick={() => setPage(p => p + 1)}
              className="p-1.5 rounded-lg border bg-white disabled:opacity-50 text-xs font-bold text-gray-600 hover:bg-gray-50 transition-all"
            >
              →
            </button>
          </div>
        )}
      </div>

      {/* Права колонка: Деталі та Авто */}
      <div className="w-2/3 flex flex-col gap-6 overflow-y-auto">
        {selectedClient ? (
          <>
            <div className="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
              <div className="flex justify-between items-start mb-4">
                <h2 className="text-lg font-bold text-gray-800">Картка клієнта</h2>
                <button
                  onClick={() => setIsEditing(!isEditing)}
                  className="text-xs text-blue-600 font-bold hover:underline"
                >
                  {isEditing ? 'Скасувати' : 'Редагувати'}
                </button>
              </div>

              {isEditing ? (
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-[10px] font-bold text-gray-400 uppercase mb-1">ПІБ</label>
                    <input type="text" value={editName} onChange={e => setEditName(e.target.value)} className="w-full p-2 border border-gray-200 rounded-lg text-sm outline-none" />
                  </div>
                  <div>
                    <label className="block text-[10px] font-bold text-gray-400 uppercase mb-1">Телефон</label>
                    <input type="text" value={editPhone} onChange={e => setEditPhone(e.target.value)} className="w-full p-2 border border-gray-200 rounded-lg text-sm outline-none" />
                  </div>
                  <div className="col-span-2">
                    <button onClick={handleUpdateClient} className="bg-green-600 text-white px-4 py-2 rounded-lg text-xs font-bold hover:bg-green-700">Зберегти зміни</button>
                  </div>
                </div>
              ) : (
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <div className="text-[10px] font-bold text-gray-400 uppercase mb-1">ПІБ</div>
                    <div className="text-gray-800 font-medium">{selectedClient.full_name}</div>
                  </div>
                  <div>
                    <div className="text-[10px] font-bold text-gray-400 uppercase mb-1">Телефон</div>
                    <div className="text-gray-800 font-medium">{selectedClient.phone}</div>
                  </div>
                </div>
              )}
            </div>

            <div className="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden">
              <div className="p-4 border-b border-gray-100 bg-gray-50/50">
                <h3 className="text-sm font-bold text-gray-800 uppercase tracking-widest">Автомобілі</h3>
              </div>
              <div className="divide-y divide-gray-50">
                {selectedClient.cars.length === 0 ? (
                  <div className="p-6 text-center text-gray-400 text-sm">У клієнта немає зареєстрованих авто</div>
                ) : (
                  selectedClient.cars.map(car => (
                    <div
                      key={car.id}
                      onClick={() => handleSelectCar(car)}
                      className={`p-4 flex justify-between items-center cursor-pointer transition-colors ${selectedCar?.id === car.id ? 'bg-blue-50' : 'hover:bg-gray-50'
                        }`}
                    >
                      <div className="flex items-center gap-4">
                        <div className="w-10 h-10 rounded-full bg-gray-100 flex items-center justify-center text-lg font-bold text-gray-400">
                          🚘
                        </div>
                        <div>
                          <div className="font-bold text-gray-800">{car.brand} {car.model}</div>
                          <div className="text-xs text-gray-500 mt-0.5">{car.year} рік • <span className="font-mono text-gray-600 bg-gray-100 px-1.5 py-0.5 rounded">{car.license_plate}</span></div>
                        </div>
                      </div>
                      <div className="text-blue-600 font-bold text-xs">
                        {selectedCar?.id === car.id ? 'Історія показана ↓' : 'Дивитись історію →'}
                      </div>
                    </div>
                  ))
                )}
              </div>
            </div>

            {selectedCar && (
              <div className="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden mb-8 animate-in slide-in-from-bottom-4">
                <div className="p-4 border-b border-gray-100 bg-gray-50/50 flex justify-between items-center">
                  <h3 className="text-sm font-bold text-gray-800 uppercase tracking-widest">Історія: {selectedCar.brand}</h3>
                  <button onClick={handlePrintHistory} className="text-xs bg-gray-800 text-white px-3 py-1.5 rounded-lg font-medium hover:bg-black transition-colors flex items-center gap-2">
                    🖨️ Друк звіту
                  </button>
                </div>

                {historyLoading ? (
                  <div className="p-8 text-center text-gray-400">Завантаження історії...</div>
                ) : (
                  <>
                    {/* Прихований контент тільки для друку */}
                    <div id="history-print-area" className="hidden">
                      <table>
                        <thead>
                          <tr>
                            <th>Дата</th>
                            <th>№ Наряду</th>
                            <th>Пробіг</th>
                            <th>Сума</th>
                            <th>Статус</th>
                          </tr>
                        </thead>
                        <tbody>
                          {carHistory.map(order => (
                            <tr key={order.id}>
                              <td>{new Date(order.created_at).toLocaleDateString()}</td>
                              <td>#{order.id}</td>
                              <td>{order.mileage.toLocaleString()} км</td>
                              <td>₴{order.total_amount}</td>
                              <td>{order.status}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>

                    <div className="divide-y divide-gray-50">
                      {carHistory.length === 0 ? (
                        <div className="p-8 text-center text-gray-400 text-sm">Історія обслуговування порожня</div>
                      ) : (
                        carHistory.map(order => (
                          <div key={order.id} className="p-4 flex items-center justify-between hover:bg-gray-50 transition-colors">
                            <div className="flex gap-6 items-center">
                              <div className="text-center w-16">
                                <div className="text-xs text-gray-400 font-medium">{new Date(order.created_at).toLocaleDateString()}</div>
                                <div className="text-[10px] text-gray-400">{new Date(order.created_at).toLocaleTimeString().slice(0, 5)}</div>
                              </div>
                              <div className="w-px h-8 bg-gray-200"></div>
                              <div>
                                <div className="font-bold text-gray-800">Наряд #{order.id}</div>
                                <div className="text-xs text-gray-500 mt-1 flex gap-3">
                                  <span className="flex items-center gap-1">⏱️ {order.mileage.toLocaleString()} км</span>
                                  <span className="flex items-center gap-1">💰 ₴{order.total_amount}</span>
                                </div>
                              </div>
                            </div>
                            <div className="flex items-center gap-4">
                              <span className={`px-2.5 py-1 rounded-full text-[10px] font-bold uppercase ${order.status === 'Виконано' ? 'bg-green-100 text-green-700' :
                                  order.status === 'В роботі' ? 'bg-blue-100 text-blue-700' :
                                    'bg-gray-100 text-gray-700'
                                }`}>
                                {order.status}
                              </span>
                              <button
                                onClick={() => navigate(`/orders/view/${order.id}`)}
                                className="text-xs font-bold text-blue-600 hover:text-blue-800 bg-blue-50 hover:bg-blue-100 px-3 py-1.5 rounded-lg transition-colors"
                              >
                                Деталі
                              </button>
                            </div>
                          </div>
                        ))
                      )}
                    </div>
                  </>
                )}
              </div>
            )}
          </>
        ) : (
          <div className="flex-1 flex items-center justify-center text-gray-400 bg-white rounded-2xl shadow-sm border border-gray-100 border-dashed">
            Оберіть клієнта зліва для перегляду деталей та авто
          </div>
        )}
      </div>
    </div>
  );
}
