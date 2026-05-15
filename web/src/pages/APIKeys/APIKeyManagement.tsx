import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Drawer, Form, Input, Select, Popconfirm, Tag, Switch } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { fetchAPIKeys, createAPIKey, updateAPIKey, deleteAPIKey } from '../../api/apikeys'
import type { APIKey } from '../../types'
import type { ColumnsType } from 'antd/es/table'

const PROVIDERS = [
  { label: 'DeepSeek', value: 'deepseek' },
  { label: 'OpenAI', value: 'openai' },
  { label: 'Anthropic', value: 'anthropic' },
]

export default function APIKeyManagement() {
  const [data, setData] = useState<APIKey[]>([])
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [editing, setEditing] = useState<APIKey | null>(null)
  const [form] = Form.useForm()

  const load = useCallback(async () => {
    try { setData((await fetchAPIKeys()).data?.items || []) } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ enabled: true })
    setDrawerOpen(true)
  }

  const openEdit = (record: APIKey) => {
    setEditing(record)
    form.setFieldsValue(record)
    setDrawerOpen(true)
  }

  const handleSave = async () => {
    const values = await form.validateFields()
    if (editing) await updateAPIKey(editing.id, values)
    else await createAPIKey(values)
    setDrawerOpen(false)
    load()
  }

  const handleDelete = async (id: string) => {
    await deleteAPIKey(id)
    load()
  }

  const columns: ColumnsType<APIKey> = [
    { title: '名称', dataIndex: 'name', key: 'name' },
    {
      title: '提供商', dataIndex: 'provider', key: 'provider', width: 100,
      render: (v: string) => <Tag>{v}</Tag>,
    },
    {
      title: '密钥', dataIndex: 'api_key', key: 'api_key',
      render: (v: string) => <code>{v ? `••••${v.slice(-4)}` : '****'}</code>,
    },
    {
      title: '状态', dataIndex: 'enabled', key: 'enabled', width: 70,
      render: (v: boolean) => <Tag color={v ? 'green' : 'red'}>{v ? '启用' : '禁用'}</Tag>,
    },
    { title: 'Base URL', dataIndex: 'base_url', key: 'base_url', ellipsis: true },
    {
      title: '操作', key: 'actions', width: 140,
      render: (_: unknown, record: APIKey) => (
        <div className="flex gap-2">
          <Button type="link" size="small" onClick={() => openEdit(record)}>编辑</Button>
          <Popconfirm title="确定删除此密钥？" onConfirm={() => handleDelete(record.id)}>
            <Button type="link" size="small" danger>删除</Button>
          </Popconfirm>
        </div>
      ),
    },
  ]

  return (
    <div className="animate-fade-in">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-heading font-bold text-deep-100">API 密钥管理</h1>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建密钥</Button>
      </div>
      <Table columns={columns} dataSource={data} rowKey="id" pagination={{ pageSize: 20, showTotal: (t) => `共 ${t} 条` }} size="middle" />
      <Drawer title={editing ? '编辑密钥' : '新建密钥'} open={drawerOpen} onClose={() => setDrawerOpen(false)} size="large" destroyOnHidden>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="名称" rules={[{ required: true }]}>
            <Input placeholder="My DeepSeek Key" />
          </Form.Item>
          <Form.Item name="provider" label="提供商" rules={[{ required: true }]}>
            <Select options={PROVIDERS} />
          </Form.Item>
          <Form.Item name="api_key" label="API 密钥" rules={[{ required: true }]}>
            <Input.Password placeholder="sk-..." />
          </Form.Item>
          <Form.Item name="base_url" label="Base URL">
            <Input placeholder="https://api.deepseek.com" />
          </Form.Item>
          <Form.Item name="enabled" label="启用" valuePropName="checked">
            <Switch />
          </Form.Item>
          <Form.Item>
            <Button type="primary" onClick={handleSave} block>保存</Button>
          </Form.Item>
        </Form>
      </Drawer>
    </div>
  )
}
