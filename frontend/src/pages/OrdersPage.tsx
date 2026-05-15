import { useEffect, useState, useCallback } from "react"
import { Plus, Loader2 } from "lucide-react"
import { Header } from "@/components/Header"
import { OrderCard } from "@/components/OrderCard"
import { CreateOrderDialog } from "@/components/CreateOrderDialog"
import { useAuth } from "@/contexts/AuthContext"
import { api, ApiError } from "@/lib/api"
import type { Order, OrderStatus } from "@/types"

type StatusFilter = "all" | OrderStatus

export function OrdersPage() {
  const { user } = useAuth()

  const [orders, setOrders] = useState<Order[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [filter, setFilter] = useState<StatusFilter>("all")
  const [dialogOpen, setDialogOpen] = useState(false)

  // ID объявлений, по которым прямо сейчас идёт запрос смены статуса.
  // Set — потому что несколько параллельных операций над разными объявлениями возможны.
  const [busyIds, setBusyIds] = useState<Set<number>>(new Set())

  // useCallback — чтобы функция была стабильной и её можно было передавать в useEffect
  const fetchOrders = useCallback(async () => {
    setError(null)
    try {
      const data = await api.orders.list()
      setOrders(data.orders ?? [])
    } catch (err) {
      if (err instanceof ApiError) {
        setError(`Ошибка ${err.status}: ${err.message}`)
      } else {
        setError("Не удалось загрузить объявления")
      }
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchOrders()
  }, [fetchOrders])

  const handleToggleStatus = async (order: Order) => {
    const newStatus: OrderStatus = order.status === "active" ? "sold" : "active"

    // Помечаем "в работе"
    setBusyIds((prev) => new Set(prev).add(order.id))

    // Оптимистичное обновление: меняем статус сразу в UI,
    // а если запрос упадёт — откатим.
    // Это даёт ощущение моментальной реакции, даже если сеть медленная.
    const prevOrders = orders
    setOrders((curr) =>
      curr.map((o) => (o.id === order.id ? { ...o, status: newStatus } : o))
    )

    try {
      await api.orders.updateStatus(order.id, newStatus)
    } catch (err) {
      // Откатываем
      setOrders(prevOrders)
      if (err instanceof ApiError) {
        setError(`Не удалось обновить статус: ${err.message}`)
      } else {
        setError("Не удалось обновить статус")
      }
    } finally {
      setBusyIds((prev) => {
        const next = new Set(prev)
        next.delete(order.id)
        return next
      })
    }
  }

  const filteredOrders =
    filter === "all" ? orders : orders.filter((o) => o.status === filter)

  const activeCount = orders.filter((o) => o.status === "active").length
  const soldCount = orders.filter((o) => o.status === "sold").length

  return (
    <div className="min-h-screen bg-background text-foreground">
      <Header />

      <main className="max-w-5xl mx-auto px-4 py-8">
        {/* Заголовок страницы */}
        <div className="flex items-center justify-between mb-6 flex-wrap gap-3">
          <div>
            <h1 className="text-2xl font-semibold">Мои объявления</h1>
            <p className="text-sm text-muted-foreground mt-1">
              Привет, {user?.firstName}!
            </p>
          </div>
          <button
            onClick={() => setDialogOpen(true)}
            className="inline-flex items-center gap-2 px-4 py-2 rounded-md bg-primary text-primary-foreground text-sm font-medium hover:opacity-90 transition-opacity"
          >
            <Plus className="h-4 w-4" />
            Новое объявление
          </button>
        </div>

        {/* Фильтры */}
        <div className="flex items-center gap-2 mb-6 flex-wrap">
          <FilterButton
            label={`Все (${orders.length})`}
            active={filter === "all"}
            onClick={() => setFilter("all")}
          />
          <FilterButton
            label={`Активные (${activeCount})`}
            active={filter === "active"}
            onClick={() => setFilter("active")}
          />
          <FilterButton
            label={`Проданные (${soldCount})`}
            active={filter === "sold"}
            onClick={() => setFilter("sold")}
          />
        </div>

        {/* Глобальная ошибка */}
        {error && (
          <div className="rounded-md border border-destructive/50 bg-destructive/10 px-3 py-2 text-sm text-destructive mb-4">
            {error}
          </div>
        )}

        {/* Контент: загрузка / пусто / сетка карточек */}
        {loading ? (
          <div className="flex items-center justify-center py-16 text-muted-foreground">
            <Loader2 className="h-5 w-5 animate-spin mr-2" />
            Загружаем объявления…
          </div>
        ) : filteredOrders.length === 0 ? (
          <EmptyState
            filter={filter}
            totalCount={orders.length}
            onCreate={() => setDialogOpen(true)}
          />
        ) : (
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
            {filteredOrders.map((order) => (
              <OrderCard
                key={order.id}
                order={order}
                onToggleStatus={handleToggleStatus}
                busy={busyIds.has(order.id)}
              />
            ))}
          </div>
        )}
      </main>

      <CreateOrderDialog
        open={dialogOpen}
        onClose={() => setDialogOpen(false)}
        onCreated={fetchOrders}
      />
    </div>
  )
}

/** Кнопка-фильтр (Все / Активные / Проданные) */
function FilterButton({
  label,
  active,
  onClick,
}: {
  label: string
  active: boolean
  onClick: () => void
}) {
  return (
    <button
      onClick={onClick}
      className={`px-3 py-1.5 rounded-md text-sm font-medium transition-colors ${
        active
          ? "bg-secondary text-secondary-foreground"
          : "text-muted-foreground hover:bg-accent hover:text-foreground"
      }`}
    >
      {label}
    </button>
  )
}

/** Пустое состояние — разное в зависимости от того, есть ли вообще объявления */
function EmptyState({
  filter,
  totalCount,
  onCreate,
}: {
  filter: StatusFilter
  totalCount: number
  onCreate: () => void
}) {
  // Совсем нет объявлений
  if (totalCount === 0) {
    return (
      <div className="rounded-lg border border-dashed border-border bg-card/50 p-12 text-center">
        <h3 className="font-medium mb-2">Ещё нет объявлений</h3>
        <p className="text-sm text-muted-foreground mb-4">
          Создай своё первое объявление, чтобы оно появилось здесь
        </p>
        <button
          onClick={onCreate}
          className="inline-flex items-center gap-2 px-4 py-2 rounded-md bg-primary text-primary-foreground text-sm font-medium hover:opacity-90 transition-opacity"
        >
          <Plus className="h-4 w-4" />
          Создать первое
        </button>
      </div>
    )
  }

  // Объявления есть, но не подходят под фильтр
  const filterName = filter === "active" ? "активных" : "проданных"
  return (
    <div className="rounded-lg border border-dashed border-border bg-card/50 p-12 text-center">
      <p className="text-sm text-muted-foreground">
        Нет {filterName} объявлений
      </p>
    </div>
  )
}