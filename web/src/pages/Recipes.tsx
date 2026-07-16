import { useEffect, useState } from 'react'
import { Table, Button, Modal, Form, Input, InputNumber, Select, Space, message, Descriptions, Tag } from 'antd'
import { recipeApi } from '../api'
import type { Recipe, RecipeCost, Material, Product } from '../api'

export default function Recipes() {
  const [list, setList] = useState<Recipe[]>([])
  const [page, setPage] = useState(1)
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Recipe | null>(null)
  const [materials, setMaterials] = useState<Material[]>([])
  const [products, setProducts] = useState<Product[]>([])
  const [form] = Form.useForm()
  const [saving, setSaving] = useState(false)

  const [cost, setCost] = useState<RecipeCost | null>(null)

  const load = async () => {
    const res = await recipeApi.listRecipes({ page, pageSize: 10 })
    setList(res.list)
  }
  const loadRefs = async () => {
    setMaterials((await recipeApi.listMaterials({ page: 1, pageSize: 200 })).list)
    setProducts((await recipeApi.listProducts({ page: 1, pageSize: 200 })).list)
  }
  useEffect(() => { load() }, [page])
  useEffect(() => { loadRefs() }, [])

  const openCreate = () => { setEditing(null); form.resetFields(); form.setFieldsValue({ items: [] }); setModalOpen(true) }
  const openEdit = async (r: Recipe) => {
    setEditing(r)
    const items = await recipeApi.recipeItems(r.id)
    form.setFieldsValue({ ...r, items: items.map((i) => ({ materialId: i.materialId, quantity: i.quantity })) })
    setModalOpen(true)
  }
  const save = async () => {
    const values = await form.validateFields()
    setSaving(true)
    try {
      if (editing) await recipeApi.updateRecipe(editing.id, values)
      else await recipeApi.createRecipe(values)
      message.success('已保存')
      setModalOpen(false)
      load()
    } catch (e: any) {
      message.error(e?.response?.data?.message || '保存失败')
    } finally { setSaving(false) }
  }
  const showCost = async (id: number) => {
    setCost(await recipeApi.recipeCost(id))
  }

  const cols = [
    { title: '名称', dataIndex: 'name' },
    { title: '成品ID', dataIndex: 'productId' },
    { title: '产量', dataIndex: 'yield' },
    { title: '单位', dataIndex: 'unit' },
    {
      title: '操作',
      render: (_: any, r: Recipe) => (
        <Space>
          <Button size="small" onClick={() => openEdit(r)}>编辑</Button>
          <Button size="small" type="link" onClick={() => showCost(r.id)}>成本核算</Button>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Space style={{ marginBottom: 12 }}>
        <Button type="primary" onClick={openCreate}>新增配方</Button>
      </Space>
      <Table rowKey="id" dataSource={list} columns={cols} pagination={{ total: list.length, current: page, onChange: setPage, pageSize: 10 }} />

      <Modal open={modalOpen} title={editing ? '编辑配方' : '新增配方'} onCancel={() => setModalOpen(false)} onOk={save} confirmLoading={saving} width={640}>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="配方名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="productId" label="对应成品" rules={[{ required: true }]}>
            <Select options={products.map((p) => ({ value: p.id, label: p.name }))} />
          </Form.Item>
          <Space>
            <Form.Item name="yield" label="产量" rules={[{ required: true }]}><InputNumber min={0} /></Form.Item>
            <Form.Item name="unit" label="产出单位"><Input placeholder="个 / 袋" /></Form.Item>
          </Space>
          <Form.Item name="note" label="备注"><Input /></Form.Item>
          <Form.Item label="原料明细">
            <Form.List name="items">
              {(fields, { add, remove }) => (
                <>
                  {fields.map((field) => (
                    <Space key={field.key} align="baseline" style={{ display: 'flex', marginBottom: 8 }}>
                      <Form.Item {...field} name={[field.name, 'materialId']} rules={[{ required: true, message: '选择原料' }]} style={{ marginBottom: 0 }}>
                        <Select style={{ width: 220 }} placeholder="原料" options={materials.map((m) => ({ value: m.id, label: `${m.name}（${m.unit}）` }))} />
                      </Form.Item>
                      <Form.Item {...field} name={[field.name, 'quantity']} rules={[{ required: true, message: '用量' }]} style={{ marginBottom: 0 }}>
                        <InputNumber min={0} placeholder="用量" />
                      </Form.Item>
                      <Button danger onClick={() => remove(field.name)}>删除</Button>
                    </Space>
                  ))}
                  <Button type="dashed" onClick={() => add()} block>添加原料</Button>
                </>
              )}
            </Form.List>
          </Form.Item>
        </Form>
      </Modal>

      <Modal open={cost !== null} title="成本核算" onCancel={() => setCost(null)} footer={null} width={560}>
        {cost && (
          <div>
            <Descriptions column={2} bordered size="small">
              <Descriptions.Item label="配方">{cost.recipeName}</Descriptions.Item>
              <Descriptions.Item label="产量">{cost.yield} {cost.unit}</Descriptions.Item>
              <Descriptions.Item label="总成本"><Tag color="red">{cost.totalCost.toFixed(2)} 元</Tag></Descriptions.Item>
              <Descriptions.Item label="单位成本"><Tag color="green">{cost.costPerUnit.toFixed(2)} 元/{cost.unit}</Tag></Descriptions.Item>
            </Descriptions>
            <Table
              style={{ marginTop: 12 }}
              rowKey="materialId"
              size="small"
              pagination={false}
              dataSource={cost.items}
              columns={[
                { title: '原料', dataIndex: 'materialName' },
                { title: '用量', dataIndex: 'quantity' },
                { title: '单价', dataIndex: 'unitCost' },
                { title: '小计', dataIndex: 'subTotal', render: (v: number) => v.toFixed(2) },
              ]}
            />
          </div>
        )}
      </Modal>
    </div>
  )
}
