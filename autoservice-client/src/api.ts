import axios from 'axios';

const api = axios.create({
  baseURL: 'http://localhost:8080/api',
});

// Додаємо інтерцептор для автоматичного додавання токена в кожен запит
api.interceptors.request.use((config) => {
  const saved = localStorage.getItem('crm_user');
  if (saved) {
    const { token } = JSON.parse(saved);
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
  }
  return config;
}, (error) => {
  return Promise.reject(error);
});

export default api;
