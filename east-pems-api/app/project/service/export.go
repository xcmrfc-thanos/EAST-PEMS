package service

import (
	"bytes"
	"fmt"
	"time"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"

	"east-pems/app/project/models"
)

func newExcelFile(sheet string, headers []string, rows [][]interface{}) (*excelize.File, error) {
	f := excelize.NewFile()
	defaultSheet := f.GetSheetName(0)
	if defaultSheet != sheet {
		if err := f.SetSheetName(defaultSheet, sheet); err != nil {
			return nil, err
		}
	}

	for col, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		if err := f.SetCellValue(sheet, cell, header); err != nil {
			return nil, err
		}
	}

	for rowIndex, row := range rows {
		for colIndex, value := range row {
			cell, _ := excelize.CoordinatesToCellName(colIndex+1, rowIndex+2)
			if err := f.SetCellValue(sheet, cell, value); err != nil {
				return nil, err
			}
		}
	}

	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		Split:       false,
		XSplit:      0,
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
		Selection: []excelize.Selection{{
			SQRef: "A2",
			Pane:  "bottomLeft",
		}},
	}); err != nil {
		return nil, err
	}
	return f, nil
}

func fileName(prefix string) string {
	return fmt.Sprintf("%s_%s.xlsx", prefix, time.Now().Format("2006-01-02"))
}

func bufferFromExcel(f *excelize.File) (*bytes.Buffer, error) {
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf, nil
}

func exportProjectsToRows(db *gorm.DB, filters map[string]interface{}) ([][]interface{}, error) {
	list := make([]models.Project, 0)
	query := db.Model(&models.Project{})
	if v, ok := filters["name"]; ok && v != "" {
		query = query.Where("name LIKE ?", "%"+fmt.Sprint(v)+"%")
	}
	if v, ok := filters["status"]; ok && v != "" {
		query = query.Where("status = ?", v)
	}
	if err := query.Order("project_id desc").Find(&list).Error; err != nil {
		return nil, err
	}
	rows := make([][]interface{}, 0, len(list))
	for _, item := range list {
		rows = append(rows, []interface{}{
			item.Code,
			item.Name,
			item.Category,
			item.Status,
			item.PartyA,
			item.PartyB,
			item.Manager,
			item.Budget,
			item.RecordNo,
			item.RecordDate,
		})
	}
	return rows, nil
}

func (e *Project) ExportProjects(filters map[string]interface{}) (*bytes.Buffer, error) {
	rows, err := exportProjectsToRows(e.Orm, filters)
	if err != nil {
		return nil, err
	}
	f, err := newExcelFile("工程项目", []string{"项目编号", "项目名称", "工程类型", "工程状态", "建设单位", "施工单位", "负责人", "总预算", "备案编号", "备案日期"}, rows)
	if err != nil {
		return nil, err
	}
	return bufferFromExcel(f)
}

func (e *Payment) ExportPayments(filters map[string]interface{}) (*bytes.Buffer, error) {
	rows, err := exportPaymentsToRows(e.Orm, filters)
	if err != nil {
		return nil, err
	}
	f, err := newExcelFile("支付流水", []string{"项目ID", "项目名称", "合同ID", "合同名称", "支付批次", "支付日期", "本次申请金额", "本次支付", "发票编号", "发票金额", "备注"}, rows)
	if err != nil {
		return nil, err
	}
	return bufferFromExcel(f)
}

func (e *Audit) ExportAudits(filters map[string]interface{}) (*bytes.Buffer, error) {
	rows, err := exportAuditsToRows(e.Orm, filters)
	if err != nil {
		return nil, err
	}
	f, err := newExcelFile("工程审计", []string{"项目ID", "项目名称", "合同ID", "合同名称", "审计批次", "审计日期", "审计金额", "开票金额", "已支付金额", "备注"}, rows)
	if err != nil {
		return nil, err
	}
	return bufferFromExcel(f)
}

func exportPaymentsToRows(db *gorm.DB, filters map[string]interface{}) ([][]interface{}, error) {
	list := make([]models.Payment, 0)
	query := db.Model(&models.Payment{})
	if v, ok := filters["projectId"]; ok && fmt.Sprint(v) != "0" && fmt.Sprint(v) != "" {
		query = query.Where("project_id = ?", v)
	}
	if v, ok := filters["contractId"]; ok && fmt.Sprint(v) != "0" && fmt.Sprint(v) != "" {
		query = query.Where("contract_id = ?", v)
	}
	if v, ok := filters["payDate"]; ok && v != "" {
		query = query.Where("pay_date LIKE ?", "%"+fmt.Sprint(v)+"%")
	}
	if err := query.Order("pay_date desc, payment_id desc").Find(&list).Error; err != nil {
		return nil, err
	}

	projectMap := make(map[int]string)
	contractMap := make(map[int]string)
	var projects []models.Project
	var contracts []models.Contract
	if err := db.Find(&projects).Error; err == nil {
		for _, p := range projects {
			projectMap[p.ProjectId] = p.Name
		}
	}
	if err := db.Find(&contracts).Error; err == nil {
		for _, c := range contracts {
			contractMap[c.ContractId] = c.Name
		}
	}

	rows := make([][]interface{}, 0, len(list))
	for _, item := range list {
		rows = append(rows, []interface{}{
			item.ProjectId,
			projectMap[item.ProjectId],
			item.ContractId,
			contractMap[item.ContractId],
			item.BatchNo,
			item.PayDate,
			item.ApplyAmount,
			item.Amount,
			item.InvoiceNo,
			item.InvoiceAmount,
			item.Remark,
		})
	}
	return rows, nil
}

