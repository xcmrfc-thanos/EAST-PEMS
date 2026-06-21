package models

import common "east-pems/common/models"

type Attachment struct {
	AttachmentId int    `json:"attachmentId" gorm:"primaryKey;autoIncrement;comment:附件编码"`
	ProjectId    int    `json:"projectId" gorm:"index;comment:所属项目"`
	ContractId   int    `json:"contractId" gorm:"index;comment:关联合同"`
	PaymentId    int    `json:"paymentId" gorm:"index;comment:关联支付"`
	AuditId      int    `json:"auditId" gorm:"index;comment:关联审计"`
	Category     string `json:"category" gorm:"size:64;index;comment:资料分类"`
	FileName     string `json:"fileName" gorm:"size:255;comment:文件名"`
	FilePath     string `json:"filePath" gorm:"size:500;comment:文件路径"`
	FileSize     int64  `json:"fileSize" gorm:"default:0;comment:文件大小"`
	MimeType     string `json:"mimeType" gorm:"size:128;comment:文件类型"`
	Remark       string `json:"remark" gorm:"size:500;comment:备注"`
	common.ControlBy
	common.ModelTime
}

func (*Attachment) TableName() string {
	return "attachment"
}

func (e *Attachment) Generate() common.ActiveRecord {
	o := *e
	return &o
}

func (e *Attachment) GetId() interface{} {
	return e.AttachmentId
}
