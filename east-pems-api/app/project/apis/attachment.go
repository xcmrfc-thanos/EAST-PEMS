package apis

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/sdk/api"
	"github.com/go-admin-team/go-admin-core/sdk/pkg/jwtauth/user"
	_ "github.com/go-admin-team/go-admin-core/sdk/pkg/response"
	"github.com/go-admin-team/go-admin-core/sdk/pkg/utils"
	"github.com/google/uuid"

	"east-pems/app/project/models"
	"east-pems/app/project/service"
	"east-pems/app/project/service/dto"
	"east-pems/common/actions"
	"east-pems/common/storage"
)

type Attachment struct {
	api.Api
}

func (e Attachment) GetPage(c *gin.Context) {
	s := service.Attachment{}
	req := dto.AttachmentGetPageReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	p := actions.GetPermissionFromContext(c)
	list := make([]models.Attachment, 0)
	var count int64
	if err = s.GetPage(&req, p, &list, &count); err != nil {
		e.Error(http.StatusInternalServerError, err, "查询失败")
		return
	}
	e.PageOK(list, int(count), req.GetPageIndex(), req.GetPageSize(), "查询成功")
}

func (e Attachment) Get(c *gin.Context) {
	s := service.Attachment{}
	req := dto.AttachmentById{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, nil).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	var object models.Attachment
	p := actions.GetPermissionFromContext(c)
	if err = s.Get(&req, p, &object); err != nil {
		e.Error(http.StatusUnprocessableEntity, err, "查询失败")
		return
	}
	e.OK(object, "查询成功")
}

func (e Attachment) Insert(c *gin.Context) {
	s := service.Attachment{}
	req := dto.AttachmentInsertReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	req.SetCreateBy(user.GetUserId(c))
	if err = s.Insert(&req); err != nil {
		e.Error(http.StatusInternalServerError, err, "创建失败")
		return
	}
	e.OK(req.GetId(), "创建成功")
}

func (e Attachment) Upload(c *gin.Context) {
	s := service.Attachment{}
	err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}

	projectID, err := strconv.Atoi(c.PostForm("projectId"))
	if err != nil || projectID <= 0 {
		e.Error(http.StatusBadRequest, err, "项目ID非法")
		return
	}

	req := dto.AttachmentInsertReq{
		ProjectId:  projectID,
		Category:   c.PostForm("category"),
		Remark:     c.PostForm("remark"),
		ContractId: mustAtoi(c.PostForm("contractId")),
		PaymentId:  mustAtoi(c.PostForm("paymentId")),
		AuditId:    mustAtoi(c.PostForm("auditId")),
	}

	file, fileHeaderErr := c.FormFile("file")
	if fileHeaderErr != nil {
		e.Error(http.StatusBadRequest, fileHeaderErr, "请选择上传文件")
		return
	}

	_, savedPath, fileSize, saveErr := saveAttachmentFile(c, projectID, file)
	if saveErr != nil {
		e.Error(http.StatusInternalServerError, saveErr, "文件保存失败")
		return
	}

	req.FileName = file.Filename
	req.MimeType = file.Header.Get("Content-Type")
	req.FilePath = savedPath
	req.FileSize = fileSize
	req.SetCreateBy(user.GetUserId(c))

	if err := s.Insert(&req); err != nil {
		e.Error(http.StatusInternalServerError, err, "附件保存失败")
		return
	}
	e.OK(gin.H{
		"filePath":     req.FilePath,
		"url":          buildPublicFileURL(c, req.FilePath),
		"downloadUrl":   buildDownloadURL(c, req.AttachmentId),
		"fileName":     req.FileName,
		"attachmentId": req.GetId(),
	}, "上传成功")
}

// UploadChunkInit 初始化分片上传会话，返回 uploadId 与已上传分片（断点续传）。
func (e Attachment) UploadChunkInit(c *gin.Context) {
	e.MakeContext(c)
	req := dto.AttachmentChunkInitReq{}
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	if req.TotalChunks <= 0 || req.FileSize <= 0 || req.ProjectId <= 0 {
		e.Error(http.StatusBadRequest, fmt.Errorf("invalid params"), "参数非法")
		return
	}

	uploadID := storage.UploadIDFromFingerprint(req.Fingerprint)
	if meta, ok := storage.LoadChunkSessionMeta(uploadID); ok {
		if meta.FileSize != req.FileSize || meta.TotalChunks != req.TotalChunks || meta.ProjectId != req.ProjectId {
			_ = storage.RemoveChunkSession(uploadID)
		}
	}

	sessionMeta := storage.ChunkSessionMeta{
		Fingerprint: req.Fingerprint,
		FileName:    req.FileName,
		FileSize:    req.FileSize,
		TotalChunks: req.TotalChunks,
		ProjectId:   req.ProjectId,
	}
	if err := storage.SaveChunkSessionMeta(uploadID, sessionMeta); err != nil {
		e.Error(http.StatusInternalServerError, err, "初始化上传失败")
		return
	}

	uploadedChunks, err := storage.ListValidUploadedChunks(uploadID, req.TotalChunks, req.FileSize)
	if err != nil {
		e.Error(http.StatusInternalServerError, err, "查询分片状态失败")
		return
	}

	e.OK(gin.H{
		"uploadId":        uploadID,
		"uploadedChunks":  uploadedChunks,
		"resumed":         len(uploadedChunks) > 0,
		"uploadedCount":   len(uploadedChunks),
		"totalChunks":     req.TotalChunks,
	}, "初始化成功")
}

