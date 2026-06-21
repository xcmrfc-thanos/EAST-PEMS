package models

import common "east-pems/common/models"

type Progress struct {
	ProgressId    int     `json:"progressId" gorm:"primaryKey;autoIncrement;comment:进度编码"`
	ProjectId     int     `json:"projectId" gorm:"index;comment:所属项目"`
	Stage         string  `json:"stage" gorm:"size:64;index;comment:进度阶段"`
	Percent       float64 `json:"percent" gorm:"type:decimal(8,2);default:0;comment:完成百分比"`
	RecordDate    string  `json:"recordDate" gorm:"size:32;index;comment:记录日期"`
	DelayReason   string  `json:"delayReason" gorm:"size:500;comment:延期原因"`
	SiteIssue     string  `json:"siteIssue" gorm:"size:500;comment:现场问题"`
	RectifyRecord string  `json:"rectifyRecord" gorm:"size:500;comment:整改记录"`
	Remark        string  `json:"remark" gorm:"size:500;comment:备注"`
	common.ControlBy
	common.ModelTime
}

func (*Progress) TableName() string {
	return "progress"
}

func (e *Progress) Generate() common.ActiveRecord {
	o := *e
	return &o
}

func (e *Progress) GetId() interface{} {
	return e.ProgressId
}
