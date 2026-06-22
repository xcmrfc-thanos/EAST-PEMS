package service

import (
	"errors"
	"github.com/go-admin-team/go-admin-core/sdk/service"
	"east-pems/app/project/models"
	"east-pems/app/project/service/dto"
	"east-pems/common/actions"
	cDto "east-pems/common/dto"
	"gorm.io/gorm"
	"os"
	"path/filepath"
	"strings"
)

type Attachment struct {
	service.Service
}

func (e *Attachment) GetPage(c *dto.AttachmentGetPageReq, p *actions.DataPermission, list *[]models.Attachment, count *int64) error {
	var data models.Attachment
	return e.Orm.Debug().
		Scopes(
			cDto.MakeCondition(c.GetNeedSearch()),
			cDto.Paginate(c.GetPageSize(), c.GetPageIndex()),
			actions.Permission(data.TableName(), p),
		).
		Order("attachment_id desc").
		Find(list).Limit(-1).Offset(-1).
		Count(count).Error
}

func (e *Attachment) Get(d *dto.AttachmentById, p *actions.DataPermission, model *models.Attachment) error {
	var data models.Attachment
	err := e.Orm.Model(&data).Scopes(actions.Permission(data.TableName(), p)).First(model, d.GetId()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("查看对象不存在或无权查看")
	}
	return err
}

func (e *Attachment) Insert(c *dto.AttachmentInsertReq) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var data models.Attachment
		c.Generate(&data)
		if err := ensureProjectExists(tx, data.ProjectId); err != nil {
			return err
		}
		if data.ContractId > 0 {
			if err := ensureContractBelongsToProject(tx, data.ProjectId, data.ContractId); err != nil {
				return err
			}
		}
		if data.PaymentId > 0 {
			if err := ensurePaymentBelongsToProject(tx, data.ProjectId, data.PaymentId); err != nil {
				return err
			}
		}
		if data.AuditId > 0 {
			if err := ensureAuditBelongsToProject(tx, data.ProjectId, data.AuditId); err != nil {
				return err
			}
		}
		if err := tx.Create(&data).Error; err != nil {
			return err
		}
		c.AttachmentId = data.AttachmentId
		return nil
	})
}

func (e *Attachment) Update(c *dto.AttachmentUpdateReq, p *actions.DataPermission) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var model models.Attachment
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
		if model.ContractId > 0 {
			if err := ensureContractBelongsToProject(tx, model.ProjectId, model.ContractId); err != nil {
				return err
			}
		}
		if model.PaymentId > 0 {
			if err := ensurePaymentBelongsToProject(tx, model.ProjectId, model.PaymentId); err != nil {
				return err
			}
		}
		if model.AuditId > 0 {
			if err := ensureAuditBelongsToProject(tx, model.ProjectId, model.AuditId); err != nil {
				return err
			}
		}
		return tx.Model(&model).Where("attachment_id = ?", model.AttachmentId).Updates(&model).Error
	})
}

// BindRelation 按文件路径回填合同/支付/审计关联，便于业务单保存后自动挂接附件。
func (e *Attachment) BindRelation(c *dto.AttachmentBindReq, p *actions.DataPermission) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var model models.Attachment
		db := tx.Scopes(actions.Permission(model.TableName(), p)).
			Where("project_id = ? AND file_path = ?", c.ProjectId, c.FilePath).
			First(&model)
		if db.Error != nil {
			if errors.Is(db.Error, gorm.ErrRecordNotFound) {
				return errors.New("附件不存在")
			}
			return db.Error
		}
		if c.ContractId > 0 {
			if err := ensureContractBelongsToProject(tx, c.ProjectId, c.ContractId); err != nil {
				return err
			}
			model.ContractId = c.ContractId
		}
		if c.PaymentId > 0 {
			if err := ensurePaymentBelongsToProject(tx, c.ProjectId, c.PaymentId); err != nil {
				return err
			}
			model.PaymentId = c.PaymentId
		}
		if c.AuditId > 0 {
			if err := ensureAuditBelongsToProject(tx, c.ProjectId, c.AuditId); err != nil {
				return err
			}
			model.AuditId = c.AuditId
		}
		return tx.Model(&model).Where("attachment_id = ?", model.AttachmentId).Updates(map[string]interface{}{
			"contract_id": model.ContractId,
			"payment_id":  model.PaymentId,
			"audit_id":    model.AuditId,
		}).Error
	})
}

func (e *Attachment) Remove(c *dto.AttachmentById, p *actions.DataPermission) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var data models.Attachment
		db := tx.Scopes(actions.Permission(data.TableName(), p)).First(&data, c.GetId())
		if db.Error != nil {
			return db.Error
		}
		if db.RowsAffected == 0 {
			return errors.New("无权删除该数据")
		}
		if err := tx.Delete(&data).Error; err != nil {
			return err
		}
		filePath := strings.TrimPrefix(data.FilePath, "/")
		if filePath != "" {
			_ = os.Remove(filepath.FromSlash(filePath))
		}
		return nil
	})
}
