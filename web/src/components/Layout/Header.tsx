import { Menu } from 'lucide-react'
import { useApp } from '../../context/AppContext'

export default function Header() {
  const { dispatch } = useApp()
  return (
    <header className="h-16 bg-deep-900/80 backdrop-blur-sm border-b border-deep-700 flex items-center justify-between px-6 sticky top-0 z-40">
      <button
        onClick={() => dispatch({ type: 'TOGGLE_SIDEBAR' })}
        className="p-2 rounded-lg text-deep-300 hover:text-deep-100 hover:bg-deep-800 transition-colors lg:hidden"
      >
        <Menu size={20} />
      </button>
      <div className="flex-1" />
      <div className="flex items-center gap-4">
        <div className="flex items-center gap-2 px-3 py-1.5 rounded-full bg-emerald-500/10 border border-emerald-500/20">
          <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse" />
          <span className="text-xs text-emerald-400 font-medium">系统正常</span>
        </div>
      </div>
    </header>
  )
}
