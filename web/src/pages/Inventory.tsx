import { useEffect, useState } from 'react'
import {
  Tabs, Table, Button, Modal, Form, Input, InputNumber, Select, DatePicker, Tag, Space, message,
} from 'antd'
import dayjs from 'dayjs'
import { inventoryApi, recipeApi } from '../api'
import type { InventoryView, Material, AlertItem, ExpiryItem } from '../api'

export default function Inventory() {
  const [tab, setTab] = useState('list')
  const [list, setList] = useState<InventoryView[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [materials, setMaterials] = useState<Material[]>([])
  const [safety, setSafety] = useState<AlertItem[]>([])
  const [expiry, setExpiry] = useState<ExpiryItem[]>([])

  const [modal, setModal] = useState<'inbound' | 'outbound' | 'check' | null>(null)
  const [form] = Form.useForm()
  const [submitting, setSubmitting] = useState(false)

  const loadList = async () => {
    const res = await inventoryApi.list({ page, pageSize: 10, keyword })
    setList(res.list)
    setTotal(res.total)
  }
  const loadMaterials = async () => {
    const res = await recipeApi.listMaterials({ page: 1, pageSize: 200 })
    setMaterials(res.list)
  }
  const loadAlerts = async () => {
    setSafety(await inventoryApi.safetyAlert())
    setExpiry(await inventoryApi.expiryAlert(7))
  }

  useEffect(() => {
    loadList()
  }, [page, keyword])
  useEffect(() => {
    loadMaterials()
  }, [])
  useEffect(() => {
    if (tab === 'alerts') loadAlerts()
  }, [tab])

  const openModal = (type: 'inbound' | 'outbound' | 'check', materialId?: number) => {
    form.resetFields()
    if (materialId) form.setFieldsValue({ materialId })
    setModal(type)
  }

  const submit = async () => {
    const values = await form.validateFields()
    setSubmitting(true)
    try {
      const payload: any = { ...values }
      if (values.expiryDate) payload.expiryDate = values.expiryDate.format('YYYY-MM-DD')
      if (values.productionDate) payload.productionDate = values.productionDate.format('YYYY-MM-DD')
      if (modal === 'inbound') await inventoryApi.inbound(payload)
      if (modal === 'outbound') await inventoryApi.outbound(payload)
      if (modal === 'check') await inventoryApi.check(payload)
      message.success('操作成功')
      setModal(null)
      loadList()
    } catch (e: any) {
      message.error(e?.response?.data?.message || '操作失败')
    } finally {
      setSubmitting(false)
    }
  }

  const listCols = [
    { title: '编码', dataIndex: 'materialCode' },
    { title: '原料', dataIndex: 'materialName' },
    { title: '分类', dataIndex: 'category' },
    { title: '单位', dataIndex: 'unit' },
    {
      title: '当前库存',
      dataIndex: 'quantity',
      render: (v: number, r: InventoryView) => (
        <span style={{ color: r.lowStock ? '#cf1322' : undefined, fontWeight: r.lowStock ? 600 : 400 }}>
          {v} {r.unit}
        </span>
      ),
    },
    { title: '安全库存', dataIndex: 'safetyStock' },
    {
      title: '状态',
      render: (_: any, r: InventoryView) => (
        <Space>
          {r.lowStock && <Tag color="red">低于安全库存</Tag>}
          {r.expiringSoon && <Tag color="orange">临近过期</Tag>}
        </Space>
      ),
    },
    {
      title: '操作',
      render: (_: any, r: InventoryView) => (
        <Space>
          <Button size="small" onClick={() => openModal('inbound', r.materialId)}>入库</Button>
          <Button size="small" onClick={() => openModal('outbound', r.materialId)}>出库</Button>
          <Button size="small" onClick={() => openModal('check', r.materialId)}>盘点</Button>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Tabs activeKey={tab} onChange={setTab} items={[
        {
          key: 'list',
          label: '库存一览',
          children: (
            <div>
              <Space style={{ marginBottom: 12 }}>
                <Input.Search placeholder="搜索原料" onSearch={setKeyword} allowClear />
              </Space>
              <Table rowKey="materialId" dataSource={list} columns={listCols} pagination={{ total, current: page, onChange: setPage, pageSize: 10 }} />
            </div>
          ),
        },
        {
          key: 'alerts',
          label: '预警与提醒',
          children: (
            <div>
              <h4>安全库存预警</h4>
              <Table rowKey="materialId" size="small" pagination={false} dataSource={safety} columns={[
                { title: '原料', dataIndex: 'materialName' },
                { title: '当前', dataIndex: 'currentQty' },
                { title: '安全线', dataIndex: 'safetyStock' },
                { title: '缺口', dataIndex: 'gap', render: (v: number) => <Tag color="red">{v}</Tag> },
              ]} />
              <h4 style={{ marginTop: 16 }}>保质期提醒（7天内）</h4>
              <Table rowKey="batchNo" size="small" pagination={false} dataSource={expiry} columns={[
                { title: '批次', dataIndex: 'batchNo' },
                { title: '原料', dataIndex: 'materialName' },
                { title: '剩余', dataIndex: 'remaining' },
                { title: '过期日', dataIndex: 'expiryDate' },
                { title: '剩余天数', dataIndex: 'daysLeft', render: (v: number) => <Tag color={v < 0 ? 'red' : 'orange'}>{v} 天</Tag> },
              ]} />
            </div>
          ),
        },
      ]} />

      <Modal
        open={modal !== null}
        title={modal === 'inbound' ? '入库' : modal === 'outbound' ? '出库' : '盘点'}
        onCancel={() => setModal(null)}
        onOk={submit}
        confirmLoading={submitting}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="materialId" label="原料" rules={[{ required: true }]}>
            <Select
              showSearch
              optionFilterProp="label"
              options={materials.map((m) => ({ value: m.id, label: `${m.name}（${m.unit}）` }))}
            />
          </Form.Item>
          {modal !== 'check' && (
            <Form.Item name="quantity" label={modal === 'inbound' ? '入库数量' : '出库数量'} rules={[{ required: true }]}>
              <InputNumber min={0} style={{ width: '100%' }} />
            </Form.Item>
          )}
          {modal === 'check' && (
            <Form.Item name="actualQty" label="实盘数量" rules={[{ required: true }]}>
              <InputNumber min={0} style={{ width: '100%' }} />
            </Form.Item>
          )}
          {modal === 'inbound' && (
            <>
              <Form.Item name="unitCost" label="单位成本">
                <InputNumber min={0} style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="batchNo" label="批次号">
                <Input placeholder="可选，如 B20240101" />
              </Form.Item>
              <Form.Item name="expiryDate" label="过期日期">
                <DatePicker style={{ width: '100%' }} />
              </Form.Item>
            </>
          )}
          {modal === 'outbound' && (
            <Form.Item name="purpose" label="用途" initialValue="produce">
              <Select options={[
                { value: 'produce', label: '生产领用' },
                { value: 'loss', label: '报损' },
                { value: 'other', label: '其他' },
              ]} />
            </Form.Item>
          )}
          <Form.Item name="note" label="备注">
            <Input.TextArea rows={2} />
          </Form.Item>
        </Form>
        <p style={{ color: '#999', fontSize: 12 }}>
          提示：出库按「先到期先出(FIFO)」自动扣减批次，确保保质期追踪准确。
        </p>
      </Modal>
    </div>
  )
}
