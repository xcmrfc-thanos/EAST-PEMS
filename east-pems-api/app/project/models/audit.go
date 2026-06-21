package models

import common "east-pems/common/models"

type Audit struct {
	AuditId      int     `json:"auditId" gorm:"primaryKey;autoIncrement;comment:审计编码"`
	ProjectId    int     `json:"projectId" gorm:"index;comment:所属项目"`
	ContractId   int     `json:"contractId" gorm:"index;comment:关联合同"`
	BatchNo      string  `json:"batchNo" gorm:"size:64;comment:审计批次"`
	AuditDate    string  `json:"auditDate" gorm:"size:32;index;comment:审计日期"`
	AuditAmount  float64 `json:"auditAmount" gorm:"type:decimal(18,2);default:0;comment:审计金额"`
	InvoiceAmount float64 `json:"invoiceAmount" gorm:"type:decimal(18,2);default:0;comment:开票金额"`
	PaidAmount   float64 `json:"paidAmount" gorm:"type:decimal(18,2);default:0;comment:已支付金额"`
	Remark       string  `json:"remark" gorm:"size:500;comment:备注"`
	common.ControlBy
	common.ModelTime
}

func (*Audit) TableName() string {
	return "audit"
}

func (e *Audit) Generate() common.ActiveRecord {
	o := *e
	return &o
}

func (e *Audit) GetId() interface{} {
	return e.AuditId
}
