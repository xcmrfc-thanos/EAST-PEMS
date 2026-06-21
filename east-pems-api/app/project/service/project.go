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

type Project struct {
	service.Service
}

type DashboardSummary struct {
	StatusCount            []StatusCount     `json:"statusCount"`
	ProjectCount           int64             `json:"projectCount"`
	TotalBudget            float64           `json:"totalBudget"`
	TotalContract          float64           `json:"totalContract"`
	TotalPaid              float64           `json:"totalPaid"`
	TotalRemain            float64           `json:"totalRemain"`
	PaymentCount           int64             `json:"paymentCount"`
	AuditCount             int64             `json:"auditCount"`
	PaymentAttachmentCount int64             `json:"paymentAttachmentCount"`
	AuditAttachmentCount   int64             `json:"auditAttachmentCount"`
	RecentProgress         []models.Progress `json:"recentProgress"`
	DueWarrantyList        []models.Contract `json:"dueWarrantyList"`
	RecentPayments         []models.Payment  `json:"recentPayments"`
	RecentAudits           []models.Audit    `json:"recentAudits"`
}

type StatusCount struct {
	Status string  `json:"status"`
	Count  int64   `json:"count"`
	Budget float64 `json:"budget"`
}

func (e *Project) GetPage(c *dto.ProjectGetPageReq, p *actions.DataPermission, list *[]models.Project, count *int64) error {
	var data models.Project
	return e.Orm.Debug().
		Scopes(
			cDto.MakeCondition(c.GetNeedSearch()),
			cDto.Paginate(c.GetPageSize(), c.GetPageIndex()),
			actions.Permission(data.TableName(), p),
		).
		Find(list).Limit(-1).Offset(-1).
		Count(count).Error
}

func (e *Project) Get(d *dto.ProjectById, p *actions.DataPermission, model *models.Project) error {
	var data models.Project
	err := e.Orm.Model(&data).Scopes(actions.Permission(data.TableName(), p)).First(model, d.GetId()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("查看对象不存在或无权查看")
	}
	return err
}

func (e *Project) Insert(c *dto.ProjectInsertReq) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var data models.Project
		now := time.Now()
		if c.Code == "" {
			code, err := ensureAutoCode(tx, &models.Project{}, "code", "GC", now)
			if err != nil {
				return err
			}
			c.Code = code
		}
		if c.RecordNo == "" {
			recordNo, err := ensureAutoCode(tx, &models.Project{}, "record_no", "BA", now)
			if err != nil {
				return err
			}
			c.RecordNo = recordNo
		}
		c.Generate(&data)
		if err := tx.Create(&data).Error; err != nil {
			return err
		}
		c.ProjectId = data.ProjectId
		return nil
	})
}

func (e *Project) Update(c *dto.ProjectUpdateReq, p *actions.DataPermission) error {
	var model models.Project
	db := e.Orm.Scopes(actions.Permission(model.TableName(), p)).First(&model, c.GetId())
	if db.Error != nil {
		return db.Error
	}
	if db.RowsAffected == 0 {
		return errors.New("无权更新该数据")
	}
	c.Generate(&model)
	return e.Orm.Model(&model).Where("project_id = ?", model.ProjectId).Updates(&model).Error
}

func (e *Project) Remove(c *dto.ProjectById, p *actions.DataPermission) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var data models.Project
		db := tx.Scopes(actions.Permission(data.TableName(), p)).First(&data, c.GetId())
		if db.Error != nil {
			return db.Error
		}
		if db.RowsAffected == 0 {
			return errors.New("无权删除该数据")
		}
		if err := ensureProjectHasNoChildren(tx, data.ProjectId); err != nil {
			return err
		}
		if err := tx.Delete(&data).Error; err != nil {
			return err
		}
		return nil
	})
}

