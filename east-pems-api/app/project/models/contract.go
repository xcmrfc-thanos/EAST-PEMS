package models

import common "east-pems/common/models"

type Contract struct {
	ContractId     int     `json:"contractId" gorm:"primaryKey;autoIncrement;comment:合同编码"`
	ProjectId      int     `json:"projectId" gorm:"index;comment:所属项目"`
	Code           string  `json:"code" gorm:"size:64;index;comment:合同编号"`
	Name           string  `json:"name" gorm:"size:255;index;comment:合同名称"`
	Type           string  `json:"type" gorm:"size:64;index;comment:合同类型"`
	PartyA         string  `json:"partyA" gorm:"size:255;comment:签约甲方"`
	PartyB         string  `json:"partyB" gorm:"size:255;comment:签约乙方"`
	SignDate       string  `json:"signDate" gorm:"size:32;comment:签约日期"`
	Amount         float64 `json:"amount" gorm:"type:decimal(18,2);default:0;comment:合同总价"`
	PaidAmount     float64 `json:"paidAmount" gorm:"type:decimal(18,2);default:0;comment:累计已付"`
	RemainAmount   float64 `json:"remainAmount" gorm:"type:decimal(18,2);default:0;comment:剩余未付"`
	PayRatio       float64 `json:"payRatio" gorm:"type:decimal(8,2);default:0;comment:支付比例"`
	WarrantyAmount float64 `json:"warrantyAmount" gorm:"type:decimal(18,2);default:0;comment:质保金额"`
	WarrantyDate   string  `json:"warrantyDate" gorm:"size:32;comment:质保到期日"`
	PayTerms       string  `json:"payTerms" gorm:"size:1000;comment:付款节点说明"`
	FilePath       string  `json:"filePath" gorm:"size:500;comment:合同附件"`
	Remark         string  `json:"remark" gorm:"size:500;comment:备注"`
	common.ControlBy
	common.ModelTime
}

func (*Contract) TableName() string {
	return "contract"
}

func (e *Contract) Generate() common.ActiveRecord {
	o := *e
	return &o
}

func (e *Contract) GetId() interface{} {
	return e.ContractId
}
