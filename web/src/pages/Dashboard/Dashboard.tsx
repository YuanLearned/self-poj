import { useEffect, useState } from 'react'
import { MessageSquare, Cpu, Key, Users } from 'lucide-react'
import StatCard from '../../components/StatCard/StatCard'
import { fetchHealth } from '../../api/health'
import type { HealthStatus } from '../../types'

export default function Dashboard() {
  const [health, setHealth] = useState<HealthStatus | null>(null)

  useEffect(() => {
    fetchHealth().then((res) => setHealth(res.data)).catch(() => {})
  }, [])

  return (
    <div className="animate-fade-in">
      <h1 className="text-2xl font-heading font-bold text-deep-100 mb-6">控制台</h1>
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-8">
        <StatCard icon={<MessageSquare size={20} />} label="活跃对话" value="12" trend="+22%" trendUp />
        <StatCard icon={<Cpu size={20} />} label="模型数" value="8" />
        <StatCard icon={<Key size={20} />} label="API 密钥" value="5" />
        <StatCard icon={<Users size={20} />} label="用户数" value="24" trend="+15%" trendUp />
      </div>
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-deep-800/50 border border-deep-700 rounded-xl p-6">
          <h2 className="text-lg font-heading font-semibold text-deep-100 mb-4">系统状态</h2>
          <div className="space-y-3">
            <div className="flex items-center justify-between py-2 border-b border-deep-700/50">
              <span className="text-sm text-deep-300">服务状态</span>
              <span className="flex items-center gap-1.5 text-sm text-emerald-400">
                <span className="w-2 h-2 rounded-full bg-emerald-400" />
                {health?.status || 'healthy'}
              </span>
            </div>
            <div className="flex items-center justify-between py-2 border-b border-deep-700/50">
              <span className="text-sm text-deep-300">运行时间</span>
              <span className="text-sm text-deep-200">{health?.uptime || '-'}</span>
            </div>
            <div className="flex items-center justify-between py-2">
              <span className="text-sm text-deep-300">版本</span>
              <span className="text-sm text-deep-200">{health?.version || '-'}</span>
            </div>
          </div>
        </div>
        <div className="bg-deep-800/50 border border-deep-700 rounded-xl p-6">
          <h2 className="text-lg font-heading font-semibold text-deep-100 mb-4">最近活动</h2>
          <div className="space-y-4">
            {[
              { time: '2 分钟前', text: '用户 Admin 创建了新对话', type: 'conversation' },
              { time: '15 分钟前', text: '模型 GPT-4o 配置已更新', type: 'model' },
              { time: '1 小时前', text: '新增 API 密钥 (Azure)', type: 'apikey' },
              { time: '2 小时前', text: '新用户 John 已注册', type: 'user' },
            ].map((activity, i) => (
              <div key={i} className="flex items-start gap-3">
                <div className="w-2 h-2 mt-1.5 rounded-full bg-indigo-500 flex-shrink-0" />
                <div className="flex-1 min-w-0">
                  <p className="text-sm text-deep-200">{activity.text}</p>
                  <p className="text-xs text-deep-400 mt-0.5">{activity.time}</p>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}
