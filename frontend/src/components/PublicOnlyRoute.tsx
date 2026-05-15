import { Navigate } from "react-router-dom"
import { useAuth } from "@/contexts/AuthContext"
import type { ReactNode } from "react"

/**
 * Роут "только для гостей". Если юзер уже залогинен — редирект на /orders.
 * Используется на /login и /register, чтобы залогиненный пользователь
 * случайно не попал на форму входа.
 */
export function PublicOnlyRoute({ children }: { children: ReactNode }) {
  const { isAuthenticated, isLoading } = useAuth()

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background text-foreground">
        <div className="text-muted-foreground">Загрузка…</div>
      </div>
    )
  }

  if (isAuthenticated) {
    return <Navigate to="/orders" replace />
  }

  return <>{children}</>
}