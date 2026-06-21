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

type Contract struct {
	service.Service
}

func (e *Contract) GetPage(c *dto.ContractGetPageReq, p *actions.DataPermission, list *[]models.Contract, count *int64) error {
	var data models.Contract
	return e.Orm.Debug().
		Scopes(
			cDto.MakeCondition(c.GetNeedSearch()),
			cDto.Paginate(c.GetPageSize(), c.GetPageIndex()),
			actions.Permission(data.TableName(), p),
		).
		Find(list).Limit(-1).Offset(-1).
		Count(count).Error
}

func (e *Contract) Get(d *dto.ContractById, p *actions.DataPermission, model *models.Contract) error {
	var data models.Contract
	err := e.Orm.Model(&data).Scopes(actions.Permission(data.TableName(), p)).First(model, d.GetId()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("查看对象不存在或无权查看")
	}
	return err
}

func (e *Contract) Insert(c *dto.ContractInsertReq) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var data models.Contract
		if c.Code == "" {
			code, err := ensureAutoCode(tx, &models.Contract{}, "code", "HT", time.Now())
			if err != nil {
				return err
			}
			c.Code = code
		}
		c.Generate(&data)
		if err := tx.Create(&data).Error; err != nil {
			return err
		}
		c.ContractId = data.ContractId
		return recalcContractStat(tx, data.ContractId)
	})
}

func (e *Contract) Update(c *dto.ContractUpdateReq, p *actions.DataPermission) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var model models.Contract
		db := tx.Scopes(actions.Permission(model.TableName(), p)).First(&model, c.GetId())
		if db.Error != nil {
			return db.Error
		}
		if db.RowsAffected == 0 {
			return errors.New("无权更新该数据")
		}
		c.Generate(&model)
		if err := tx.Model(&model).Where("contract_id = ?", model.ContractId).Updates(&model).Error; err != nil {
			return err
		}
		return recalcContractStat(tx, model.ContractId)
	})
}

func (e *Contract) Remove(c *dto.ContractById, p *actions.DataPermission) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var data models.Contract
		db := tx.Scopes(actions.Permission(data.TableName(), p)).First(&data, c.GetId())
		if db.Error != nil {
			return db.Error
		}
		if db.RowsAffected == 0 {
			return errors.New("无权删除该数据")
		}
		if err := ensureContractHasNoChildren(tx, data.ContractId); err != nil {
			return err
		}
		if err := tx.Delete(&data).Error; err != nil {
			return err
		}
		return nil
	})
}

func (e *Contract) ListByProject(projectID int, p *actions.DataPermission, list *[]models.Contract) error {
	var data models.Contract
	return e.Orm.Scopes(actions.Permission(data.TableName(), p)).
		Where("project_id = ?", projectID).
		Order("contract_id desc").
		Find(list).Error
}
