import type { ReactNode } from 'react'
import { cn } from '../../lib/utils'

interface CardProps {
  icon: ReactNode
  label: string
  value: string | number
  trend?: string
  trendUp?: boolean
}

export function Card({ icon, label, value, trend, trendUp }: CardProps) {
  return (
    <div className="bg-deep-800/50 border border-deep-700 rounded-xl p-5 hover:border-deep-600 transition-all duration-300 hover:translate-y-[-2px]">
      <div className="flex items-start justify-between mb-3">
        <div className="p-2.5 rounded-lg bg-indigo-500/10 text-indigo-400">
          {icon}
        </div>
        {trend && (
          <span className={cn(
            'text-xs font-medium px-2 py-0.5 rounded-full',
            trendUp ? 'bg-emerald-500/10 text-emerald-400' : 'bg-rose-500/10 text-rose-400',
          )}>
            {trend}
          </span>
        )}
      </div>
      <p className="text-2xl font-heading font-bold text-deep-100 mb-1">{value}</p>
      <p className="text-sm text-deep-400">{label}</p>
    </div>
  )
}
