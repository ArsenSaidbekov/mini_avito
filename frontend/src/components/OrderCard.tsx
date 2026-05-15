import { CheckCircle2, RotateCcw } from "lucide-react"
import type { Order } from "@/types"

type OrderCardProps = {
  order: Order
  onToggleStatus: (order: Order) => void
  busy?: boolean
}


export function OrderCard({ order, onToggleStatus, busy }: OrderCardProps) {
  const isSold = order.status === "sold"
  const createdDate = new Date(order.created_at)
  const dateStr = createdDate.toLocaleDateString("ru-RU", {
    day: "numeric",
    month: "long",
    year: "numeric",
  })

  return (
    <div
      className={`rounded-lg border border-border bg-card p-5 transition-opacity ${
        isSold ? "opacity-70" : ""
      }`}
    >
      <div className="flex items-start justify-between gap-3 mb-2">
        <h3 className="font-semibold leading-tight line-clamp-2">
          {order.title}
        </h3>
        <StatusBadge status={order.status} />
      </div>

      <p className="text-sm text-muted-foreground line-clamp-3 mb-4 min-h-[3.75rem]">
        {order.description}
      </p>

      <div className="flex items-center justify-between gap-3">
        <span className="text-xs text-muted-foreground">{dateStr}</span>
        <button
          onClick={() => onToggleStatus(order)}
          disabled={busy}
          className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-medium transition-colors disabled:opacity-50 ${
            isSold
              ? "border border-border hover:bg-accent"
              : "bg-primary text-primary-foreground hover:opacity-90"
          }`}
        >
          {isSold ? (
            <>
              <RotateCcw className="h-3.5 w-3.5" />
              Вернуть в активные
            </>
          ) : (
            <>
              <CheckCircle2 className="h-3.5 w-3.5" />
              Пометить продано
            </>
          )}
        </button>
      </div>
    </div>
  )
}


function StatusBadge({ status }: { status: Order["status"] }) {
  if (status === "sold") {
    return (
      <span className="shrink-0 inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium border border-border bg-muted text-muted-foreground">
        Продано
      </span>
    )
  }
  return (
    <span className="shrink-0 inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-green-500/10 text-green-700 dark:text-green-400 border border-green-500/20">
      Активно
    </span>
  )
}