import { NavLink } from 'react-router'
import {
  LayoutDashboard, MessageSquare, Cpu, Key, Users, Package, FileText,
} from 'lucide-react'

const navItems = [
  { to: '/', label: '控制台', icon: LayoutDashboard },
  { to: '/conversations', label: 'AI 对话', icon: MessageSquare },
  { to: '/models', label: '模型管理', icon: Cpu },
  { to: '/apikeys', label: 'API 密钥', icon: Key },
  { to: '/users', label: '用户管理', icon: Users },
  { to: '/products', label: '产品管理', icon: Package },
  { to: '/logs', label: '日志查看', icon: FileText },
]

export default function Sidebar() {
  return (
    <aside className="w-60 h-screen fixed left-0 top-0 bg-deep-900 border-r border-deep-700 flex flex-col z-50">
      <div className="h-16 flex items-center gap-3 px-5 border-b border-deep-700">
        <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-indigo-500 to-cyber-500 flex items-center justify-center">
          <span className="text-white font-heading font-bold text-sm">AI</span>
        </div>
        <span className="font-heading font-semibold text-deep-100 text-lg">AI Chat</span>
      </div>
      <nav className="flex-1 py-4 px-3 space-y-1">
        {navItems.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end={item.to === '/'}
            className={({ isActive }: { isActive: boolean }) =>
              `flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all duration-200 ${
                isActive
                  ? 'bg-indigo-500/10 text-indigo-400 border border-indigo-500/20'
                  : 'text-deep-300 hover:text-deep-100 hover:bg-deep-800 border border-transparent'
              }`
            }
          >
            <item.icon size={18} />
            <span>{item.label}</span>
          </NavLink>
        ))}
      </nav>
      <div className="px-5 py-4 border-t border-deep-700">
        <div className="flex items-center gap-3">
          <div className="w-8 h-8 rounded-full bg-deep-600 flex items-center justify-center">
            <span className="text-xs text-deep-200 font-medium">A</span>
          </div>
          <div className="flex-1 min-w-0">
            <p className="text-sm text-deep-100 font-medium truncate">Admin</p>
            <p className="text-xs text-deep-400 truncate">admin@ai.chat</p>
          </div>
        </div>
      </div>
    </aside>
  )
}
