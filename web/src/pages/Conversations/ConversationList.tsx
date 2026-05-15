import { useEffect, useCallback, useState } from 'react'
import { Table, Button, Tag, Modal, Form, Input, Select } from 'antd'
import { useNavigate } from 'react-router'
import { PlusOutlined } from '@ant-design/icons'
import { fetchConversations, createConversation, deleteConversation } from '../../api/conversations'
import { fetchModels } from '../../api/models'
import type { Conversation, AIModel } from '../../types'
import type { ColumnsType } from 'antd/es/table'

export default function ConversationList() {
  const navigate = useNavigate()
  const [data, setData] = useState<Conversation[]>([])
  const [models, setModels] = useState<AIModel[]>([])
  const [modalOpen, setModalOpen] = useState(false)
  const [form] = Form.useForm()

  const load = useCallback(async () => {
    try {
      setData((await fetchConversations()).data?.items || [])
      setModels((await fetchModels()).data?.items || [])
    } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const handleCreate = async () => {
    const values = await form.validateFields()
    await createConversation(values)
    setModalOpen(false)
    form.resetFields()
    load()
  }

  const handleDelete = async (id: string) => {
    await deleteConversation(id)
    load()
  }

  const columns: ColumnsType<Conversation> = [
    { title: '标题', dataIndex: 'title', key: 'title' },
    {
      title: '模型', key: 'model', width: 160,
      render: (_: unknown, r: Conversation) => r.edges?.model?.display_name || '-',
    },
    {
      title: '消息数', dataIndex: 'message_count', key: 'message_count', width: 80,
    },
    {
      title: '状态', dataIndex: 'status', key: 'status', width: 80,
      render: (v: string) => <Tag color={v === 'active' ? 'green' : 'default'}>{v}</Tag>,
    },
    {
      title: '更新时间', dataIndex: 'updated_at', key: 'updated_at', width: 170,
      render: (v: string) => new Date(v).toLocaleString('zh-CN'),
    },
    {
      title: '操作', key: 'actions', width: 160,
      render: (_: unknown, record: Conversation) => (
        <div className="flex gap-2">
          <Button type="link" size="small" onClick={() => navigate(`/conversations/${record.id}`)}>进入</Button>
          <Button type="link" size="small" danger onClick={() => handleDelete(record.id)}>删除</Button>
        </div>
      ),
    },
  ]

  return (
    <div className="animate-fade-in">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-heading font-bold text-deep-100">对话管理</h1>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => { form.resetFields(); setModalOpen(true) }}>
          新建对话
        </Button>
      </div>
      <Table columns={columns} dataSource={data} rowKey="id" pagination={{ pageSize: 20, showTotal: (t) => `共 ${t} 条` }} size="middle" />

      <Modal title="新建对话" open={modalOpen} onOk={handleCreate} onCancel={() => setModalOpen(false)} destroyOnHidden>
        <Form form={form} layout="vertical">
          <Form.Item name="title" label="对话标题" rules={[{ required: true }]}>
            <Input placeholder="输入对话标题" />
          </Form.Item>
          <Form.Item name="user_id" label="用户ID" rules={[{ required: true }]}>
            <Input placeholder="demo-user" />
          </Form.Item>
          <Form.Item name="model_id" label="选择模型" rules={[{ required: true, message: '请选择模型' }]}>
            <Select
              placeholder="选择 AI 模型"
              options={models.map(m => ({ label: `${m.display_name} (${m.provider})`, value: m.id }))}
            />
          </Form.Item>
          <Form.Item name="system_prompt" label="System Prompt">
            <Input.TextArea rows={3} placeholder="可选：设置系统提示词" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
