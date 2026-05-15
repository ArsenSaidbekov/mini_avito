import { Moon, Sun, LogOut } from "lucide-react"
import { Link, useNavigate, useLocation } from "react-router-dom"
import { useTheme } from "@/contexts/ThemeContext"
import { useAuth } from "@/contexts/AuthContext"

export function Header() {
  const { theme, toggleTheme } = useTheme()
  const { user, isAuthenticated, logout } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()

  const handleLogout = () => {
    logout()
    navigate("/login")
  }

  return (
    <header className="border-b border-border">
      <div className="max-w-5xl mx-auto px-4 py-4 flex items-center justify-between gap-4">
        {/* Левая часть: логотип + навигация */}
        <div className="flex items-center gap-6">
          <Link to="/" className="text-xl font-semibold hover:opacity-80 transition-opacity">
            Mini Avito
          </Link>

          {isAuthenticated && (
            <nav className="flex items-center gap-1">
              <NavLink to="/feed" current={location.pathname}>
                Лента
              </NavLink>
              <NavLink to="/orders" current={location.pathname}>
                Мои объявления
              </NavLink>
            </nav>
          )}
        </div>

        {/* Правая часть: email + действия */}
        <div className="flex items-center gap-2">
          {isAuthenticated && user && (
            <>
              <span className="text-sm text-muted-foreground mr-2 hidden md:inline">
                {user.email}
              </span>
              <button
                onClick={handleLogout}
                className="p-2 rounded-md hover:bg-accent transition-colors"
                aria-label="Выйти"
                title="Выйти"
              >
                <LogOut className="h-5 w-5" />
              </button>
            </>
          )}
          <button
            onClick={toggleTheme}
            className="p-2 rounded-md hover:bg-accent transition-colors"
            aria-label="Переключить тему"
            title="Переключить тему"
          >
            {theme === "light" ? (
              <Moon className="h-5 w-5" />
            ) : (
              <Sun className="h-5 w-5" />
            )}
          </button>
        </div>
      </div>
    </header>
  )
}

/** Ссылка навигации с подсветкой активного состояния */
function NavLink({
  to,
  current,
  children,
}: {
  to: string
  current: string
  children: React.ReactNode
}) {
  const active = current === to
  return (
    <Link
      to={to}
      className={`px-3 py-1.5 rounded-md text-sm font-medium transition-colors ${
        active
          ? "bg-secondary text-secondary-foreground"
          : "text-muted-foreground hover:bg-accent hover:text-foreground"
      }`}
    >
      {children}
    </Link>
  )
}