func (e *Project) Dashboard() (*DashboardSummary, error) {
	var summary DashboardSummary

	if err := e.Orm.Model(&models.Project{}).
		Select("status, COUNT(*) as count, COALESCE(SUM(budget),0) as budget").
		Group("status").
		Scan(&summary.StatusCount).Error; err != nil {
		return nil, err
	}

	if err := e.Orm.Model(&models.Project{}).Count(&summary.ProjectCount).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Project{}).Select("COALESCE(SUM(budget), 0)").Scan(&summary.TotalBudget).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Contract{}).Select("COALESCE(SUM(amount), 0)").Scan(&summary.TotalContract).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Contract{}).Select("COALESCE(SUM(paid_amount), 0)").Scan(&summary.TotalPaid).Error; err != nil {
		return nil, err
	}
	summary.TotalRemain = summary.TotalContract - summary.TotalPaid

	if err := e.Orm.Order("warranty_date asc").
		Where("warranty_date <> '' AND warranty_date <= date('now', '+30 day')").
		Limit(10).
		Find(&summary.DueWarrantyList).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Order("pay_date desc").Limit(10).Find(&summary.RecentPayments).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Order("audit_date desc, audit_id desc").Limit(10).Find(&summary.RecentAudits).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Order("record_date desc, progress_id desc").Limit(10).Find(&summary.RecentProgress).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Payment{}).Count(&summary.PaymentCount).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Audit{}).Count(&summary.AuditCount).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Attachment{}).Where("payment_id > 0").Count(&summary.PaymentAttachmentCount).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Attachment{}).Where("audit_id > 0").Count(&summary.AuditAttachmentCount).Error; err != nil {
		return nil, err
	}

	return &summary, nil
}

func (e *Project) Summary(projectID int, p *actions.DataPermission) (map[string]interface{}, error) {
	var project models.Project
	if err := e.Orm.Scopes(actions.Permission(project.TableName(), p)).First(&project, projectID).Error; err != nil {
		return nil, err
	}

	var contractCount int64
	var paymentCount int64
	var attachmentCount int64
	var auditCount int64
	var progressCount int64
	var contractAmount float64
	var paidAmount float64
	var remainAmount float64

	if err := e.Orm.Model(&models.Contract{}).Where("project_id = ?", projectID).Count(&contractCount).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Payment{}).Where("project_id = ?", projectID).Count(&paymentCount).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Attachment{}).Where("project_id = ?", projectID).Count(&attachmentCount).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Audit{}).Where("project_id = ?", projectID).Count(&auditCount).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Progress{}).Where("project_id = ?", projectID).Count(&progressCount).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Contract{}).Where("project_id = ?", projectID).Select("COALESCE(SUM(amount), 0)").Scan(&contractAmount).Error; err != nil {
		return nil, err
	}
	if err := e.Orm.Model(&models.Contract{}).Where("project_id = ?", projectID).Select("COALESCE(SUM(paid_amount), 0)").Scan(&paidAmount).Error; err != nil {
		return nil, err
	}
	remainAmount = contractAmount - paidAmount

	var contracts []models.Contract
	if err := e.Orm.Where("project_id = ?", projectID).Order("contract_id desc").Limit(10).Find(&contracts).Error; err != nil {
		return nil, err
	}
	var payments []models.Payment
	if err := e.Orm.Where("project_id = ?", projectID).Order("pay_date desc, payment_id desc").Limit(20).Find(&payments).Error; err != nil {
		return nil, err
	}
	var attachments []models.Attachment
	if err := e.Orm.Where("project_id = ?", projectID).Order("attachment_id desc").Limit(20).Find(&attachments).Error; err != nil {
		return nil, err
	}
	var audits []models.Audit
	if err := e.Orm.Where("project_id = ?", projectID).Order("audit_date desc, audit_id desc").Limit(20).Find(&audits).Error; err != nil {
		return nil, err
	}
	var progresses []models.Progress
	if err := e.Orm.Where("project_id = ?", projectID).Order("record_date desc, progress_id desc").Limit(20).Find(&progresses).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"project":         project,
		"contractCount":   contractCount,
		"paymentCount":    paymentCount,
		"attachmentCount": attachmentCount,
		"auditCount":      auditCount,
		"progressCount":   progressCount,
		"contractAmount":  contractAmount,
		"paidAmount":      paidAmount,
		"remainAmount":    remainAmount,
		"contracts":       contracts,
		"payments":        payments,
		"attachments":     attachments,
		"audits":          audits,
		"progresses":      progresses,
	}, nil
}
