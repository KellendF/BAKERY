import { useEffect, useState } from 'react'
import { Table, Button, Modal, Form, Input, InputNumber, Space, message } from 'antd'
import { recipeApi } from '../api'
import type { Product } from '../api'

export default function Products() {
  const [list, setList] = useState<Product[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Product | null>(null)
  const [form] = Form.useForm()
  const [saving, setSaving] = useState(false)

  const load = async () => {
    const res = await recipeApi.listProducts({ page, pageSize: 10, keyword })
    setList(res.list)
    setTotal(res.total)
  }
  useEffect(() => { load() }, [page, keyword])

  const openCreate = () => { setEditing(null); form.resetFields(); setModalOpen(true) }
  const openEdit = (p: Product) => { setEditing(p); form.setFieldsValue(p); setModalOpen(true) }
  const save = async () => {
    const values = await form.validateFields()
    setSaving(true)
    try {
      if (editing) await recipeApi.updateProduct(editing.id, values)
      else await recipeApi.createProduct(values)
      message.success('已保存')
      setModalOpen(false)
      load()
    } catch (e: any) {
      message.error(e?.response?.data?.message || '保存失败')
    } finally { setSaving(false) }
  }

  const cols = [
    { title: '编码', dataIndex: 'code' },
    { title: '名称', dataIndex: 'name' },
    { title: '分类', dataIndex: 'category' },
    { title: '售价', dataIndex: 'price' },
    { title: '操作', render: (_: any, r: Product) => <Button size="small" onClick={() => openEdit(r)}>编辑</Button> },
  ]

  return (
    <div>
      <Space style={{ marginBottom: 12 }}>
        <Input.Search placeholder="搜索成品" onSearch={setKeyword} allowClear />
        <Button type="primary" onClick={openCreate}>新增成品</Button>
      </Space>
      <Table rowKey="id" dataSource={list} columns={cols} pagination={{ total, current: page, onChange: setPage, pageSize: 10 }} />

      <Modal open={modalOpen} title={editing ? '编辑成品' : '新增成品'} onCancel={() => setModalOpen(false)} onOk={save} confirmLoading={saving}>
        <Form form={form} layout="vertical">
          <Form.Item name="code" label="编码" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="category" label="分类"><Input /></Form.Item>
          <Form.Item name="price" label="售价"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