// UploadChunk 接收单个分片（大文件分片上传）。
func (e Attachment) UploadChunk(c *gin.Context) {
	e.MakeContext(c)
	uploadID := strings.TrimSpace(c.PostForm("uploadId"))
	if !storage.IsValidUploadID(uploadID) {
		e.Error(http.StatusBadRequest, fmt.Errorf("invalid uploadId"), "uploadId 非法")
		return
	}
	chunkIndex, err := strconv.Atoi(c.PostForm("chunkIndex"))
	if err != nil || chunkIndex < 0 {
		e.Error(http.StatusBadRequest, err, "分片序号非法")
		return
	}
	totalChunks, err := strconv.Atoi(c.PostForm("totalChunks"))
	if err != nil || totalChunks <= 0 || chunkIndex >= totalChunks {
		e.Error(http.StatusBadRequest, err, "分片总数非法")
		return
	}
	projectID, err := strconv.Atoi(c.PostForm("projectId"))
	if err != nil || projectID <= 0 {
		e.Error(http.StatusBadRequest, err, "项目ID非法")
		return
	}

	file, fileErr := c.FormFile("chunk")
	if fileErr != nil {
		e.Error(http.StatusBadRequest, fileErr, "请选择分片文件")
		return
	}
	src, openErr := file.Open()
	if openErr != nil {
		e.Error(http.StatusInternalServerError, openErr, "读取分片失败")
		return
	}
	defer src.Close()

	if saveErr := storage.SaveChunkPart(uploadID, chunkIndex, src); saveErr != nil {
		e.Error(http.StatusInternalServerError, saveErr, "分片保存失败")
		return
	}
	fileSize, _ := strconv.ParseInt(c.PostForm("fileSize"), 10, 64)
	_ = storage.SaveChunkSessionMeta(uploadID, storage.ChunkSessionMeta{
		FileName:    c.PostForm("fileName"),
		FileSize:    fileSize,
		TotalChunks: totalChunks,
		ProjectId:   projectID,
	})
	e.OK(gin.H{
		"uploadId":    uploadID,
		"chunkIndex":  chunkIndex,
		"totalChunks": totalChunks,
		"projectId":   projectID,
	}, "分片上传成功")
}

