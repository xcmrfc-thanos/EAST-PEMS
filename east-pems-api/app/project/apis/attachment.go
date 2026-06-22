package apis

import (
	"fmt"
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

	ext := filepath.Ext(file.Filename)
	if err := utils.IsNotExistMkDir("static/uploadfile/project"); err != nil {
		e.Error(http.StatusInternalServerError, err, "初始化上传目录失败")
		return
	}
	dir := fmt.Sprintf("static/uploadfile/project/%d", projectID)
	if err := utils.IsNotExistMkDir(dir); err != nil {
		e.Error(http.StatusInternalServerError, err, "初始化上传目录失败")
		return
	}

	fileName := fmt.Sprintf("%d_%s%s", projectID, uuid.New().String(), ext)
	fullPath := filepath.ToSlash(filepath.Join(dir, fileName))
	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		e.Error(http.StatusInternalServerError, err, "文件保存失败")
		return
	}

	if info, statErr := os.Stat(fullPath); statErr == nil {
		req.FileSize = info.Size()
	}
	req.FileName = file.Filename
	req.MimeType = file.Header.Get("Content-Type")
	req.FilePath = "/" + fullPath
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

	filePath := strings.TrimPrefix(object.FilePath, "/")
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

func saveAttachmentFile(c *gin.Context, projectID int, file *multipart.FileHeader) (string, string, int64, error) {
	if projectID <= 0 {
		return "", "", 0, fmt.Errorf("项目ID非法")
	}
	if err := utils.IsNotExistMkDir("static/uploadfile/project"); err != nil {
		return "", "", 0, err
	}
	dir := fmt.Sprintf("static/uploadfile/project/%d", projectID)
	if err := utils.IsNotExistMkDir(dir); err != nil {
		return "", "", 0, err
	}
	ext := filepath.Ext(file.Filename)
	fileName := fmt.Sprintf("%d_%s%s", projectID, uuid.New().String(), ext)
	fullPath := filepath.ToSlash(filepath.Join(dir, fileName))
	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		return "", "", 0, err
	}
	size := int64(0)
	if info, statErr := os.Stat(fullPath); statErr == nil {
		size = info.Size()
	}
	return fileName, "/" + fullPath, size, nil
}

func removeAttachmentFile(filePath string) error {
	filePath = strings.TrimPrefix(filePath, "/")
	if filePath == "" {
		return nil
	}
	return os.Remove(filepath.FromSlash(filePath))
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
