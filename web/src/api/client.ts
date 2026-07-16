import axios from 'axios'

// 统一 API 客户端：自动带 token、统一处理 401 跳登录。
const client = axios.create({
  baseURL: '/api',
  timeout: 15000,
})

client.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

client.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      localStorage.removeItem('token')
      window.location.href = '/login'
    }
    return Promise.reject(err)
  },
)

// 后端统一返回体 { code, message, data }
export interface ApiBody<T> {
  code: number
  message: string
  data: T
}

export async function get<T>(url: string, params?: any): Promise<T> {
  const res = await client.get<ApiBody<T>>(url, { params })
  return res.data.data
}

export async function post<T>(url: string, body?: any): Promise<T> {
  const res = await client.post<ApiBody<T>>(url, body)
  return res.data.data
}

export async function put<T>(url: string, body?: any): Promise<T> {
  const res = await client.put<ApiBody<T>>(url, body)
  return res.data.data
}

export async function del<T>(url: string): Promise<T> {
  const res = await client.delete<ApiBody<T>>(url)
  return res.data.data
}

export async function upload<T>(url: string, formData: FormData): Promise<T> {
  const res = await client.post<ApiBody<T>>(url, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
  return res.data.data
}

export default client
