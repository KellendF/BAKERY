import { useEffect, useState } from 'react'
import { Table, Button, Modal, Form, Input, InputNumber, Space, message } from 'antd'
import { recipeApi } from '../api'
import type { Material } from '../api'

export default function Materials() {
  const [list, setList] = useState<Material[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Material | null>(null)
  const [form] = Form.useForm()
  const [saving, setSaving] = useState(false)

  const load = async () => {
    const res = await recipeApi.listMaterials({ page, pageSize: 10, keyword })
    setList(res.list)
    setTotal(res.total)
  }
  useEffect(() => { load() }, [page, keyword])

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    setModalOpen(true)
  }
  const openEdit = (m: Material) => {
    setEditing(m)
    form.setFieldsValue(m)
    setModalOpen(true)
  }
  const save = async () => {
    const values = await form.validateFields()
    setSaving(true)
    try {
      if (editing) await recipeApi.updateMaterial(editing.id, values)
      else await recipeApi.createMaterial(values)
      message.success('已保存')
      setModalOpen(false)
      load()
    } catch (e: any) {
      message.error(e?.response?.data?.message || '保存失败')
    } finally {
      setSaving(false)
    }
  }

  const cols = [
    { title: '编码', dataIndex: 'code' },
    { title: '名称', dataIndex: 'name' },
    { title: '分类', dataIndex: 'category' },
    { title: '单位', dataIndex: 'unit' },
    { title: '单位成本', dataIndex: 'costPrice' },
    { title: '安全库存', dataIndex: 'safetyStock' },
    { title: '保质期(天)', dataIndex: 'shelfLifeDays' },
    { title: '供应商', dataIndex: 'supplier' },
    {
      title: '操作',
      render: (_: any, r: Material) => <Button size="small" onClick={() => openEdit(r)}>编辑</Button>,
    },
  ]

  return (
    <div>
      <Space style={{ marginBottom: 12 }}>
        <Input.Search placeholder="搜索原料" onSearch={setKeyword} allowClear />
        <Button type="primary" onClick={openCreate}>新增原料</Button>
      </Space>
      <Table rowKey="id" dataSource={list} columns={cols} pagination={{ total, current: page, onChange: setPage, pageSize: 10 }} />

      <Modal open={modalOpen} title={editing ? '编辑原料' : '新增原料'} onCancel={() => setModalOpen(false)} onOk={save} confirmLoading={saving}>
        <Form form={form} layout="vertical">
          <Form.Item name="code" label="编码" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="category" label="分类"><Input /></Form.Item>
          <Form.Item name="unit" label="单位"><Input placeholder="kg / g / 个 / 袋" /></Form.Item>
          <Form.Item name="costPrice" label="单位成本"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="safetyStock" label="安全库存"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="shelfLifeDays" label="保质期(天)"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="supplier" label="供应商"><Input /></Form.Item>
          <Form.Item name="spec" label="规格"><Input /></Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
