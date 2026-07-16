package service

import (
	"errors"
	"time"

	"bakery-backend/internal/dto"
	"bakery-backend/internal/models"
	"bakery-backend/internal/repository"
	"bakery-backend/internal/util"

	"gorm.io/gorm"
)

// InventoryService 库存业务：入库 / 出库(FIFO) / 盘点 / 预警 / 保质期提醒。
type InventoryService struct {
	db   *gorm.DB
	repo *repository.MaterialRepo
}

func NewInventoryService(db *gorm.DB, repo *repository.MaterialRepo) *InventoryService {
	return &InventoryService{db: db, repo: repo}
}

// ---------- 请求结构 ----------
type InboundReq struct {
	MaterialID     uint    `json:"materialId" binding:"required"`
	BatchNo        string  `json:"batchNo"`
	Quantity       float64 `json:"quantity" binding:"required,gt=0"`
	UnitCost       float64 `json:"unitCost"`
	ProductionDate string  `json:"productionDate"` // 兼容 YYYY-MM-DD 等多种格式
	ExpiryDate     string  `json:"expiryDate"`
	Operator       string  `json:"operator"`
	Note           string  `json:"note"`
}

type OutboundReq struct {
	MaterialID   uint    `json:"materialId" binding:"required"`
	Quantity     float64 `json:"quantity" binding:"required,gt=0"`
	Purpose      string  `json:"purpose"` // produce / loss / other
	ProductionID *uint   `json:"productionId"`
	Operator     string  `json:"operator"`
	Note         string  `json:"note"`
}

type CheckReq struct {
	MaterialID uint    `json:"materialId" binding:"required"`
	ActualQty  float64 `json:"actualQty" binding:"gte=0"`
	Operator   string  `json:"operator"`
	Note       string  `json:"note"`
}

// ---------- 入库 ----------
func (s *InventoryService) Inbound(req InboundReq) (*models.StockIn, error) {
	prodDate, err := util.ParseFlexTime(req.ProductionDate)
	if err != nil {
		return nil, err
	}
	expDate, err := util.ParseFlexTime(req.ExpiryDate)
	if err != nil {
		return nil, err
	}
	si := &models.StockIn{
		MaterialID:     req.MaterialID,
		BatchNo:        req.BatchNo,
		Quantity:       req.Quantity,
		Remaining:      req.Quantity,
		UnitCost:       req.UnitCost,
		ProductionDate: util.PtrTime(prodDate),
		ExpiryDate:     util.PtrTime(expDate),
		Operator:       req.Operator,
		Note:           req.Note,
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewMaterialRepo(tx)
		if err := txRepo.CreateStockIn(si); err != nil {
			return err
		}
		inv, err := txRepo.GetInventory(req.MaterialID)
		if err != nil {
			return err
		}
		inv.Quantity += req.Quantity
		return txRepo.SaveInventory(inv)
	})
	if err != nil {
		return nil, err
	}
	return si, nil
}

// ---------- 出库（FIFO 先到期先出）----------
// 算法：按 expiry_date 升序遍历剩余批次，逐批扣减，保证先使用临近过期的原料，
// 同时精确更新每个批次的 Remaining，从而让「保质期提醒」可靠。
func (s *InventoryService) Outbound(req OutboundReq) (*models.StockOut, error) {
	so := &models.StockOut{
		MaterialID:   req.MaterialID,
		Quantity:     req.Quantity,
		Purpose:      req.Purpose,
		ProductionID: req.ProductionID,
		Operator:     req.Operator,
		Note:         req.Note,
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewMaterialRepo(tx)
		inv, err := txRepo.GetInventory(req.MaterialID)
		if err != nil {
			return err
		}
		if inv.Quantity < req.Quantity {
			return errors.New("库存不足")
		}
		batches, err := txRepo.StockInBatchesForMaterial(req.MaterialID)
		if err != nil {
			return err
		}
		remain := req.Quantity
		for i := range batches {
			if remain <= 0 {
				break
			}
			take := batches[i].Remaining
			if take > remain {
				take = remain
			}
			batches[i].Remaining -= take
			if err := txRepo.SaveStockIn(&batches[i]); err != nil {
				return err
			}
			remain -= take
		}
		// 浮点误差容差 1e-4
		if remain > 0.0001 {
			return errors.New("批次库存不足，无法完成 FIFO 扣减")
		}
		inv.Quantity -= req.Quantity
		if err := txRepo.SaveInventory(inv); err != nil {
			return err
		}
		return txRepo.CreateStockOut(so)
	})
	if err != nil {
		return nil, err
	}
	return so, nil
}

