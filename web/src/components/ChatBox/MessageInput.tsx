import { Send } from 'lucide-react'
import { useState } from 'react'

interface MessageInputProps {
  onSend: (content: string) => void
  disabled?: boolean
}

export default function MessageInput({ onSend, disabled }: MessageInputProps) {
  const [text, setText] = useState('')

  const handleSend = () => {
    const trimmed = text.trim()
    if (!trimmed) return
    onSend(trimmed)
    setText('')
  }

  return (
    <div className="flex gap-2">
      <input
        value={text}
        onChange={(e) => setText(e.target.value)}
        onKeyDown={(e) => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); handleSend() } }}
        placeholder="输入消息..."
        disabled={disabled}
        className="flex-1 px-4 py-2.5 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 placeholder-deep-400 focus:outline-none focus:border-indigo-500/50 focus:ring-1 focus:ring-indigo-500/20 transition-colors disabled:opacity-50"
      />
      <button
        onClick={handleSend}
        disabled={disabled || !text.trim()}
        className="px-4 py-2.5 bg-indigo-600 hover:bg-indigo-500 disabled:bg-deep-600 disabled:cursor-not-allowed text-white rounded-lg transition-colors"
      >
        <Send size={16} />
      </button>
    </div>
  )
}