// UploadMerge 合并分片并写入附件表。
func (e Attachment) UploadMerge(c *gin.Context) {
	s := service.Attachment{}
	req := dto.AttachmentChunkMergeReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	if !storage.IsValidUploadID(req.UploadId) {
		e.Error(http.StatusBadRequest, fmt.Errorf("invalid uploadId"), "uploadId 非法")
		return
	}
	if req.TotalChunks <= 0 {
		e.Error(http.StatusBadRequest, fmt.Errorf("invalid totalChunks"), "分片总数非法")
		return
	}

	ext := filepath.Ext(req.FileName)
	storedName := fmt.Sprintf("%d_%s%s", req.ProjectId, uuid.New().String(), ext)
	diskPath := filepath.Join(storage.AttachmentProjectDir(req.ProjectId), storedName)
	urlPath := storage.AttachmentURLPath(req.ProjectId, storedName)

	if mergeErr := storage.MergeChunkParts(req.UploadId, req.TotalChunks, diskPath, req.FileSize); mergeErr != nil {
		e.Error(http.StatusInternalServerError, mergeErr, "分片合并失败")
		return
	}

	insertReq := dto.AttachmentInsertReq{
		ProjectId:  req.ProjectId,
		Category:   req.Category,
		Remark:     req.Remark,
		ContractId: req.ContractId,
		PaymentId:  req.PaymentId,
		AuditId:    req.AuditId,
		FileName:   req.FileName,
		FilePath:   urlPath,
		FileSize:   req.FileSize,
		MimeType:   req.MimeType,
	}
	insertReq.SetCreateBy(user.GetUserId(c))

	p := actions.GetPermissionFromContext(c)
	if req.AttachmentId > 0 {
		var current models.Attachment
		byId := dto.AttachmentById{}
		byId.Id = req.AttachmentId
		if err = s.Get(&byId, p, &current); err != nil {
			_ = os.Remove(diskPath)
			e.Error(http.StatusUnprocessableEntity, err, "附件不存在")
			return
		}
		oldPath := current.FilePath
		updateReq := dto.AttachmentUpdateReq{}
		updateReq.AttachmentId = req.AttachmentId
		updateReq.ProjectId = req.ProjectId
		updateReq.Category = req.Category
		updateReq.Remark = req.Remark
		updateReq.ContractId = req.ContractId
		updateReq.PaymentId = req.PaymentId
		updateReq.AuditId = req.AuditId
		updateReq.FileName = req.FileName
		updateReq.FilePath = urlPath
		updateReq.FileSize = req.FileSize
		updateReq.MimeType = req.MimeType
		updateReq.SetUpdateBy(user.GetUserId(c))
		if err = s.Update(&updateReq, p); err != nil {
			_ = os.Remove(diskPath)
			e.Error(http.StatusInternalServerError, err, "附件更新失败")
			return
		}
		if oldPath != "" && oldPath != urlPath {
			_ = removeAttachmentFile(oldPath)
		}
		e.OK(gin.H{
			"filePath":     urlPath,
			"url":          buildPublicFileURL(c, urlPath),
			"downloadUrl":  buildDownloadURL(c, req.AttachmentId),
			"fileName":     req.FileName,
			"attachmentId": req.AttachmentId,
		}, "上传成功")
		return
	}

	if err = s.Insert(&insertReq); err != nil {
		_ = os.Remove(diskPath)
		e.Error(http.StatusInternalServerError, err, "附件保存失败")
		return
	}
	e.OK(gin.H{
		"filePath":     insertReq.FilePath,
		"url":          buildPublicFileURL(c, insertReq.FilePath),
		"downloadUrl":  buildDownloadURL(c, insertReq.AttachmentId),
		"fileName":     insertReq.FileName,
		"attachmentId": insertReq.GetId(),
	}, "上传成功")
}

func (e Attachment) Preview(c *gin.Context) {
	s := service.Attachment{}
	req := dto.AttachmentById{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, nil).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	var object models.Attachment
	p := actions.GetPermissionFromContext(c)
	if err = s.Get(&req, p, &object); err != nil {
		e.Error(http.StatusUnprocessableEntity, err, "查询失败")
		return
	}
	e.OK(gin.H{
		"attachmentId": object.AttachmentId,
		"fileName":     object.FileName,
		"filePath":     object.FilePath,
		"url":          buildPublicFileURL(c, object.FilePath),
		"downloadUrl":   buildDownloadURL(c, object.AttachmentId),
	}, "查询成功")
}

func buildPublicFileURL(c *gin.Context, filePath string) string {
	if filePath == "" {
		return ""
	}
	if strings.HasPrefix(filePath, "http://") || strings.HasPrefix(filePath, "https://") {
		return filePath
	}

	scheme := c.Request.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		if c.Request.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}

	host := c.Request.Header.Get("X-Forwarded-Host")
	if host == "" {
		host = c.Request.Host
	}
	if host == "" {
		return filePath
	}

	return fmt.Sprintf("%s://%s/%s", scheme, host, strings.TrimLeft(filePath, "/"))
}

func buildDownloadURL(c *gin.Context, attachmentID int) string {
	if attachmentID <= 0 {
		return ""
	}
	return fmt.Sprintf("/api/v1/attachment/%d/download", attachmentID)
}

func mustAtoi(val string) int {
	if val == "" {
		return 0
	}
	n, _ := strconv.Atoi(val)
	return n
}

