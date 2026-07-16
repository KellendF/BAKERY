import { get, post, put, del, upload } from './client'

// ---------- 类型定义（与后端 DTO 对应）----------
export interface LoginResult {
  token: string
  user: { id: number; username: string; name: string; role: string }
}

export interface PageData<T> {
  list: T[]
  total: number
  page: number
  pageSize: number
}

export interface Material {
  id: number
  code: string
  name: string
  category: string
  unit: string
  spec: string
  costPrice: number
  safetyStock: number
  shelfLifeDays: number
  supplier: string
}

export interface Product {
  id: number
  code: string
  name: string
  category: string
  price: number
}

export interface Recipe {
  id: number
  productId: number
  name: string
  yield: number
  unit: string
  note: string
}

export interface RecipeCostItem {
  materialId: number
  materialName: string
  quantity: number
  unit: string
  unitCost: number
  subTotal: number
}
export interface RecipeCost {
  recipeId: number
  recipeName: string
  yield: number
  unit: string
  totalCost: number
  costPerUnit: number
  items: RecipeCostItem[]
}

export interface InventoryView {
  materialId: number
  materialCode: string
  materialName: string
  category: string
  unit: string
  quantity: number
  safetyStock: number
  costPrice: number
  lowStock: boolean
  expiringSoon: boolean
}

export interface AlertItem {
  materialId: number
  materialCode: string
  materialName: string
  unit: string
  currentQty: number
  safetyStock: number
  gap: number
}
export interface ExpiryItem {
  batchNo: string
  materialId: number
  materialName: string
  remaining: number
  expiryDate: string
  daysLeft: number
}

export interface ProductionPlan {
  id: number
  productId: number
  recipeId: number
  planQty: number
  planDate: string
  status: string
  operator: string
  note: string
}

export interface ImportPreview {
  columns: { sourceHeader: string; sample: string }[]
  rows: Record<string, string>[]
  targets: { key: string; label: string }[]
  suggested: Record<string, string>
  totalRows: number
}
export interface ImportResult {
  imported: number
  skipped: number
  errors: string[]
}

// ---------- 认证 ----------
export const authApi = {
  login: (username: string, password: string) =>
    post<LoginResult>('/auth/login', { username, password }),
}

// ---------- 库存 ----------
export const inventoryApi = {
  list: (params: { page?: number; pageSize?: number; keyword?: string }) =>
    get<PageData<InventoryView>>('/inventory', params),
  inbound: (body: any) => post('/inventory/inbound', body),
  outbound: (body: any) => post('/inventory/outbound', body),
  check: (body: any) => post('/inventory/check', body),
  stockIns: (params: any) => get<PageData<any>>('/inventory/stock-ins', params),
  stockOuts: (params: any) => get<PageData<any>>('/inventory/stock-outs', params),
  safetyAlert: () => get<AlertItem[]>('/inventory/alerts/safety'),
  expiryAlert: (days = 7) => get<ExpiryItem[]>('/inventory/alerts/expiry', { days }),
}

// ---------- 配方 / 原料 / 成品 ----------
export const recipeApi = {
  listMaterials: (params: any) => get<PageData<Material>>('/materials', params),
  createMaterial: (body: any) => post('/materials', body),
  updateMaterial: (id: number, body: any) => put(`/materials/${id}`, body),
  listProducts: (params: any) => get<PageData<Product>>('/products', params),
  createProduct: (body: any) => post('/products', body),
  updateProduct: (id: number, body: any) => put(`/products/${id}`, body),
  listRecipes: (params: any) => get<PageData<Recipe>>('/recipes', params),
  createRecipe: (body: any) => post('/recipes', body),
  updateRecipe: (id: number, body: any) => put(`/recipes/${id}`, body),
  recipeCost: (id: number) => get<RecipeCost>(`/recipes/${id}/cost`),
  recipeItems: (id: number) => get<any[]>(`/recipes/${id}/items`),
}

// ---------- 生产计划 ----------
export const productionApi = {
  list: (params: any) => get<PageData<ProductionPlan>>('/production', params),
  create: (body: any) => post('/production', body),
  updateStatus: (id: number, status: string) =>
    put(`/production/${id}/status`, { status }),
}

// ---------- 导入 ----------
export const importApi = {
  template: () => {
    window.open('/api/import/template', '_blank')
  },
  preview: (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return upload<ImportPreview>('/import/preview', fd)
  },
  execute: (file: File, mapping: Record<string, string>) => {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('mapping', JSON.stringify(mapping))
    return upload<ImportResult>('/import/execute', fd)
  },
}

// ---------- 仪表盘 ----------
export const dashboardApi = {
  overview: () =>
    get<{
      safetyCount: number
      expiryCount: number
      safety: AlertItem[]
      expiry: ExpiryItem[]
      materialTotal: number
      recipeTotal: number
      productionTotal: number
    }>('/dashboard/overview'),
}

// ---------- 系统配置 / 预警通知 ----------
export interface NotificationConfig {
  id: number
  channel: string // dingtalk / serverchan
  name: string
  webhook: string
  enabled: boolean
  notifySafetyStock: boolean
  notifyExpiry: boolean
  atMobiles?: string[] // 推送时 @ 的群成员手机号（仅钉钉有效）
  createdAt: string
  updatedAt: string
}
export interface NotifyResult {
  sent: number
  failed: number
  safetyCount: number
  expiryCount: number
  details: string[]
}

export const notificationApi = {
  list: () => get<NotificationConfig[]>('/notifications'),
  create: (body: any) => post<NotificationConfig>('/notifications', body),
  update: (id: number, body: any) => put<NotificationConfig>(`/notifications/${id}`, body),
  remove: (id: number) => del(`/notifications/${id}`),
  test: (id: number) => post(`/notifications/test/${id}`),
  pushAlerts: () => post<NotifyResult>('/notifications/push-alerts'),
}

// ---------- 系统设置 / 自动预警推送 ----------
export interface SystemSettings {
  autoPushEnabled: boolean
  autoPushTimes: string[] // ["09:00","18:00"]
}

export const systemApi = {
  get: () => get<SystemSettings>('/system/settings'),
  update: (body: SystemSettings) => put('/system/settings', body),
}
