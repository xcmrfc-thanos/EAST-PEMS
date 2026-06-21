package service

import (
	"errors"
	"github.com/go-admin-team/go-admin-core/sdk/service"
	"east-pems/app/project/models"
	"east-pems/app/project/service/dto"
	"east-pems/common/actions"
	cDto "east-pems/common/dto"
	"gorm.io/gorm"
	"time"
)

type Payment struct {
	service.Service
}

func (e *Payment) GetPage(c *dto.PaymentGetPageReq, p *actions.DataPermission, list *[]models.Payment, count *int64) error {
	var data models.Payment
	return e.Orm.Debug().
		Scopes(
			cDto.MakeCondition(c.GetNeedSearch()),
			cDto.Paginate(c.GetPageSize(), c.GetPageIndex()),
			actions.Permission(data.TableName(), p),
		).
		Order("pay_date desc, payment_id desc").
		Find(list).Limit(-1).Offset(-1).
		Count(count).Error
}

func (e *Payment) Get(d *dto.PaymentById, p *actions.DataPermission, model *models.Payment) error {
	var data models.Payment
	err := e.Orm.Model(&data).Scopes(actions.Permission(data.TableName(), p)).First(model, d.GetId()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("查看对象不存在或无权查看")
	}
	return err
}

func (e *Payment) Insert(c *dto.PaymentInsertReq) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var data models.Payment
		if c.BatchNo == "" {
			batchNo, err := ensureAutoCode(tx, &models.Payment{}, "batch_no", "ZF", time.Now())
			if err != nil {
				return err
			}
			c.BatchNo = batchNo
		}
		c.Generate(&data)
		if err := ensureProjectExists(tx, data.ProjectId); err != nil {
			return err
		}
		if err := ensureContractBelongsToProject(tx, data.ProjectId, data.ContractId); err != nil {
			return err
		}
		if err := tx.Create(&data).Error; err != nil {
			return err
		}
		c.PaymentId = data.PaymentId
		return recalcContractStat(tx, data.ContractId)
	})
}

func (e *Payment) Update(c *dto.PaymentUpdateReq, p *actions.DataPermission) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var model models.Payment
		db := tx.Scopes(actions.Permission(model.TableName(), p)).First(&model, c.GetId())
		if db.Error != nil {
			return db.Error
		}
		if db.RowsAffected == 0 {
			return errors.New("无权更新该数据")
		}
		oldContractID := model.ContractId
		c.Generate(&model)
		if err := ensureProjectExists(tx, model.ProjectId); err != nil {
			return err
		}
		if err := ensureContractBelongsToProject(tx, model.ProjectId, model.ContractId); err != nil {
			return err
		}
		if err := tx.Model(&model).Where("payment_id = ?", model.PaymentId).Updates(&model).Error; err != nil {
			return err
		}
		if err := recalcContractStat(tx, oldContractID); err != nil {
			return err
		}
		if oldContractID != model.ContractId {
			return recalcContractStat(tx, model.ContractId)
		}
		return nil
	})
}

func (e *Payment) Remove(c *dto.PaymentById, p *actions.DataPermission) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var model models.Payment
		db := tx.Scopes(actions.Permission(model.TableName(), p)).First(&model, c.GetId())
		if db.Error != nil {
			return db.Error
		}
		if db.RowsAffected == 0 {
			return errors.New("无权删除该数据")
		}
		if err := tx.Delete(&model).Error; err != nil {
			return err
		}
		return recalcContractStat(tx, model.ContractId)
	})
}
