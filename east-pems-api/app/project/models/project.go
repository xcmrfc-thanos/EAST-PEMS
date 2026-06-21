package models

import common "east-pems/common/models"

type Project struct {
	ProjectId  int     `json:"projectId" gorm:"primaryKey;autoIncrement;comment:项目编码"`
	Code       string  `json:"code" gorm:"size:64;index;comment:项目编号"`
	Name       string  `json:"name" gorm:"size:255;index;comment:项目名称"`
	Category   string  `json:"category" gorm:"size:64;comment:工程类型"`
	Status     string  `json:"status" gorm:"size:64;index;comment:工程状态"`
	PartyA     string  `json:"partyA" gorm:"size:255;comment:建设单位"`
	PartyB     string  `json:"partyB" gorm:"size:255;comment:施工单位"`
	Supervisor string  `json:"supervisor" gorm:"size:255;comment:监理单位"`
	Designer   string  `json:"designer" gorm:"size:255;comment:设计单位"`
	Address    string  `json:"address" gorm:"size:255;comment:项目地址"`
	Manager    string  `json:"manager" gorm:"size:128;comment:负责人"`
	Phone      string  `json:"phone" gorm:"size:32;comment:联系电话"`
	Budget     float64 `json:"budget" gorm:"type:decimal(18,2);default:0;comment:总预算金额"`
	StartDate  string  `json:"startDate" gorm:"size:32;comment:计划开始日期"`
	EndDate    string  `json:"endDate" gorm:"size:32;comment:计划结束日期"`
	RecordNo   string  `json:"recordNo" gorm:"size:128;comment:备案编号"`
	RecordDate string  `json:"recordDate" gorm:"size:32;comment:备案日期"`
	Remark     string  `json:"remark" gorm:"size:500;comment:备注"`
	common.ControlBy
	common.ModelTime
}

func (*Project) TableName() string {
	return "project"
}

func (e *Project) Generate() common.ActiveRecord {
	o := *e
	return &o
}

func (e *Project) GetId() interface{} {
	return e.ProjectId
}
