import { useEffect, useState } from 'react'
import { Table, Button, Modal, Form, Input, InputNumber, Select, DatePicker, Space, message, Tag } from 'antd'
import dayjs from 'dayjs'
import { productionApi, recipeApi } from '../api'
import type { ProductionPlan, Product, Recipe } from '../api'

const statusMap: Record<string, { color: string; label: string }> = {
  planned: { color: 'default', label: '计划中' },
  producing: { color: 'processing', label: '生产中' },
  done: { color: 'success', label: '已完成' },
  cancelled: { color: 'error', label: '已取消' },
}

export default function Production() {
  const [list, setList] = useState<ProductionPlan[]>([])
  const [page, setPage] = useState(1)
  const [products, setProducts] = useState<Product[]>([])
  const [recipes, setRecipes] = useState<Recipe[]>([])
  const [modalOpen, setModalOpen] = useState(false)
  const [form] = Form.useForm()
  const [saving, setSaving] = useState(false)

  const load = async () => {
    const res = await productionApi.list({ page, pageSize: 10 })
    setList(res.list)
  }
  useEffect(() => { load() }, [page])
  useEffect(() => {
    recipeApi.listProducts({ page: 1, pageSize: 200 }).then((r) => setProducts(r.list))
    recipeApi.listRecipes({ page: 1, pageSize: 200 }).then((r) => setRecipes(r.list))
  }, [])

  const openCreate = () => { form.resetFields(); setModalOpen(true) }
  const save = async () => {
    const values = await form.validateFields()
    const payload = { ...values, planDate: values.planDate.format('YYYY-MM-DD') }
    setSaving(true)
    try {
      await productionApi.create(payload)
      message.success('已创建计划')
      setModalOpen(false)
      load()
    } catch (e: any) {
      message.error(e?.response?.data?.message || '创建失败')
    } finally { setSaving(false) }
  }
  const changeStatus = async (id: number, status: string) => {
    await productionApi.updateStatus(id, status)
    message.success('状态已更新')
    load()
  }

  const cols = [
    { title: '计划ID', dataIndex: 'id' },
    { title: '成品ID', dataIndex: 'productId' },
    { title: '配方ID', dataIndex: 'recipeId' },
    { title: '计划数量', dataIndex: 'planQty' },
    { title: '计划日期', dataIndex: 'planDate' },
    {
      title: '状态',
      dataIndex: 'status',
      render: (s: string) => <Tag color={statusMap[s]?.color}>{statusMap[s]?.label ?? s}</Tag>,
    },
    {
      title: '操作',
      render: (_: any, r: ProductionPlan) => (
        <Space>
          {r.status === 'planned' && <Button size="small" onClick={() => changeStatus(r.id, 'producing')}>开始生产</Button>}
          {r.status === 'producing' && <Button size="small" type="primary" onClick={() => changeStatus(r.id, 'done')}>完成</Button>}
          {r.status !== 'cancelled' && r.status !== 'done' && <Button size="small" danger onClick={() => changeStatus(r.id, 'cancelled')}>取消</Button>}
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Space style={{ marginBottom: 12 }}>
        <Button type="primary" onClick={openCreate}>新建生产计划</Button>
      </Space>
      <Table rowKey="id" dataSource={list} columns={cols} pagination={{ total: list.length, current: page, onChange: setPage, pageSize: 10 }} />

      <Modal open={modalOpen} title="新建生产计划" onCancel={() => setModalOpen(false)} onOk={save} confirmLoading={saving}>
        <Form form={form} layout="vertical">
          <Form.Item name="productId" label="成品" rules={[{ required: true }]}>
            <Select options={products.map((p) => ({ value: p.id, label: p.name }))} />
          </Form.Item>
          <Form.Item name="recipeId" label="配方" rules={[{ required: true }]}>
            <Select options={recipes.map((r) => ({ value: r.id, label: r.name }))} />
          </Form.Item>
          <Space>
            <Form.Item name="planQty" label="计划数量" rules={[{ required: true }]}><InputNumber min={0} /></Form.Item>
            <Form.Item name="planDate" label="计划日期" rules={[{ required: true }]}><DatePicker /></Form.Item>
          </Space>
        </Form>
      </Modal>
    </div>
  )
}