// ---------- 盘点 ----------
// 盘点以「实盘数」校正系统库存；diff = 实盘 - 系统，便于追溯差异。
func (s *InventoryService) Check(req CheckReq) (*models.StockCheck, error) {
	sc := &models.StockCheck{
		MaterialID: req.MaterialID,
		ActualQty:  req.ActualQty,
		Operator:   req.Operator,
		Note:       req.Note,
		CheckedAt:  time.Now(),
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewMaterialRepo(tx)
		inv, err := txRepo.GetInventory(req.MaterialID)
		if err != nil {
			return err
		}
		sc.SystemQty = inv.Quantity
		sc.Diff = req.ActualQty - inv.Quantity
		if err := txRepo.CreateStockCheck(sc); err != nil {
			return err
		}
		inv.Quantity = req.ActualQty
		return txRepo.SaveInventory(inv)
	})
	if err != nil {
		return nil, err
	}
	return sc, nil
}

// ---------- 查询 ----------
func (s *InventoryService) ListInventory(page, pageSize int, keyword string) ([]dto.InventoryView, int64, error) {
	mats, total, err := s.repo.ListMaterials(page, pageSize, keyword)
	if err != nil {
		return nil, 0, err
	}
	lowMats, err := s.repo.LowStockMaterials()
	if err != nil {
		return nil, 0, err
	}
	lowSet := map[uint]bool{}
	for _, m := range lowMats {
		lowSet[m.ID] = true
	}
	// 临近过期：7 天内（含已过期）
	expBatches, err := s.repo.ExpiringBatches(7)
	if err != nil {
		return nil, 0, err
	}
	expSet := map[uint]bool{}
	for _, b := range expBatches {
		expSet[b.MaterialID] = true
	}

	out := make([]dto.InventoryView, 0, len(mats))
	for _, m := range mats {
		inv, err := s.repo.GetInventory(m.ID)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, dto.InventoryView{
			MaterialID:   m.ID,
			MaterialCode: m.Code,
			MaterialName: m.Name,
			Category:     m.Category,
			Unit:         m.Unit,
			Quantity:     inv.Quantity,
			SafetyStock:  m.SafetyStock,
			CostPrice:    m.CostPrice,
			LowStock:     lowSet[m.ID],
			ExpiringSoon: expSet[m.ID],
		})
	}
	return out, total, nil
}

func (s *InventoryService) ListStockIns(materialID, page, pageSize int) ([]models.StockIn, int64, error) {
	return s.repo.ListStockIns(uint(materialID), page, pageSize)
}
func (s *InventoryService) ListStockOuts(materialID, page, pageSize int) ([]models.StockOut, int64, error) {
	return s.repo.ListStockOuts(uint(materialID), page, pageSize)
}

// ---------- 预警 / 提醒 ----------
func (s *InventoryService) SafetyStockAlert() ([]dto.InventoryAlertItem, error) {
	mats, err := s.repo.LowStockMaterials()
	if err != nil {
		return nil, err
	}
	out := make([]dto.InventoryAlertItem, 0, len(mats))
	for _, m := range mats {
		inv, err := s.repo.GetInventory(m.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, dto.InventoryAlertItem{
			MaterialID:   m.ID,
			MaterialCode: m.Code,
			MaterialName: m.Name,
			Unit:         m.Unit,
			CurrentQty:   inv.Quantity,
			SafetyStock:  m.SafetyStock,
			Gap:          m.SafetyStock - inv.Quantity,
		})
	}
	return out, nil
}

func (s *InventoryService) ExpiryReminder(withinDays int) ([]dto.ExpiryItem, error) {
	if withinDays <= 0 {
		withinDays = 7
	}
	batches, err := s.repo.ExpiringBatches(withinDays)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ExpiryItem, 0, len(batches))
	now := time.Now()
	for _, b := range batches {
		mat, err := s.repo.FindMaterial(b.MaterialID)
		if err != nil {
			return nil, err
		}
		daysLeft := 0
		if b.ExpiryDate != nil {
			daysLeft = int(b.ExpiryDate.Sub(now).Hours() / 24)
		}
		expiryStr := ""
		if b.ExpiryDate != nil {
			expiryStr = b.ExpiryDate.Format("2006-01-02")
		}
		out = append(out, dto.ExpiryItem{
			BatchNo:      b.BatchNo,
			MaterialID:   b.MaterialID,
			MaterialName: mat.Name,
			Remaining:    b.Remaining,
			ExpiryDate:   expiryStr,
			DaysLeft:     daysLeft,
		})
	}
	return out, nil
}
