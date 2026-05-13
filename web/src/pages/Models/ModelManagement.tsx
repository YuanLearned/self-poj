import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Drawer, Form, Input, InputNumber, Popconfirm } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { fetchModels, createModel, updateModel, deleteModel } from '../../api/models'
import type { AIModel } from '../../types'
import type { ColumnsType } from 'antd/es/table'

export default function ModelManagement() {
  const [data, setData] = useState<AIModel[]>([])
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [editing, setEditing] = useState<AIModel | null>(null)
  const [form] = Form.useForm()

  const load = useCallback(async () => {
    try { setData((await fetchModels()).data?.items || []) } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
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
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '提供商', dataIndex: 'provider', key: 'provider' },
    { title: '输入价格', dataIndex: 'price_input', key: 'price_input' },
    { title: '输出价格', dataIndex: 'price_output', key: 'price_output' },
    {
      title: '操作', key: 'actions', width: 140,
      render: (_: unknown, record: AIModel) => (
        <div className="flex gap-2">
          <Button type="link" size="small" onClick={() => openEdit(record)}>编辑</Button>
          <Popconfirm title="确定删除此模型？" onConfirm={() => handleDelete(record.id)}>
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
      <Drawer title={editing ? '编辑模型' : '新建模型'} open={drawerOpen} onClose={() => setDrawerOpen(false)} width={480} destroyOnClose>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="模型名称" rules={[{ required: true, message: '请输入模型名称' }]}>
            <Input />
          </Form.Item>
          <Form.Item name="provider" label="提供商" rules={[{ required: true, message: '请输入提供商' }]}>
            <Input />
          </Form.Item>
          <Form.Item name="price_input" label="输入价格" rules={[{ required: true, message: '请输入输入价格' }]}>
            <InputNumber style={{ width: '100%' }} min={0} step={0.0001} />
          </Form.Item>
          <Form.Item name="price_output" label="输出价格" rules={[{ required: true, message: '请输入输出价格' }]}>
            <InputNumber style={{ width: '100%' }} min={0} step={0.0001} />
          </Form.Item>
          <Form.Item>
            <Button type="primary" onClick={handleSave} block>保存</Button>
          </Form.Item>
        </Form>
      </Drawer>
    </div>
  )
}
