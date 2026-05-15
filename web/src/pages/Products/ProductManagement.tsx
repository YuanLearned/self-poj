import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Drawer, Form, Input, InputNumber, Popconfirm } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { fetchProducts, createProduct, updateProduct, deleteProduct } from '../../api/products'
import type { Product } from '../../types'
import type { ColumnsType } from 'antd/es/table'

export default function ProductManagement() {
  const [data, setData] = useState<Product[]>([])
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [editing, setEditing] = useState<Product | null>(null)
  const [form] = Form.useForm()

  const load = useCallback(async () => {
    try { setData((await fetchProducts()).data?.items || []) } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    setDrawerOpen(true)
  }

  const openEdit = (record: Product) => {
    setEditing(record)
    form.setFieldsValue(record)
    setDrawerOpen(true)
  }

  const handleSave = async () => {
    const values = await form.validateFields()
    if (editing) await updateProduct(editing.id, values)
    else await createProduct(values)
    setDrawerOpen(false)
    load()
  }

  const handleDelete = async (id: string) => {
    await deleteProduct(id)
    load()
  }

  const columns: ColumnsType<Product> = [
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '描述', dataIndex: 'description', key: 'description', ellipsis: true },
    { title: '价格', dataIndex: 'price', key: 'price' },
    {
      title: '操作', key: 'actions', width: 140,
      render: (_: unknown, record: Product) => (
        <div className="flex gap-2">
          <Button type="link" size="small" onClick={() => openEdit(record)}>编辑</Button>
          <Popconfirm title="确定删除此产品？" onConfirm={() => handleDelete(record.id)}>
            <Button type="link" size="small" danger>删除</Button>
          </Popconfirm>
        </div>
      ),
    },
  ]

  return (
    <div className="animate-fade-in">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-heading font-bold text-deep-100">产品管理</h1>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建产品</Button>
      </div>
      <Table columns={columns} dataSource={data} rowKey="id" pagination={{ pageSize: 20, showTotal: (t) => `共 ${t} 条` }} size="middle" />
      <Drawer title={editing ? '编辑产品' : '新建产品'} open={drawerOpen} onClose={() => setDrawerOpen(false)} size="large" destroyOnHidden>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="名称" rules={[{ required: true, message: '请输入名称' }]}>
            <Input />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={3} />
          </Form.Item>
          <Form.Item name="price" label="价格" rules={[{ required: true, message: '请输入价格' }]}>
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