func exportAuditsToRows(db *gorm.DB, filters map[string]interface{}) ([][]interface{}, error) {
	list := make([]models.Audit, 0)
	query := db.Model(&models.Audit{})
	if v, ok := filters["projectId"]; ok && fmt.Sprint(v) != "0" && fmt.Sprint(v) != "" {
		query = query.Where("project_id = ?", v)
	}
	if v, ok := filters["contractId"]; ok && fmt.Sprint(v) != "0" && fmt.Sprint(v) != "" {
		query = query.Where("contract_id = ?", v)
	}
	if v, ok := filters["batchNo"]; ok && v != "" {
		query = query.Where("batch_no LIKE ?", "%"+fmt.Sprint(v)+"%")
	}
	if v, ok := filters["auditDate"]; ok && v != "" {
		query = query.Where("audit_date LIKE ?", "%"+fmt.Sprint(v)+"%")
	}
	if err := query.Order("audit_date desc, audit_id desc").Find(&list).Error; err != nil {
		return nil, err
	}

	projectMap := make(map[int]string)
	contractMap := make(map[int]string)
	var projects []models.Project
	var contracts []models.Contract
	if err := db.Find(&projects).Error; err == nil {
		for _, p := range projects {
			projectMap[p.ProjectId] = p.Name
		}
	}
	if err := db.Find(&contracts).Error; err == nil {
		for _, c := range contracts {
			contractMap[c.ContractId] = c.Name
		}
	}

	rows := make([][]interface{}, 0, len(list))
	for _, item := range list {
		rows = append(rows, []interface{}{
			item.ProjectId,
			projectMap[item.ProjectId],
			item.ContractId,
			contractMap[item.ContractId],
			item.BatchNo,
			item.AuditDate,
			item.AuditAmount,
			item.InvoiceAmount,
			item.PaidAmount,
			item.Remark,
		})
	}
	return rows, nil
}

func exportContractsToRows(db *gorm.DB, filters map[string]interface{}) ([][]interface{}, error) {
	list := make([]models.Contract, 0)
	query := db.Model(&models.Contract{})
	if v, ok := filters["projectId"]; ok && fmt.Sprint(v) != "0" && fmt.Sprint(v) != "" {
		query = query.Where("project_id = ?", v)
	}
	if v, ok := filters["code"]; ok && v != "" {
		query = query.Where("code LIKE ?", "%"+fmt.Sprint(v)+"%")
	}
	if v, ok := filters["name"]; ok && v != "" {
		query = query.Where("name LIKE ?", "%"+fmt.Sprint(v)+"%")
	}
	if v, ok := filters["type"]; ok && v != "" {
		query = query.Where("type = ?", v)
	}
	if err := query.Order("contract_id desc").Find(&list).Error; err != nil {
		return nil, err
	}

	projectMap := make(map[int]string)
	var projects []models.Project
	if err := db.Find(&projects).Error; err == nil {
		for _, p := range projects {
			projectMap[p.ProjectId] = p.Name
		}
	}

	rows := make([][]interface{}, 0, len(list))
	for _, item := range list {
		rows = append(rows, []interface{}{
			item.ProjectId,
			projectMap[item.ProjectId],
			item.Code,
			item.Name,
			item.Type,
			item.Amount,
			item.PaidAmount,
			item.RemainAmount,
			item.PayRatio,
			item.WarrantyAmount,
			item.WarrantyDate,
			item.SignDate,
		})
	}
	return rows, nil
}

func (e *Contract) ExportContracts(filters map[string]interface{}) (*bytes.Buffer, error) {
	rows, err := exportContractsToRows(e.Orm, filters)
	if err != nil {
		return nil, err
	}
	f, err := newExcelFile("合同台账", []string{"项目ID", "项目名称", "合同编号", "合同名称", "合同类型", "合同总价", "累计已付", "剩余未付", "支付比例", "质保金额", "质保到期日", "签约日期"}, rows)
	if err != nil {
		return nil, err
	}
	return bufferFromExcel(f)
}
