package service

import (
	"errors"
	"time"

	"github.com/go-admin-team/go-admin-core/sdk/service"
	"gorm.io/gorm"

	"east-pems/app/project/models"
	"east-pems/app/project/service/dto"
	"east-pems/common/actions"
	cDto "east-pems/common/dto"
)

type Audit struct {
	service.Service
}

func (e *Audit) GetPage(c *dto.AuditGetPageReq, p *actions.DataPermission, list *[]models.Audit, count *int64) error {
	var data models.Audit
	return e.Orm.Debug().
		Scopes(
			cDto.MakeCondition(c.GetNeedSearch()),
			cDto.Paginate(c.GetPageSize(), c.GetPageIndex()),
			actions.Permission(data.TableName(), p),
		).
		Order("audit_date desc, audit_id desc").
		Find(list).Limit(-1).Offset(-1).
		Count(count).Error
}

func (e *Audit) Get(d *dto.AuditById, p *actions.DataPermission, model *models.Audit) error {
	var data models.Audit
	err := e.Orm.Model(&data).Scopes(actions.Permission(data.TableName(), p)).First(model, d.GetId()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("查看对象不存在或无权查看")
	}
	return err
}

func (e *Audit) Insert(c *dto.AuditInsertReq) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var data models.Audit
		if c.BatchNo == "" {
			batchNo, err := ensureAutoCode(tx, &models.Audit{}, "batch_no", "SJ", time.Now())
			if err != nil {
				return err
			}
			c.BatchNo = batchNo
		}
		c.Generate(&data)
		if err := ensureProjectExists(tx, data.ProjectId); err != nil {
			return err
		}
		if err := ensureAuditBelongsToProject(tx, data.ProjectId, data.ContractId); err != nil {
			return err
		}
		if err := tx.Create(&data).Error; err != nil {
			return err
		}
		c.AuditId = data.AuditId
		return nil
	})
}

func (e *Audit) Update(c *dto.AuditUpdateReq, p *actions.DataPermission) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var model models.Audit
		db := tx.Scopes(actions.Permission(model.TableName(), p)).First(&model, c.GetId())
		if db.Error != nil {
			return db.Error
		}
		if db.RowsAffected == 0 {
			return errors.New("无权更新该数据")
		}
		c.Generate(&model)
		if err := ensureProjectExists(tx, model.ProjectId); err != nil {
			return err
		}
		if err := ensureAuditBelongsToProject(tx, model.ProjectId, model.ContractId); err != nil {
			return err
		}
		return tx.Model(&model).Where("audit_id = ?", model.AuditId).Updates(&model).Error
	})
}

func (e *Audit) Remove(c *dto.AuditById, p *actions.DataPermission) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var data models.Audit
		db := tx.Scopes(actions.Permission(data.TableName(), p)).First(&data, c.GetId())
		if db.Error != nil {
			return db.Error
		}
		if db.RowsAffected == 0 {
			return errors.New("无权删除该数据")
		}
		if err := ensureAuditHasNoChildren(tx, data.AuditId); err != nil {
			return err
		}
		if err := tx.Delete(&data).Error; err != nil {
			return err
		}
		return nil
	})
}

func (e *Audit) ListByProject(projectID int, p *actions.DataPermission, list *[]models.Audit) error {
	var data models.Audit
	return e.Orm.Scopes(actions.Permission(data.TableName(), p)).
		Where("project_id = ?", projectID).
		Order("audit_date desc, audit_id desc").
		Find(list).Error
}
