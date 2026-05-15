import { useState, type FormEvent } from "react"
import { Link, useNavigate, useLocation } from "react-router-dom"
import { useAuth } from "@/contexts/AuthContext"
import { ApiError } from "@/lib/api"
import { Header } from "@/components/Header"

export function LoginPage() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()

  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      await login(email, password)
      // Если юзер пришёл с защищённой страницы — возвращаем туда.
      // Иначе — на /orders.
      const from = (location.state as { from?: string } | null)?.from || "/orders"
      navigate(from, { replace: true })
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 401) {
          setError("Неверный email или пароль")
        } else {
          setError(`Ошибка ${err.status}: ${err.message}`)
        }
      } else {
        setError("Не удалось связаться с сервером")
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="min-h-screen bg-background text-foreground">
      <Header />

      <main className="max-w-md mx-auto px-4 py-12">
        <div className="rounded-lg border border-border bg-card p-6">
          <h1 className="text-2xl font-semibold mb-2">Вход</h1>
          <p className="text-sm text-muted-foreground mb-6">
            Войди в свой аккаунт, чтобы посмотреть свои объявления
          </p>

          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label htmlFor="email" className="block text-sm font-medium mb-1.5">
                Email
              </label>
              <input
                id="email"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="Ivan@example.com"
                className="w-full px-3 py-2 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring"
                required
                autoComplete="email"
              />
            </div>

            <div>
              <label htmlFor="password" className="block text-sm font-medium mb-1.5">
                Пароль
              </label>
              <input
                id="password"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                className="w-full px-3 py-2 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring"
                required
                autoComplete="current-password"
              />
            </div>

            {error && (
              <div className="rounded-md border border-destructive/50 bg-destructive/10 px-3 py-2 text-sm text-destructive">
                {error}
              </div>
            )}

            <button
              type="submit"
              disabled={submitting}
              className="w-full px-4 py-2 rounded-md bg-primary text-primary-foreground text-sm font-medium hover:opacity-90 transition-opacity disabled:opacity-50"
            >
              {submitting ? "Входим…" : "Войти"}
            </button>
          </form>

          <p className="text-sm text-muted-foreground text-center mt-6">
            Нет аккаунта?{" "}
            <Link
              to="/register"
              className="text-foreground font-medium hover:underline"
            >
              Зарегистрироваться
            </Link>
          </p>
        </div>
      </main>
    </div>
  )
}