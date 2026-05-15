import { useState, useEffect, type FormEvent } from "react"
import { X } from "lucide-react"
import { api, ApiError } from "@/lib/api"

type CreateOrderDialogProps = {
  open: boolean
  onClose: () => void
  /** Колбэк вызывается после успешного создания. */
  onCreated: () => void
}

export function CreateOrderDialog({
  open,
  onClose,
  onCreated,
}: CreateOrderDialogProps) {
  const [title, setTitle] = useState("")
  const [description, setDescription] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // При закрытии модалки чистим форму
  useEffect(() => {
    if (!open) {
      setTitle("")
      setDescription("")
      setError(null)
      setSubmitting(false)
    }
  }, [open])

  // Закрытие на Esc — приятная мелочь
  useEffect(() => {
    if (!open) return
    const handler = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose()
    }
    window.addEventListener("keydown", handler)
    return () => window.removeEventListener("keydown", handler)
  }, [open, onClose])

  if (!open) return null

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      await api.orders.create({ title, description })
      onCreated()
      onClose()
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message || `Ошибка ${err.status}`)
      } else {
        setError("Не удалось создать объявление")
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    // Backdrop — затемнение фона. Клик по нему = закрыть.
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
      onClick={onClose}
    >
      {/* Сама модалка. stopPropagation чтобы клик внутри не закрывал. */}
      <div
        className="w-full max-w-md rounded-lg border border-border bg-card shadow-lg"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between p-4 border-b border-border">
          <h2 className="font-semibold">Новое объявление</h2>
          <button
            onClick={onClose}
            className="p-1 rounded hover:bg-accent transition-colors"
            aria-label="Закрыть"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-4 space-y-4">
          <div>
            <label htmlFor="title" className="block text-sm font-medium mb-1.5">
              Заголовок
            </label>
            <input
              id="title"
              type="text"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Например: Продаю велосипед"
              className="w-full px-3 py-2 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring"
              required
              minLength={1}
              maxLength={255}
              autoFocus
            />
          </div>

          <div>
            <label htmlFor="description" className="block text-sm font-medium mb-1.5">
              Описание
            </label>
            <textarea
              id="description"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Состояние, особенности, контакты..."
              rows={5}
              className="w-full px-3 py-2 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring resize-none"
              required
              minLength={1}
              maxLength={2000}
            />
            <p className="text-xs text-muted-foreground mt-1">
              {description.length} / 2000
            </p>
          </div>

          {error && (
            <div className="rounded-md border border-destructive/50 bg-destructive/10 px-3 py-2 text-sm text-destructive">
              {error}
            </div>
          )}

          <div className="flex justify-end gap-2 pt-2">
            <button
              type="button"
              onClick={onClose}
              disabled={submitting}
              className="px-4 py-2 rounded-md border border-border text-sm font-medium hover:bg-accent transition-colors disabled:opacity-50"
            >
              Отмена
            </button>
            <button
              type="submit"
              disabled={submitting}
              className="px-4 py-2 rounded-md bg-primary text-primary-foreground text-sm font-medium hover:opacity-90 transition-opacity disabled:opacity-50"
            >
              {submitting ? "Создаём…" : "Опубликовать"}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}