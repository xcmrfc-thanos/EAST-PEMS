package dto

import (
	"east-pems/app/project/models"
	cdto "east-pems/common/dto"
	common "east-pems/common/models"
)

type AttachmentGetPageReq struct {
	cdto.Pagination `search:"-"`
	ProjectId       int    `form:"projectId" search:"type:exact;column:project_id;table:attachment" comment:"所属项目"`
	ContractId      int    `form:"contractId" search:"type:exact;column:contract_id;table:attachment" comment:"关联合同"`
	PaymentId       int    `form:"paymentId" search:"type:exact;column:payment_id;table:attachment" comment:"关联支付"`
	AuditId         int    `form:"auditId" search:"type:exact;column:audit_id;table:attachment" comment:"关联审计"`
	Category        string `form:"category" search:"type:exact;column:category;table:attachment" comment:"资料分类"`
}

func (m *AttachmentGetPageReq) GetNeedSearch() interface{} { return *m }

type AttachmentInsertReq struct {
	AttachmentId int    `json:"attachmentId"`
	ProjectId    int    `json:"projectId" vd:"$>0"`
	ContractId   int    `json:"contractId"`
	PaymentId    int    `json:"paymentId"`
	AuditId      int    `json:"auditId"`
	Category     string `json:"category" vd:"len($)>0"`
	FileName     string `json:"fileName" vd:"len($)>0"`
	FilePath     string `json:"filePath" vd:"len($)>0"`
	FileSize     int64  `json:"fileSize"`
	MimeType     string `json:"mimeType"`
	Remark       string `json:"remark"`
	common.ControlBy
}

func (s *AttachmentInsertReq) Generate(model *models.Attachment) {
	if s.AttachmentId != 0 {
		model.AttachmentId = s.AttachmentId
	}
	model.ProjectId = s.ProjectId
	model.ContractId = s.ContractId
	model.PaymentId = s.PaymentId
	model.AuditId = s.AuditId
	model.Category = s.Category
	model.FileName = s.FileName
	model.FilePath = s.FilePath
	model.FileSize = s.FileSize
	model.MimeType = s.MimeType
	model.Remark = s.Remark
	model.CreateBy = s.CreateBy
}

func (s *AttachmentInsertReq) GetId() interface{} { return s.AttachmentId }

type AttachmentUpdateReq struct {
	AttachmentInsertReq
}

func (s *AttachmentUpdateReq) Generate(model *models.Attachment) {
	s.AttachmentInsertReq.Generate(model)
}
func (s *AttachmentUpdateReq) GetId() interface{} { return s.AttachmentId }

type AttachmentById struct {
	cdto.ObjectById
	common.ControlBy
}

func (s *AttachmentById) GetId() interface{} {
	if len(s.Ids) > 0 {
		s.Ids = append(s.Ids, s.Id)
		return s.Ids
	}
	return s.Id
}

type AttachmentBindReq struct {
	ProjectId  int    `json:"projectId" binding:"required"`
	FilePath   string `json:"filePath" binding:"required"`
	ContractId int    `json:"contractId"`
	PaymentId  int    `json:"paymentId"`
	AuditId    int    `json:"auditId"`
}

// AttachmentChunkInitReq 分片上传初始化（断点续传）。
type AttachmentChunkInitReq struct {
	Fingerprint string `json:"fingerprint" binding:"required"`
	FileName    string `json:"fileName" binding:"required"`
	FileSize    int64  `json:"fileSize" binding:"required"`
	TotalChunks int    `json:"totalChunks" binding:"required"`
	ProjectId   int    `json:"projectId" binding:"required"`
}

// AttachmentChunkMergeReq 分片上传合并请求。
type AttachmentChunkMergeReq struct {
	UploadId     string `json:"uploadId" binding:"required"`
	FileName     string `json:"fileName" binding:"required"`
	FileSize     int64  `json:"fileSize" binding:"required"`
	TotalChunks  int    `json:"totalChunks" binding:"required"`
	ProjectId    int    `json:"projectId" binding:"required"`
	Category     string `json:"category" binding:"required"`
	ContractId   int    `json:"contractId"`
	PaymentId    int    `json:"paymentId"`
	AuditId      int    `json:"auditId"`
	Remark       string `json:"remark"`
	MimeType     string `json:"mimeType"`
	AttachmentId int    `json:"attachmentId"`
}
