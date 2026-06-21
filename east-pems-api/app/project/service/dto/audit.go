package dto

import (
	"east-pems/app/project/models"
	cdto "east-pems/common/dto"
	common "east-pems/common/models"
)

type AuditGetPageReq struct {
	cdto.Pagination `search:"-"`
	ProjectId       int    `form:"projectId" search:"type:exact;column:project_id;table:audit" comment:"所属项目"`
	ContractId      int    `form:"contractId" search:"type:exact;column:contract_id;table:audit" comment:"关联合同"`
	BatchNo         string `form:"batchNo" search:"type:contains;column:batch_no;table:audit" comment:"审计批次"`
	AuditDate       string `form:"auditDate" search:"type:contains;column:audit_date;table:audit" comment:"审计日期"`
}

func (m *AuditGetPageReq) GetNeedSearch() interface{} { return *m }

type AuditInsertReq struct {
	AuditId       int     `json:"auditId"`
	ProjectId     int     `json:"projectId" vd:"$>0"`
	ContractId    int     `json:"contractId"`
	BatchNo       string  `json:"batchNo"`
	AuditDate     string  `json:"auditDate" vd:"len($)>0"`
	AuditAmount   float64 `json:"auditAmount" vd:"$>=0"`
	InvoiceAmount float64 `json:"invoiceAmount" vd:"$>=0"`
	PaidAmount    float64 `json:"paidAmount" vd:"$>=0"`
	Remark        string  `json:"remark"`
	common.ControlBy
}

func (s *AuditInsertReq) Generate(model *models.Audit) {
	if s.AuditId != 0 {
		model.AuditId = s.AuditId
	}
	model.ProjectId = s.ProjectId
	model.ContractId = s.ContractId
	model.BatchNo = s.BatchNo
	model.AuditDate = s.AuditDate
	model.AuditAmount = s.AuditAmount
	model.InvoiceAmount = s.InvoiceAmount
	model.PaidAmount = s.PaidAmount
	model.Remark = s.Remark
	model.CreateBy = s.CreateBy
}

func (s *AuditInsertReq) GetId() interface{} { return s.AuditId }

type AuditUpdateReq struct {
	AuditInsertReq
}

func (s *AuditUpdateReq) Generate(model *models.Audit) { s.AuditInsertReq.Generate(model) }
func (s *AuditUpdateReq) GetId() interface{}           { return s.AuditId }

type AuditById struct {
	cdto.ObjectById
	common.ControlBy
}

func (s *AuditById) GetId() interface{} {
	if len(s.Ids) > 0 {
		s.Ids = append(s.Ids, s.Id)
		return s.Ids
	}
	return s.Id
}
