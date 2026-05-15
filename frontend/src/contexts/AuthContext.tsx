import {
  createContext,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react"
import { api, ApiError, setUnauthorizedHandler } from "@/lib/api"
import { isTokenExpired, userFromToken } from "@/lib/jwt"
import type { CurrentUser } from "@/types"

type AuthContextValue = {
  user: CurrentUser | null
  isAuthenticated: boolean
  isLoading: boolean
  login: (email: string, password: string) => Promise<void>
  register: (
    email: string,
    firstName: string,
    lastName: string,
    password: string
  ) => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<CurrentUser | null>(null)
  const [isLoading, setIsLoading] = useState(true)

  // Восстанавливаем сессию из localStorage при старте
  useEffect(() => {
    const token = localStorage.getItem("token")
    if (token && !isTokenExpired(token)) {
      const userFromTk = userFromToken(token)
      if (userFromTk) setUser(userFromTk)
    } else if (token) {
      localStorage.removeItem("token")
    }
    setIsLoading(false)
  }, [])

  // Подписываемся на 401 от API — если токен внезапно протух,
  // автоматически логаут (юзер увидит /login).
  useEffect(() => {
    setUnauthorizedHandler(() => {
      localStorage.removeItem("token")
      setUser(null)
    })
  }, [])

  const login = async (email: string, password: string) => {
    const { token } = await api.auth.login({ email, password })
    localStorage.setItem("token", token)
    const userFromTk = userFromToken(token)
    if (!userFromTk) {
      throw new ApiError(500, "Invalid token received from server")
    }
    setUser(userFromTk)
  }

  const register = async (
    email: string,
    firstName: string,
    lastName: string,
    password: string
  ) => {
    await api.auth.register({
      email,
      first_name: firstName,
      last_name: lastName,
      password,
    })
    await login(email, password)
  }

  const logout = () => {
    localStorage.removeItem("token")
    setUser(null)
  }

  return (
    <AuthContext.Provider
      value={{
        user,
        isAuthenticated: user !== null,
        isLoading,
        login,
        register,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error("useAuth must be used inside <AuthProvider>")
  }
  return ctx
}