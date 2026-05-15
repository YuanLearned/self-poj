import { useEffect, useState, useCallback } from 'react'
import { Table, Button, Modal, Form, Input, InputNumber, Popconfirm } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { fetchUsers, createUser, updateUser, deleteUser } from '../../api/users'
import type { User } from '../../types'
import type { ColumnsType } from 'antd/es/table'

export default function UserManagement() {
  const [data, setData] = useState<User[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(100)
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<User | null>(null)
  const [form] = Form.useForm()

  const load = useCallback(async (p = 1, size?: number) => {
    setPage(p)
    const ps = size ?? pageSize
    try {
      const res = await fetchUsers(p, ps)
      setData(res.data?.items || [])
      setTotal(res.data?.total || 0)
    } catch { }
  }, [pageSize])

  const handleSizeChange = (_current: number, size: number) => {
    setPageSize(size)
    setPage(1)
    load(1, size)
  }

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    setModalOpen(true)
  }

  const openEdit = (record: User) => {
    setEditing(record)
    form.setFieldsValue(record)
    setModalOpen(true)
  }

  const handleSave = async () => {
    const values = await form.validateFields()
    if (editing) await updateUser(editing.id, values)
    else await createUser(values)
    setModalOpen(false)
    load()
  }

  const handleDelete = async (id: string) => {
    await deleteUser(id)
    load()
  }

  const columns: ColumnsType<User> = [
    { title: '名称', dataIndex: 'name', key: 'name', width: 160 },
    { title: '邮箱', dataIndex: 'email', key: 'email', width: 240 },
    { title: '年龄', dataIndex: 'age', key: 'age', width: 80 },
    {
      title: '创建时间', dataIndex: 'created_at', key: 'created_at', width: 120,
      render: (v: string) => new Date(v).toLocaleDateString('zh-CN'),
    },
    {
      title: '操作', key: 'actions', width: 140,
      render: (_: unknown, record: User) => (
        <div className="flex gap-2">
          <Button type="link" size="small" onClick={() => openEdit(record)}>编辑</Button>
          <Popconfirm title="确定删除此用户？" onConfirm={() => handleDelete(record.id)}>
            <Button type="link" size="small" danger>删除</Button>
          </Popconfirm>
        </div>
      ),
    },
  ]

  return (
    <div className="animate-fade-in">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-heading font-bold text-deep-100">用户管理</h1>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建用户</Button>
      </div>
      <Table virtual columns={columns} dataSource={data} rowKey="id" scroll={{ y: 'calc(100vh - 280px)' }} pagination={{ current: page, pageSize, total, showSizeChanger: true, pageSizeOptions: [20, 50, 100, 200], showTotal: (t) => `共 ${t} 条`, onChange: (p) => load(p), onShowSizeChange: handleSizeChange, showLessItems: true }} size="middle" />
      <Modal title={editing ? '编辑用户' : '新建用户'} open={modalOpen} onCancel={() => setModalOpen(false)} onOk={handleSave} destroyOnHidden>
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="name" label="名称" rules={[{ required: true, message: '请输入名称' }]}>
            <Input />
          </Form.Item>
          <Form.Item name="email" label="邮箱" rules={[{ required: true, type: 'email', message: '请输入有效邮箱' }]}>
            <Input />
          </Form.Item>
          <Form.Item name="age" label="年龄">
            <InputNumber min={0} max={150} style={{ width: '100%' }} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
