import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Drawer, Form, Input, InputNumber, Select, Popconfirm, Tag } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { fetchModels, createModel, updateModel, deleteModel } from '../../api/models'
import { fetchAPIKeys } from '../../api/apikeys'
import type { AIModel, APIKey } from '../../types'
import type { ColumnsType } from 'antd/es/table'

export default function ModelManagement() {
  const [data, setData] = useState<AIModel[]>([])
  const [apiKeys, setAPIKeys] = useState<APIKey[]>([])
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [editing, setEditing] = useState<AIModel | null>(null)
  const [form] = Form.useForm()

  const load = useCallback(async () => {
    try {
      const [modelsRes, keysRes] = await Promise.all([fetchModels(), fetchAPIKeys()])
      setData(modelsRes.data?.items || [])
      setAPIKeys(keysRes.data?.items || [])
    } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ model_type: 'chat', price_input: 0, price_output: 0 })
    setDrawerOpen(true)
  }

  const openEdit = (record: AIModel) => {
    setEditing(record)
    form.setFieldsValue(record)
    setDrawerOpen(true)
  }

  const handleSave = async () => {
    const values = await form.validateFields()
    if (editing) await updateModel(editing.id, values)
    else await createModel(values)
    setDrawerOpen(false)
    load()
  }

  const handleDelete = async (id: string) => {
    await deleteModel(id)
    load()
  }

  const columns: ColumnsType<AIModel> = [
    { title: '名称', dataIndex: 'display_name', key: 'display_name' },
    { title: '模型ID', dataIndex: 'name', key: 'name', ellipsis: true },
    {
      title: '提供商', dataIndex: 'provider', key: 'provider', width: 100,
      render: (v: string) => <Tag>{v}</Tag>,
    },
    {
      title: '类型', dataIndex: 'model_type', key: 'model_type', width: 80,
      render: (v: string) => <Tag color="cyan">{v}</Tag>,
    },
    {
      title: '关联 Key', key: 'api_key', width: 120, ellipsis: true,
      render: (_: unknown, r: AIModel) => r.edges?.api_key?.name || '-',
    },
    { title: '输入价格', dataIndex: 'price_input', key: 'price_input', width: 90 },
    { title: '输出价格', dataIndex: 'price_output', key: 'price_output', width: 90 },
    {
      title: '操作', key: 'actions', width: 140,
      render: (_: unknown, record: AIModel) => (
        <div className="flex gap-2">
          <Button type="link" size="small" onClick={() => openEdit(record)}>编辑</Button>
          <Popconfirm title="确定删除？" onConfirm={() => handleDelete(record.id)}>
            <Button type="link" size="small" danger>删除</Button>
          </Popconfirm>
        </div>
      ),
    },
  ]

  return (
    <div className="animate-fade-in">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-heading font-bold text-deep-100">模型管理</h1>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建模型</Button>
      </div>
      <Table columns={columns} dataSource={data} rowKey="id" pagination={{ pageSize: 20, showTotal: (t) => `共 ${t} 条` }} size="middle" />
      <Drawer title={editing ? '编辑模型' : '新建模型'} open={drawerOpen} onClose={() => setDrawerOpen(false)} size="large" destroyOnHidden>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="模型 ID" rules={[{ required: true, message: '如 deepseek-chat' }]}
            tooltip="API 调用时使用的模型标识符，如 deepseek-chat, deepseek-reasoner">
            <Input placeholder="deepseek-chat" />
          </Form.Item>
          <Form.Item name="display_name" label="显示名称" rules={[{ required: true, message: '请输入显示名称' }]}>
            <Input placeholder="DeepSeek V4 Chat" />
          </Form.Item>
          <Form.Item name="provider" label="提供商" rules={[{ required: true }]}>
            <Select options={[
              { label: 'DeepSeek', value: 'deepseek' },
              { label: 'OpenAI', value: 'openai' },
              { label: 'Anthropic', value: 'anthropic' },
            ]} />
          </Form.Item>
          <Form.Item name="model_type" label="模型类型" rules={[{ required: true }]}>
            <Select options={[
              { label: 'chat (对话)', value: 'chat' },
              { label: 'reasoner (推理)', value: 'reasoner' },
            ]} />
          </Form.Item>
          <Form.Item name="api_key_id" label="关联 API Key" rules={[{ required: true, message: '请选择 API Key' }]}
            tooltip="选择用于调用此模型的 API 密钥">
            <Select
              placeholder="选择 API Key"
              options={apiKeys.map(k => ({ label: `${k.name} (${k.provider})`, value: k.id }))}
            />
          </Form.Item>
          <Form.Item name="price_input" label="输入价格 ($/M tokens)">
            <InputNumber style={{ width: '100%' }} min={0} step={0.01} />
          </Form.Item>
          <Form.Item name="price_output" label="输出价格 ($/M tokens)">
            <InputNumber style={{ width: '100%' }} min={0} step={0.01} />
          </Form.Item>
          <Form.Item>
            <Button type="primary" onClick={handleSave} block>保存</Button>
          </Form.Item>
        </Form>
      </Drawer>
    </div>
  )
}
