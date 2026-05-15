import { useEffect, useState, useCallback } from 'react'
import { useParams } from 'react-router'
import { Tag } from 'antd'
import ChatBox from '../../components/ChatBox/ChatBox'
import { fetchMessages, sendMessage, fetchConversation } from '../../api/conversations'
import type { Conversation, Message } from '../../types'

export default function ConversationChat() {
  const { id } = useParams<{ id: string }>()
  const [conv, setConv] = useState<Conversation | null>(null)
  const [messages, setMessages] = useState<Message[]>([])
  const [loading, setLoading] = useState(false)

  const load = useCallback(async () => {
    if (!id) return
    try {
      const [convRes, msgRes] = await Promise.all([fetchConversation(id), fetchMessages(id)])
      setConv(convRes.data)
      setMessages(msgRes.data || [])
    } catch { }
  }, [id])

  useEffect(() => { load() }, [load])

  const handleSend = async (content: string) => {
    if (!id || loading) return
    setLoading(true)
    try {
      const res = await sendMessage(id, { content })
      setMessages((prev) => [...prev, res.data.user_message, res.data.assistant_message])
    } catch { }
    setLoading(false)
  }

  const model = conv?.edges?.model

  return (
    <div className="h-[calc(100vh-8rem)] flex flex-col animate-fade-in">
      <div className="mb-4 flex items-center gap-3">
        <h1 className="text-xl font-heading font-bold text-deep-100">{conv?.title || '对话'}</h1>
        {model && (
          <Tag color="blue">{model.display_name} ({model.provider})</Tag>
        )}
        {conv?.system_prompt && (
          <p className="text-xs text-deep-400 ml-auto">System: {conv.system_prompt}</p>
        )}
      </div>
      <ChatBox messages={messages} onSend={handleSend} loading={loading} />
    </div>
  )
}
