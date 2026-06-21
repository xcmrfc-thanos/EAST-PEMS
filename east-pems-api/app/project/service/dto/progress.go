package dto

import (
	"east-pems/app/project/models"
	cdto "east-pems/common/dto"
	common "east-pems/common/models"
)

type ProgressGetPageReq struct {
	cdto.Pagination `search:"-"`
	ProjectId       int    `form:"projectId" search:"type:exact;column:project_id;table:progress" comment:"所属项目"`
	Stage           string `form:"stage" search:"type:contains;column:stage;table:progress" comment:"进度阶段"`
	RecordDate      string `form:"recordDate" search:"type:contains;column:record_date;table:progress" comment:"记录日期"`
}

func (m *ProgressGetPageReq) GetNeedSearch() interface{} { return *m }

type ProgressInsertReq struct {
	ProgressId    int     `json:"progressId"`
	ProjectId     int     `json:"projectId" vd:"$>0"`
	Stage         string  `json:"stage" vd:"len($)>0"`
	Percent       float64 `json:"percent"`
	RecordDate    string  `json:"recordDate"`
	DelayReason   string  `json:"delayReason"`
	SiteIssue     string  `json:"siteIssue"`
	RectifyRecord string  `json:"rectifyRecord"`
	Remark        string  `json:"remark"`
	common.ControlBy
}

func (s *ProgressInsertReq) Generate(model *models.Progress) {
	if s.ProgressId != 0 {
		model.ProgressId = s.ProgressId
	}
	model.ProjectId = s.ProjectId
	model.Stage = s.Stage
	model.Percent = s.Percent
	model.RecordDate = s.RecordDate
	model.DelayReason = s.DelayReason
	model.SiteIssue = s.SiteIssue
	model.RectifyRecord = s.RectifyRecord
	model.Remark = s.Remark
	model.CreateBy = s.CreateBy
}

func (s *ProgressInsertReq) GetId() interface{} { return s.ProgressId }

type ProgressUpdateReq struct {
	ProgressInsertReq
}

func (s *ProgressUpdateReq) Generate(model *models.Progress) {
	s.ProgressInsertReq.Generate(model)
}

func (s *ProgressUpdateReq) GetId() interface{} { return s.ProgressId }

type ProgressById struct {
	cdto.ObjectById
	common.ControlBy
}

func (s *ProgressById) GetId() interface{} {
	if len(s.Ids) > 0 {
		s.Ids = append(s.Ids, s.Id)
		return s.Ids
	}
	return s.Id
}
