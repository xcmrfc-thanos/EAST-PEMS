package service

import (
	"errors"
	"math"

	"east-pems/app/project/models"
	"gorm.io/gorm"
)

func countRelatedRecords(tx *gorm.DB, model interface{}, query string, args ...interface{}) (int64, error) {
	var count int64
	if err := tx.Model(model).Where(query, args...).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func recalcContractStat(tx *gorm.DB, contractID int) error {
	var contract models.Contract
	if err := tx.First(&contract, contractID).Error; err != nil {
		return err
	}

	var paidAmount float64
	if err := tx.Model(&models.Payment{}).
		Where("contract_id = ?", contractID).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&paidAmount).Error; err != nil {
		return err
	}

	contract.PaidAmount = paidAmount
	contract.RemainAmount = contract.Amount - paidAmount
	if contract.Amount > 0 {
		contract.PayRatio = math.Round((paidAmount/contract.Amount)*10000) / 100
	} else {
		contract.PayRatio = 0
	}

	return tx.Model(&models.Contract{}).
		Where("contract_id = ?", contractID).
		Updates(map[string]interface{}{
			"paid_amount":   contract.PaidAmount,
			"remain_amount": contract.RemainAmount,
			"pay_ratio":     contract.PayRatio,
		}).Error
}

func ensureProjectExists(tx *gorm.DB, projectID int) error {
	if projectID <= 0 {
		return errors.New("项目不存在")
	}
	var count int64
	if err := tx.Model(&models.Project{}).Where("project_id = ?", projectID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return errors.New("项目不存在")
	}
	return nil
}

func ensureContractBelongsToProject(tx *gorm.DB, projectID, contractID int) error {
	if contractID <= 0 {
		return errors.New("合同不存在")
	}
	var contract models.Contract
	if err := tx.First(&contract, contractID).Error; err != nil {
		return err
	}
	if contract.ProjectId != projectID {
		return errors.New("关联合同不属于所选项目")
	}
	return nil
}

func ensurePaymentBelongsToProject(tx *gorm.DB, projectID, paymentID int) error {
	if paymentID <= 0 {
		return errors.New("支付记录不存在")
	}
	var payment models.Payment
	if err := tx.First(&payment, paymentID).Error; err != nil {
		return err
	}
	if payment.ProjectId != projectID {
		return errors.New("关联支付不属于所选项目")
	}
	return nil
}

func ensureAuditBelongsToProject(tx *gorm.DB, projectID, auditID int) error {
	if auditID <= 0 {
		return nil
	}
	var audit models.Audit
	if err := tx.First(&audit, auditID).Error; err != nil {
		return err
	}
	if audit.ProjectId != projectID {
		return errors.New("关联审计不属于所选项目")
	}
	return nil
}

func ensureContractHasNoChildren(tx *gorm.DB, contractID int) error {
	paymentCount, err := countRelatedRecords(tx, &models.Payment{}, "contract_id = ?", contractID)
	if err != nil {
		return err
	}
	attachmentCount, err := countRelatedRecords(tx, &models.Attachment{}, "contract_id = ?", contractID)
	if err != nil {
		return err
	}
	auditCount, err := countRelatedRecords(tx, &models.Audit{}, "contract_id = ?", contractID)
	if err != nil {
		return err
	}
	if paymentCount > 0 || attachmentCount > 0 || auditCount > 0 {
		return errors.New("存在关联支付、审计或附件，无法删除合同，请先删除相关记录")
	}
	return nil
}

func ensureProjectHasNoChildren(tx *gorm.DB, projectID int) error {
	contractCount, err := countRelatedRecords(tx, &models.Contract{}, "project_id = ?", projectID)
	if err != nil {
		return err
	}
	paymentCount, err := countRelatedRecords(tx, &models.Payment{}, "project_id = ?", projectID)
	if err != nil {
		return err
	}
	attachmentCount, err := countRelatedRecords(tx, &models.Attachment{}, "project_id = ?", projectID)
	if err != nil {
		return err
	}
	auditCount, err := countRelatedRecords(tx, &models.Audit{}, "project_id = ?", projectID)
	if err != nil {
		return err
	}
	if contractCount > 0 || paymentCount > 0 || attachmentCount > 0 || auditCount > 0 {
		return errors.New("存在关联合同、支付、审计或附件，无法删除项目，请先删除相关记录")
	}
	return nil
}

func ensureAuditHasNoChildren(tx *gorm.DB, auditID int) error {
	attachmentCount, err := countRelatedRecords(tx, &models.Attachment{}, "audit_id = ?", auditID)
	if err != nil {
		return err
	}
	if attachmentCount > 0 {
		return errors.New("存在关联附件，无法删除审计记录，请先删除相关附件")
	}
	return nil
}
