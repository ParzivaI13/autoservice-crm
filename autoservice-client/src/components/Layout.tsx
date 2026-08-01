import { NavLink, Outlet } from 'react-router-dom';
import { useAuth } from '../context/AuthContext'; // Підключаємо наш сейф

export default function Layout() {
  const { user, logout } = useAuth(); // Дістаємо користувача і функцію виходу

  return (
    <div className="flex h-screen min-h-[700px] bg-gray-100">
      
      {/* SIDEBAR */}
      <div className="w-[220px] min-w-[220px] bg-white border-r border-gray-200 flex flex-col">
        <div className="p-4 border-b border-gray-200">
          <div className="text-[15px] font-medium text-gray-900">AutoService CRM</div>
          <div className="text-[11px] text-gray-500 mt-1">Інформаційна система</div>
        </div>

        {/* ВИДАЛИЛИ <select>. Тепер просто показуємо ім'я користувача */}
        <div className="p-4 border-b border-gray-200 bg-gray-50">
          <div className="text-[13px] font-medium text-gray-800">@{user?.login}</div>
          <div className="text-[11px] text-gray-500 mt-0.5">{user?.roleName}</div>
        </div>

        <nav className="flex-1 py-2 overflow-y-auto">
          <div className="px-3.5 pt-3 pb-1 text-[10px] font-medium text-gray-400 tracking-wider uppercase">Головне</div>
          
          {/* Дашборд бачать тільки Адмін та Менеджер */}
          {(user?.role === 'Керівник' || user?.role === 'Менеджер') && (
            <NavLink to="/" className={({isActive}) => `flex items-center gap-2.5 px-3.5 py-2 text-[13px] cursor-pointer transition-colors ${isActive ? 'bg-blue-50 text-blue-700 font-medium' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'}`}>
              Дашборд
            </NavLink>
          )}

          {/* Клієнтів бачать Адмін та Менеджер */}
          {(user?.role === 'Керівник' || user?.role === 'Менеджер') && (
            <>
              <div className="px-3.5 pt-3 pb-1 text-[10px] font-medium text-gray-400 tracking-wider uppercase">Робота</div>
              <NavLink to="/clients" className={({isActive}) => `flex items-center gap-2.5 px-3.5 py-2 text-[13px] cursor-pointer transition-colors ${isActive ? 'bg-blue-50 text-blue-700 font-medium' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'}`}>
                Клієнти та Авто
              </NavLink>
            </>
          )}

          {/* Наряди бачать Адмін, Менеджер і Механік */}
          {(user?.role === 'Керівник' || user?.role === 'Менеджер' || user?.role === 'Механік') && (
            <>
              {user?.role === 'Механік' && <div className="px-3.5 pt-3 pb-1 text-[10px] font-medium text-gray-400 tracking-wider uppercase">Робота</div>}
              <NavLink to="/orders" className={({isActive}) => `flex items-center gap-2.5 px-3.5 py-2 text-[13px] cursor-pointer transition-colors ${isActive ? 'bg-blue-50 text-blue-700 font-medium' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'}`}>
                Наряди
              </NavLink>
            </>
          )}
          
          {/* Склад та Юзери бачать усі (Механік теж склад, Юзери тільки Адмін/Менеджер) */}
          {(user?.role === 'Керівник' || user?.role === 'Менеджер') && (
            <NavLink to="/users" className={({isActive}) => `flex items-center gap-2.5 px-3.5 py-2 text-[13px] cursor-pointer transition-colors ${isActive ? 'bg-blue-50 text-blue-700 font-medium' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'}`}>
              Доступи та Юзери
            </NavLink>
          )}

          <NavLink to="/inventory" className={({isActive}) => `flex items-center gap-2.5 px-3.5 py-2 text-[13px] cursor-pointer transition-colors ${isActive ? 'bg-blue-50 text-blue-700 font-medium' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'}`}>
            Склад
          </NavLink>
        </nav>

        {/* Кнопка виходу внизу */}
        <div className="p-3 border-t border-gray-200">
          <button 
            onClick={logout}
            className="w-full text-left px-3.5 py-2 text-[12px] text-red-600 hover:bg-red-50 rounded-md transition-colors"
          >
            Вийти з системи
          </button>
        </div>
      </div>

      {/* MAIN CONTENT AREA */}
      <div className="flex-1 flex flex-col overflow-hidden">
        <div className="h-[52px] bg-white border-b border-gray-200 flex items-center justify-between px-5">
          <div className="text-[15px] font-medium">Робоча панель</div>
          <div className="flex items-center gap-2">
            {/* Динамічний бейдж ролі */}
            <span className={`text-[11px] px-2.5 py-1 rounded-full font-medium ${
              user?.role === 'Керівник' ? 'bg-green-100 text-green-700' : 'bg-blue-50 text-blue-700'
            }`}>
              {user?.roleName}
            </span>
          </div>
        </div>

        <div className="flex-1 overflow-y-auto p-5">
          <Outlet />
        </div>
      </div>
    </div>
  );
}