import { useEffect, useCallback, useState } from 'react'
import { Table, Button, Tag } from 'antd'
import { useNavigate } from 'react-router'
import { fetchConversations, deleteConversation } from '../../api/conversations'
import type { Conversation } from '../../types'
import type { ColumnsType } from 'antd/es/table'

export default function ConversationList() {
  const navigate = useNavigate()
  const [data, setData] = useState<Conversation[]>([])

  const load = useCallback(async () => {
    try { setData((await fetchConversations()).data || []) } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const handleDelete = async (id: string) => {
    await deleteConversation(id)
    load()
  }

  const columns: ColumnsType<Conversation> = [
    { title: '标题', dataIndex: 'title', key: 'title' },
    {
      title: '状态', dataIndex: 'status', key: 'status', width: 100,
      render: (v: string) => <Tag color={v === 'active' ? 'green' : 'default'}>{v}</Tag>,
    },
    {
      title: '创建时间', dataIndex: 'created_at', key: 'created_at', width: 180,
      render: (v: string) => new Date(v).toLocaleString('zh-CN'),
    },
    {
      title: '操作', key: 'actions', width: 160,
      render: (_: unknown, record: Conversation) => (
        <div className="flex gap-2">
          <Button type="link" size="small" onClick={() => navigate(`/conversations/${record.id}`)}>查看</Button>
          <Button type="link" size="small" danger onClick={() => handleDelete(record.id)}>删除</Button>
        </div>
      ),
    },
  ]

  return (
    <div className="animate-fade-in">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-heading font-bold text-deep-100">对话管理</h1>
        <Button type="primary" onClick={() => navigate('/conversations/new')}>新建对话</Button>
      </div>
      <Table
        columns={columns}
        dataSource={data}
        rowKey="id"
        pagination={{ pageSize: 20, showTotal: (t) => `共 ${t} 条` }}
        size="middle"
      />
    </div>
  )
}
