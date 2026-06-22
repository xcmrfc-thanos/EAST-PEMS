package dto

import (
	"east-pems/app/project/models"
	cdto "east-pems/common/dto"
	common "east-pems/common/models"
)

type ProjectGetPageReq struct {
	cdto.Pagination `search:"-"`
	Code            string `form:"code" search:"type:contains;column:code;table:project" comment:"项目编号"`
	Name            string `form:"name" search:"type:contains;column:name;table:project" comment:"项目名称"`
	Category        string `form:"category" search:"type:exact;column:category;table:project" comment:"工程类型"`
	Status          string `form:"status" search:"type:exact;column:status;table:project" comment:"工程状态"`
	Manager         string `form:"manager" search:"type:contains;column:manager;table:project" comment:"负责人"`
}

func (m *ProjectGetPageReq) GetNeedSearch() interface{} { return *m }

type ProjectInsertReq struct {
	ProjectId  int     `json:"projectId"`
	Code       string  `json:"code"`
	Name       string  `json:"name" vd:"len($)>0"`
	Category   string  `json:"category"`
	Status     string  `json:"status" vd:"len($)>0"`
	PartyA     string  `json:"partyA"`
	PartyB     string  `json:"partyB"`
	Supervisor string  `json:"supervisor"`
	Designer   string  `json:"designer"`
	Address    string  `json:"address"`
	Manager    string  `json:"manager"`
	Phone      string  `json:"phone"`
	Budget     float64 `json:"budget" vd:"$>=0"`
	StartDate  string  `json:"startDate"`
	EndDate    string  `json:"endDate"`
	RecordNo   string  `json:"recordNo"`
	RecordDate string  `json:"recordDate"`
	Remark     string  `json:"remark"`
	common.ControlBy
}

func (s *ProjectInsertReq) Generate(model *models.Project) {
	if s.ProjectId != 0 {
		model.ProjectId = s.ProjectId
	}
	model.Code = s.Code
	model.Name = s.Name
	model.Category = s.Category
	model.Status = s.Status
	model.PartyA = s.PartyA
	model.PartyB = s.PartyB
	model.Supervisor = s.Supervisor
	model.Designer = s.Designer
	model.Address = s.Address
	model.Manager = s.Manager
	model.Phone = s.Phone
	model.Budget = s.Budget
	model.StartDate = s.StartDate
	model.EndDate = s.EndDate
	model.RecordNo = s.RecordNo
	model.RecordDate = s.RecordDate
	model.Remark = s.Remark
	model.CreateBy = s.CreateBy
}

func (s *ProjectInsertReq) GetId() interface{} { return s.ProjectId }

type ProjectUpdateReq struct {
	ProjectInsertReq
}

func (s *ProjectUpdateReq) Generate(model *models.Project) {
	s.ProjectInsertReq.Generate(model)
}

func (s *ProjectUpdateReq) GetId() interface{} { return s.ProjectId }

type ProjectById struct {
	cdto.ObjectById
	common.ControlBy
}

func (s *ProjectById) GetId() interface{} {
	if len(s.Ids) > 0 {
		s.Ids = append(s.Ids, s.Id)
		return s.Ids
	}
	return s.Id
}
