package dto

import (
	"east-pems/app/project/models"
	cdto "east-pems/common/dto"
	common "east-pems/common/models"
)

type PaymentGetPageReq struct {
	cdto.Pagination `search:"-"`
	ProjectId       int    `form:"projectId" search:"type:exact;column:project_id;table:payment" comment:"所属项目"`
	ContractId      int    `form:"contractId" search:"type:exact;column:contract_id;table:payment" comment:"关联合同"`
	PayDate         string `form:"payDate" search:"type:contains;column:pay_date;table:payment" comment:"支付日期"`
}

func (m *PaymentGetPageReq) GetNeedSearch() interface{} { return *m }

type PaymentInsertReq struct {
	PaymentId     int     `json:"paymentId"`
	ProjectId     int     `json:"projectId" vd:"$>0"`
	ContractId    int     `json:"contractId" vd:"$>0"`
	BatchNo       string  `json:"batchNo"`
	PayDate       string  `json:"payDate" vd:"len($)>0"`
	ApplyAmount   float64 `json:"applyAmount" vd:"$>=0"`
	Amount        float64 `json:"amount" vd:"$>0; msg:'支付金额必须大于0'"`
	InvoiceNo     string  `json:"invoiceNo"`
	InvoiceAmount float64 `json:"invoiceAmount"`
	VoucherPath   string  `json:"voucherPath"`
	Remark        string  `json:"remark"`
	common.ControlBy
}

func (s *PaymentInsertReq) Generate(model *models.Payment) {
	if s.PaymentId != 0 {
		model.PaymentId = s.PaymentId
	}
	model.ProjectId = s.ProjectId
	model.ContractId = s.ContractId
	model.BatchNo = s.BatchNo
	model.PayDate = s.PayDate
	model.ApplyAmount = s.ApplyAmount
	model.Amount = s.Amount
	model.InvoiceNo = s.InvoiceNo
	model.InvoiceAmount = s.InvoiceAmount
	model.VoucherPath = s.VoucherPath
	model.Remark = s.Remark
	model.CreateBy = s.CreateBy
}

func (s *PaymentInsertReq) GetId() interface{} { return s.PaymentId }

type PaymentUpdateReq struct {
	PaymentInsertReq
}

func (s *PaymentUpdateReq) Generate(model *models.Payment) { s.PaymentInsertReq.Generate(model) }
func (s *PaymentUpdateReq) GetId() interface{}             { return s.PaymentId }

type PaymentById struct {
	cdto.ObjectById
	common.ControlBy
}

func (s *PaymentById) GetId() interface{} {
	if len(s.Ids) > 0 {
		s.Ids = append(s.Ids, s.Id)
		return s.Ids
	}
	return s.Id
}
