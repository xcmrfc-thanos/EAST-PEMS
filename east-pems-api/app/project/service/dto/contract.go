package dto

import (
	"east-pems/app/project/models"
	cdto "east-pems/common/dto"
	common "east-pems/common/models"
)

type ContractGetPageReq struct {
	cdto.Pagination `search:"-"`
	ProjectId       int    `form:"projectId" search:"type:exact;column:project_id;table:contract" comment:"所属项目"`
	Code            string `form:"code" search:"type:contains;column:code;table:contract" comment:"合同编号"`
	Name            string `form:"name" search:"type:contains;column:name;table:contract" comment:"合同名称"`
	Type            string `form:"type" search:"type:exact;column:type;table:contract" comment:"合同类型"`
}

func (m *ContractGetPageReq) GetNeedSearch() interface{} { return *m }

type ContractInsertReq struct {
	ContractId     int     `json:"contractId"`
	ProjectId      int     `json:"projectId" vd:"$>0"`
	Code           string  `json:"code"`
	Name           string  `json:"name" vd:"len($)>0"`
	Type           string  `json:"type"`
	PartyA         string  `json:"partyA"`
	PartyB         string  `json:"partyB"`
	SignDate       string  `json:"signDate"`
	Amount         float64 `json:"amount" vd:"$>=0"`
	PaidAmount     float64 `json:"paidAmount" vd:"$>=0"`
	RemainAmount   float64 `json:"remainAmount" vd:"$>=0"`
	PayRatio       float64 `json:"payRatio" vd:"$>=0"`
	WarrantyAmount float64 `json:"warrantyAmount" vd:"$>=0"`
	WarrantyDate   string  `json:"warrantyDate"`
	PayTerms       string  `json:"payTerms"`
	FilePath       string  `json:"filePath"`
	Remark         string  `json:"remark"`
	common.ControlBy
}

func (s *ContractInsertReq) Generate(model *models.Contract) {
	if s.ContractId != 0 {
		model.ContractId = s.ContractId
	}
	model.ProjectId = s.ProjectId
	model.Code = s.Code
	model.Name = s.Name
	model.Type = s.Type
	model.PartyA = s.PartyA
	model.PartyB = s.PartyB
	model.SignDate = s.SignDate
	model.Amount = s.Amount
	model.PaidAmount = s.PaidAmount
	model.RemainAmount = s.RemainAmount
	model.PayRatio = s.PayRatio
	model.WarrantyAmount = s.WarrantyAmount
	model.WarrantyDate = s.WarrantyDate
	model.PayTerms = s.PayTerms
	model.FilePath = s.FilePath
	model.Remark = s.Remark
	model.CreateBy = s.CreateBy
}

func (s *ContractInsertReq) GetId() interface{} { return s.ContractId }

type ContractUpdateReq struct {
	ContractInsertReq
}

func (s *ContractUpdateReq) Generate(model *models.Contract) { s.ContractInsertReq.Generate(model) }
func (s *ContractUpdateReq) GetId() interface{}              { return s.ContractId }

type ContractById struct {
	cdto.ObjectById
	common.ControlBy
}

func (s *ContractById) GetId() interface{} {
	if len(s.Ids) > 0 {
		s.Ids = append(s.Ids, s.Id)
		return s.Ids
	}
	return s.Id
}
