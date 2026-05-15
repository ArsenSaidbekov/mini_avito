export type Order = {
  id: number
  user_id: number
  title: string
  description: string
  status: OrderStatus
  created_at: string
}

export type OrderStatus = "active" | "sold"

export type CreateOrderRequest = {
  title: string
  description: string
}

export type RegisterRequest = {
  email: string
  first_name: string
  last_name: string
  password: string
}

export type LoginRequest = {
  email: string
  password: string
}

export type GetOrdersResponse = {
  orders: Order[]
  count: number
}

/** Минимальная инфа об авторе объявления — приходит в ленте. */
export type Author = {
  id: number
  first_name: string
  last_name: string
  email: string
}

/** Элемент ленты — объявление + автор. */
export type FeedItem = Order & {
  author: Author
}

export type GetFeedResponse = {
  feed: FeedItem[]
  count: number
}

export type JwtPayload = {
  user_id: number
  email: string
  first_name: string
  last_name: string
  exp: number
  iat: number
}

export type CurrentUser = {
  id: number
  email: string
  firstName: string
  lastName: string
}