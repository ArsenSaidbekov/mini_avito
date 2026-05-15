import { Mail } from "lucide-react"
import type { FeedItem } from "@/types"

type FeedCardProps = {
  item: FeedItem
}

export function FeedCard({ item }: FeedCardProps) {
  const createdDate = new Date(item.created_at)
  const dateStr = createdDate.toLocaleDateString("ru-RU", {
    day: "numeric",
    month: "long",
    year: "numeric",
  })

  const initials = getInitials(item.author.first_name, item.author.last_name)
  const fullName = `${item.author.first_name} ${item.author.last_name}`

  return (
    <div className="rounded-lg border border-border bg-card p-5 flex flex-col">
      {/* Заголовок и бейдж */}
      <div className="flex items-start justify-between gap-3 mb-2">
        <h3 className="font-semibold leading-tight line-clamp-2">
          {item.title}
        </h3>
        <span className="shrink-0 inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-green-500/10 text-green-700 dark:text-green-400 border border-green-500/20">
          Активно
        </span>
      </div>

      {/* Описание */}
      <p className="text-sm text-muted-foreground line-clamp-3 mb-4 min-h-[3.75rem]">
        {item.description}
      </p>

      {/* Дата */}
      <div className="text-xs text-muted-foreground mb-3">{dateStr}</div>

      {/* Автор — отделённый блок снизу */}
      <div className="mt-auto pt-3 border-t border-border flex items-center gap-3">
        <div className="shrink-0 w-9 h-9 rounded-full bg-secondary text-secondary-foreground flex items-center justify-center text-xs font-semibold">
          {initials}
        </div>
        <div className="flex-1 min-w-0">
          <div className="text-sm font-medium truncate">{fullName}</div>
           <a
            href={`mailto:${item.author.email}`}
            className="text-xs text-muted-foreground hover:text-foreground inline-flex items-center gap-1 truncate"
            title={`Написать на ${item.author.email}`}
          >
            <Mail className="h-3 w-3 shrink-0" />
            <span className="truncate">{item.author.email}</span>
          </a>
        </div>
      </div>
    </div>
  )
}

/** Возвращает инициалы из имени и фамилии для кружка-аватара. */
function getInitials(firstName: string, lastName: string): string {
  const f = firstName.trim().charAt(0).toUpperCase()
  const l = lastName.trim().charAt(0).toUpperCase()
  return `${f}${l}` || "?"
}