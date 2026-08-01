export interface User {
  id: number;
  login: string;
  role: string;
  roleName?: string;
  token: string;
}

export interface AppUserItem {
  id: number;
  employee_id: number | null;
  login: string;
  role_id: number;
  role_name: string;
  is_active: boolean;
}

export interface Role {
  id: number;
  role_name: string;
}

export interface Employee {
  id: number;
  full_name: string;
  position: string;
}

export interface Car {
  id: number;
  brand: string;
  model: string;
  year: number;
  license_plate: string;
}

export interface Client {
  id: number;
  full_name: string;
  phone: string;
  vip_status?: boolean;
  cars: Car[];
}

export interface ServiceCatalogItem {
  id: number;
  name: string;
  standard_hours: number;
  price: number;
}

export interface OrderServiceItem {
  id: number;
  name: string;
  hours: number;
  rate: number;
  mechanic_id?: number | null;
}

export interface OrderPartItem {
  id: number;
  batch_id: number;
  article: string;
  name: string;
  qty: number;
  cost_price: number;
  current_price: number;
}

export interface OrderListItem {
  id: number;
  car_info: string;
  client_name: string;
  status: string;
  total_amount: number;
  mileage: number;
  created_at: string;
}

export interface OrderDetailService {
  service_id: number;
  name: string;
  fact_hours: number;
  price: number;
  mechanic_id: number | null;
  mechanic_name: string;
}

export interface OrderDetailPart {
  batch_id: number;
  name: string;
  article: string;
  qty: number;
  price: number;
}

export interface OrderDetail {
  id: number;
  car_id: number;
  car_info: string;
  car_plate: string;
  client_id: number;
  client_name: string;
  status: string;
  total_amount: number;
  mileage: number;
  created_at: string;
  services: OrderDetailService[];
  parts: OrderDetailPart[];
}

export interface InventoryItem {
  article: string;
  name: string;
  batch_id: number;
  quantity: number;
  cost_price: number;
  critical_level: number;
  status: string;
}

export interface MechanicStat {
  mechanic_name: string;
  orders_count: number;
  total_hours: number;
}

export interface AuditLog {
  id: number;
  table_name: string;
  record_id: number;
  action_type: string;
  old_data: string;
  new_data: string;
  db_user: string;
  changed_at: string;
}

export interface DashboardMetrics {
  active_orders: number;
  cars_in_repair: number;
  deficit_parts: number;
  monthly_revenue: number;
  mechanic_stats: MechanicStat[] | null;
  audit_logs: AuditLog[] | null;
}

export interface PaginatedResponse<T> {
  total: number;
  page: number;
  size: number;
  data: T[];
}
