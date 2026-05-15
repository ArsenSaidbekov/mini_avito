import type { JwtPayload, CurrentUser } from "@/types"

/**
 * Парсит JWT и возвращает его payload.
 * JWT состоит из трёх частей через точку: header.payload.signature
 * Каждая часть закодирована base64url. Нам нужна только payload (вторая).
 *
 * ВАЖНО: на фронте подпись JWT мы НЕ проверяем — это делает бэкенд.
 * Фронт только читает данные из payload для отображения.
 */
export function parseJwt(token: string): JwtPayload | null {
  try {
    const parts = token.split(".")
    if (parts.length !== 3) return null

    // base64url → base64 (заменяем символы и добавляем padding)
    const base64 = parts[1].replace(/-/g, "+").replace(/_/g, "/")
    const padded = base64 + "=".repeat((4 - (base64.length % 4)) % 4)
    const decoded = atob(padded)

    return JSON.parse(decoded) as JwtPayload
  } catch {
    return null
  }
}

/**
 * Проверяет, не истёк ли токен.
 * exp в JWT — это unix timestamp в СЕКУНДАХ, а Date.now() возвращает миллисекунды.
 */
export function isTokenExpired(token: string): boolean {
  const payload = parseJwt(token)
  if (!payload) return true
  return payload.exp * 1000 < Date.now()
}

/**
 * Превращает payload JWT в удобную структуру CurrentUser.
 */
export function userFromToken(token: string): CurrentUser | null {
  const payload = parseJwt(token)
  if (!payload) return null
  return {
    id: payload.user_id,
    email: payload.email,
    firstName: payload.first_name,
    lastName: payload.last_name,
  }
}