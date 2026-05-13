import { useState, useRef, useEffect } from 'react'
import MessageList from './MessageList'
import MessageInput from './MessageInput'
import type { Message } from '../../types'

interface ChatBoxProps {
  messages: Message[]
  onSend: (content: string) => Promise<void>
}

export default function ChatBox({ messages, onSend }: ChatBoxProps) {
  const [sending, setSending] = useState(false)
  const bottomRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  const handleSend = async (content: string) => {
    setSending(true)
    try { await onSend(content) } finally { setSending(false) }
  }

  return (
    <div className="flex flex-col h-full">
      <MessageList messages={messages} loading={sending} />
      <div ref={bottomRef} />
      <div className="pt-4 border-t border-deep-700 mt-4">
        <MessageInput onSend={handleSend} disabled={sending} />
      </div>
    </div>
  )
}
