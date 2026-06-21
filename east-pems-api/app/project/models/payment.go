package models

import common "east-pems/common/models"

type Payment struct {
	PaymentId     int     `json:"paymentId" gorm:"primaryKey;autoIncrement;comment:支付编码"`
	ProjectId     int     `json:"projectId" gorm:"index;comment:所属项目"`
	ContractId    int     `json:"contractId" gorm:"index;comment:关联合同"`
	BatchNo       string  `json:"batchNo" gorm:"size:64;comment:支付批次"`
	PayDate       string  `json:"payDate" gorm:"size:32;index;comment:支付日期"`
	ApplyAmount   float64 `json:"applyAmount" gorm:"type:decimal(18,2);default:0;comment:本次申请金额"`
	Amount        float64 `json:"amount" gorm:"type:decimal(18,2);comment:本次支付金额"`
	InvoiceNo     string  `json:"invoiceNo" gorm:"size:128;comment:发票编号"`
	InvoiceAmount float64 `json:"invoiceAmount" gorm:"type:decimal(18,2);default:0;comment:发票金额"`
	VoucherPath   string  `json:"voucherPath" gorm:"size:500;comment:付款凭证"`
	Remark        string  `json:"remark" gorm:"size:500;comment:备注"`
	common.ControlBy
	common.ModelTime
}

func (*Payment) TableName() string {
	return "payment"
}

func (e *Payment) Generate() common.ActiveRecord {
	o := *e
	return &o
}

func (e *Payment) GetId() interface{} {
	return e.PaymentId
}
