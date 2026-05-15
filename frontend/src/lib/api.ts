import type {
  Order,
  CreateOrderRequest,
  RegisterRequest,
  LoginRequest,
  GetOrdersResponse,
  GetFeedResponse,
  OrderStatus,
} from "@/types"

const API_BASE = "/api"

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
    this.name = "ApiError"
  }
}

let onUnauthorized: (() => void) | null = null

export function setUnauthorizedHandler(handler: () => void) {
  onUnauthorized = handler
}

async function request<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const token = localStorage.getItem("token")

  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(options.headers as Record<string, string>),
  }

  if (token) {
    headers["Authorization"] = `Bearer ${token}`
  }

  const response = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  })

  if (!response.ok) {
    const text = await response.text()

    if (response.status === 401 && !path.startsWith("/login") && !path.startsWith("/register")) {
      onUnauthorized?.()
    }

    throw new ApiError(response.status, text || response.statusText)
  }

  const text = await response.text()
  if (!text) return {} as T
  return JSON.parse(text) as T
}

export const api = {
  auth: {
    register: (data: RegisterRequest) =>
      request<{ status: string; id: number }>("/register", {
        method: "POST",
        body: JSON.stringify(data),
      }),

    login: (data: LoginRequest) =>
      request<{ token: string }>("/login", {
        method: "POST",
        body: JSON.stringify(data),
      }),
  },

  orders: {
    list: () => request<GetOrdersResponse>("/orders"),

    getById: (id: number) => request<Order>(`/orders/${id}`),

    create: (data: CreateOrderRequest) =>
      request<{ status: string; id: number }>("/orders", {
        method: "POST",
        body: JSON.stringify(data),
      }),

    updateStatus: (id: number, status: OrderStatus) =>
      request<{ status: string; message: string }>(`/orders/${id}/status`, {
        method: "PATCH",
        body: JSON.stringify({ status }),
      }),

    /**
     * Лента активных объявлений всех других пользователей.
     * Поддерживает пагинацию через limit/offset.
     */
    feed: (params?: { limit?: number; offset?: number }) => {
      const query = new URLSearchParams()
      if (params?.limit !== undefined) query.set("limit", String(params.limit))
      if (params?.offset !== undefined) query.set("offset", String(params.offset))
      const qs = query.toString()
      return request<GetFeedResponse>(`/feed${qs ? `?${qs}` : ""}`)
    },
  },
}