func (e Attachment) Update(c *gin.Context) {
	s := service.Attachment{}
	err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}

	req := dto.AttachmentUpdateReq{}
	if ct := c.ContentType(); strings.HasPrefix(ct, "multipart/form-data") {
		req.AttachmentId = mustAtoi(c.PostForm("attachmentId"))
		req.ProjectId = mustAtoi(c.PostForm("projectId"))
		req.ContractId = mustAtoi(c.PostForm("contractId"))
		req.PaymentId = mustAtoi(c.PostForm("paymentId"))
		req.AuditId = mustAtoi(c.PostForm("auditId"))
		req.Category = c.PostForm("category")
		req.Remark = c.PostForm("remark")
	} else {
		if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).Errors; err != nil {
			e.Error(http.StatusBadRequest, err, err.Error())
			return
		}
	}

	if req.AttachmentId <= 0 {
		e.Error(http.StatusBadRequest, fmt.Errorf("invalid attachment id"), "附件ID非法")
		return
	}

	p := actions.GetPermissionFromContext(c)
	var current models.Attachment
	byId := dto.AttachmentById{}
	byId.Id = req.AttachmentId
	if err := s.Get(&byId, p, &current); err != nil {
		e.Error(http.StatusUnprocessableEntity, err, "查询失败")
		return
	}

	newFile, fileErr := c.FormFile("file")
	hasNewFile := fileErr == nil && newFile != nil
	newFilePath := current.FilePath
	oldFilePath := current.FilePath
	if hasNewFile {
		_, savedPath, fileSize, saveErr := saveAttachmentFile(c, req.ProjectId, newFile)
		if saveErr != nil {
			e.Error(http.StatusInternalServerError, saveErr, "文件保存失败")
			return
		}
		req.FileName = newFile.Filename
		req.FilePath = savedPath
		req.FileSize = fileSize
		req.MimeType = newFile.Header.Get("Content-Type")
		newFilePath = savedPath
	} else {
		req.FileName = current.FileName
		req.FilePath = current.FilePath
		req.FileSize = current.FileSize
		req.MimeType = current.MimeType
	}

	req.SetUpdateBy(user.GetUserId(c))
	if err := s.Update(&req, p); err != nil {
		if hasNewFile {
			_ = removeAttachmentFile(newFilePath)
		}
		e.Error(http.StatusInternalServerError, err, "更新失败")
		return
	}
	if hasNewFile && oldFilePath != "" && oldFilePath != newFilePath {
		_ = removeAttachmentFile(oldFilePath)
	}
	e.OK(req.GetId(), "更新成功")
}

func (e Attachment) Download(c *gin.Context) {
	s := service.Attachment{}
	req := dto.AttachmentById{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, nil).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	var object models.Attachment
	p := actions.GetPermissionFromContext(c)
	if err = s.Get(&req, p, &object); err != nil {
		e.Error(http.StatusUnprocessableEntity, err, "查询失败")
		return
	}

	filePath := storage.ResolveAttachmentDiskPath(object.FilePath)
	if filePath == "" {
		e.Error(http.StatusNotFound, fmt.Errorf("file not found"), "文件不存在")
		return
	}
	if strings.HasPrefix(object.FilePath, "http://") || strings.HasPrefix(object.FilePath, "https://") {
		c.Redirect(http.StatusFound, object.FilePath)
		return
	}
	if _, statErr := os.Stat(filePath); statErr != nil {
		e.Error(http.StatusNotFound, statErr, "文件不存在")
		return
	}

	name := object.FileName
	if name == "" {
		name = filepath.Base(filePath)
	}
	c.Header("Content-Type", mimeTypeOrDefault(object.MimeType))
	c.FileAttachment(filePath, name)
}

// saveAttachmentFile 流式写入附件到 data/files，避免整文件载入内存。
func saveAttachmentFile(c *gin.Context, projectID int, file *multipart.FileHeader) (string, string, int64, error) {
	if projectID <= 0 {
		return "", "", 0, fmt.Errorf("项目ID非法")
	}
	dir := storage.AttachmentProjectDir(projectID)
	if err := utils.IsNotExistMkDir(dir); err != nil {
		return "", "", 0, err
	}
	ext := filepath.Ext(file.Filename)
	fileName := fmt.Sprintf("%d_%s%s", projectID, uuid.New().String(), ext)
	diskPath := filepath.Join(dir, fileName)

	src, err := file.Open()
	if err != nil {
		return "", "", 0, err
	}
	defer src.Close()

	dst, err := os.OpenFile(diskPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		return "", "", 0, err
	}
	defer dst.Close()

	written, err := io.Copy(dst, src)
	if err != nil {
		_ = os.Remove(diskPath)
		return "", "", 0, err
	}

	return fileName, storage.AttachmentURLPath(projectID, fileName), written, nil
}

func removeAttachmentFile(filePath string) error {
	diskPath := storage.ResolveAttachmentDiskPath(filePath)
	if diskPath == "" {
		return nil
	}
	return os.Remove(diskPath)
}

func mimeTypeOrDefault(mimeType string) string {
	if mimeType == "" {
		return "application/octet-stream"
	}
	return mimeType
}

func (e Attachment) Delete(c *gin.Context) {
	s := service.Attachment{}
	req := dto.AttachmentById{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	req.SetUpdateBy(user.GetUserId(c))
	p := actions.GetPermissionFromContext(c)
	if err = s.Remove(&req, p); err != nil {
		e.Error(http.StatusInternalServerError, err, "删除失败")
		return
	}
	e.OK(req.GetId(), "删除成功")
}

// Bind 保存业务单后，将已上传附件与合同/支付/审计记录关联。
func (e Attachment) Bind(c *gin.Context) {
	s := service.Attachment{}
	req := dto.AttachmentBindReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	p := actions.GetPermissionFromContext(c)
	if err = s.BindRelation(&req, p); err != nil {
		e.Error(http.StatusInternalServerError, err, "关联失败")
		return
	}
	e.OK(nil, "关联成功")
}
