import type { Message } from '../../types'

interface MessageListProps {
  messages: Message[]
  loading?: boolean
}

export default function MessageList({ messages, loading }: MessageListProps) {
  return (
    <div className="flex-1 overflow-y-auto space-y-4 px-1">
      {messages.length === 0 && !loading && (
        <div className="flex items-center justify-center h-full text-deep-400 text-sm">
          发送一条消息开始对话
        </div>
      )}
      {messages.map((msg) => (
        <div key={msg.id} className={`flex ${msg.role === 'user' ? 'justify-end' : 'justify-start'} animate-slide-up`}>
          <div className={`max-w-[80%] rounded-xl px-4 py-3 ${
            msg.role === 'user'
              ? 'bg-indigo-600/20 border border-indigo-500/20 text-deep-100'
              : 'bg-deep-800 border border-deep-700 text-deep-200'
          }`}>
            <div className="text-xs text-deep-400 mb-1 font-medium uppercase tracking-wider">
              {msg.role === 'user' ? '你' : 'AI'}
            </div>
            <div className="text-sm leading-relaxed whitespace-pre-wrap">{msg.content}</div>
          </div>
        </div>
      ))}
      {loading && (
        <div className="flex justify-start animate-slide-up">
          <div className="bg-deep-800 border border-deep-700 rounded-xl px-4 py-3">
            <div className="flex gap-1.5">
              <span className="w-2 h-2 rounded-full bg-deep-400 animate-pulse" style={{ animationDelay: '0ms' }} />
              <span className="w-2 h-2 rounded-full bg-deep-400 animate-pulse" style={{ animationDelay: '150ms' }} />
              <span className="w-2 h-2 rounded-full bg-deep-400 animate-pulse" style={{ animationDelay: '300ms' }} />
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
