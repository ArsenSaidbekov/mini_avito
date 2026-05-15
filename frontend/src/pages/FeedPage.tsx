import { useEffect, useState, useCallback } from "react"
import { Loader2 } from "lucide-react"
import { Header } from "@/components/Header"
import { FeedCard } from "@/components/FeedCard"
import { api, ApiError } from "@/lib/api"
import type { FeedItem } from "@/types"

const PAGE_SIZE = 12

export function FeedPage() {
  const [items, setItems] = useState<FeedItem[]>([])
  const [loading, setLoading] = useState(true)
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState<string | null>(null)
  // Когда последний запрос вернул меньше чем PAGE_SIZE — значит больше нечего грузить
  const [hasMore, setHasMore] = useState(true)

  const fetchPage = useCallback(async (offset: number, isInitial: boolean) => {
    setError(null)
    if (isInitial) setLoading(true)
    else setLoadingMore(true)

    try {
      const data = await api.orders.feed({ limit: PAGE_SIZE, offset })
      const newItems = data.feed ?? []

      if (isInitial) {
        setItems(newItems)
      } else {
        setItems((prev) => [...prev, ...newItems])
      }

      // Если бэкенд вернул меньше чем мы просили — это последняя страница
      setHasMore(newItems.length === PAGE_SIZE)
    } catch (err) {
      if (err instanceof ApiError) {
        setError(`Ошибка ${err.status}: ${err.message}`)
      } else {
        setError("Не удалось загрузить ленту")
      }
    } finally {
      setLoading(false)
      setLoadingMore(false)
    }
  }, [])

  // Первая загрузка
  useEffect(() => {
    fetchPage(0, true)
  }, [fetchPage])

  const handleLoadMore = () => {
    fetchPage(items.length, false)
  }

  return (
    <div className="min-h-screen bg-background text-foreground">
      <Header />

      <main className="max-w-5xl mx-auto px-4 py-8">
        <div className="mb-6">
          <h1 className="text-2xl font-semibold">Лента объявлений</h1>
          <p className="text-sm text-muted-foreground mt-1">
            Активные объявления других пользователей
          </p>
        </div>

        {error && (
          <div className="rounded-md border border-destructive/50 bg-destructive/10 px-3 py-2 text-sm text-destructive mb-4">
            {error}
          </div>
        )}

        {loading ? (
          <div className="flex items-center justify-center py-16 text-muted-foreground">
            <Loader2 className="h-5 w-5 animate-spin mr-2" />
            Загружаем ленту…
          </div>
        ) : items.length === 0 ? (
          <div className="rounded-lg border border-dashed border-border bg-card/50 p-12 text-center">
            <h3 className="font-medium mb-2">В ленте пока пусто</h3>
            <p className="text-sm text-muted-foreground">
              Здесь будут появляться объявления других пользователей, когда они их разместят
            </p>
          </div>
        ) : (
          <>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
              {items.map((item) => (
                <FeedCard key={item.id} item={item} />
              ))}
            </div>

            {/* Кнопка "Загрузить ещё" — показываем только если есть что грузить */}
            {hasMore && (
              <div className="flex justify-center mt-6">
                <button
                  onClick={handleLoadMore}
                  disabled={loadingMore}
                  className="inline-flex items-center gap-2 px-4 py-2 rounded-md border border-border text-sm font-medium hover:bg-accent transition-colors disabled:opacity-50"
                >
                  {loadingMore ? (
                    <>
                      <Loader2 className="h-4 w-4 animate-spin" />
                      Загружаем…
                    </>
                  ) : (
                    "Загрузить ещё"
                  )}
                </button>
              </div>
            )}

            {/* Когда всё загружено — приятная подсказка */}
            {!hasMore && items.length > PAGE_SIZE && (
              <div className="text-center mt-6 text-xs text-muted-foreground">
                Это все объявления в ленте
              </div>
            )}
          </>
        )}
      </main>
    </div>
  )
}