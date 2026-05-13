import { useEffect, useState, useCallback } from 'react'
import { useNavigate } from 'react-router'
import DataTable from '../../components/DataTable/DataTable'
import { fetchConversations, deleteConversation } from '../../api/conversations'
import type { Conversation, PaginatedData } from '../../types'

export default function ConversationList() {
  const navigate = useNavigate()
  const [data, setData] = useState<PaginatedData<Conversation> | null>(null)

  const load = useCallback(async () => {
    try { setData((await fetchConversations()).data) } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const handleDelete = async (id: string) => {
    if (!confirm('确定删除此对话？')) return
    try { await deleteConversation(id); load() } catch { }
  }

  return (
    <div className="animate-fade-in">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-heading font-bold text-deep-100">AI 对话</h1>
        <button
          onClick={() => navigate('/conversations/new')}
          className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-sm font-medium rounded-lg transition-colors"
        >
          新建对话
        </button>
      </div>
      <DataTable
        columns={[
          { key: 'title', header: '标题', width: '30%' },
          { key: 'user_id', header: '用户' },
          { key: 'message_count', header: '消息数' },
          { key: 'total_cost', header: '总费用' },
          { key: 'status', header: '状态' },
          {
            key: 'actions', header: '操作', width: '120px',
            render: (item) => (
              <div className="flex items-center gap-2">
                <button onClick={(e) => { e.stopPropagation(); navigate(`/conversations/${item.id}`) }} className="text-xs text-indigo-400 hover:text-indigo-300 transition-colors">查看</button>
                <button onClick={(e) => { e.stopPropagation(); handleDelete(item.id as string) }} className="text-xs text-rose-400 hover:text-rose-300 transition-colors">删除</button>
              </div>
            ),
          },
        ]}
        data={data?.items || []}
        keyExtractor={(item) => item.id}
        onRowClick={(item) => navigate(`/conversations/${item.id}`)}
        searchable
        searchKeys={['title', 'user_id']}
      />
    </div>
  )
}
