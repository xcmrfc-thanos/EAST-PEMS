package apis

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/sdk/api"
	"github.com/go-admin-team/go-admin-core/sdk/pkg/jwtauth/user"
	_ "github.com/go-admin-team/go-admin-core/sdk/pkg/response"

	"east-pems/app/project/models"
	"east-pems/app/project/service"
	"east-pems/app/project/service/dto"
	"east-pems/common/actions"
)

type Contract struct {
	api.Api
}

func (e Contract) GetPage(c *gin.Context) {
	s := service.Contract{}
	req := dto.ContractGetPageReq{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	p := actions.GetPermissionFromContext(c)
	list := make([]models.Contract, 0)
	var count int64
	if err = s.GetPage(&req, p, &list, &count); err != nil {
		e.Error(http.StatusInternalServerError, err, "查询失败")
		return
	}
	e.PageOK(list, int(count), req.GetPageIndex(), req.GetPageSize(), "查询成功")
}

func (e Contract) Get(c *gin.Context) {
	s := service.Contract{}
	req := dto.ContractById{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, nil).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	var object models.Contract
	p := actions.GetPermissionFromContext(c)
	if err = s.Get(&req, p, &object); err != nil {
		e.Error(http.StatusUnprocessableEntity, err, "查询失败")
		return
	}
	e.OK(object, "查询成功")
}

func (e Contract) Insert(c *gin.Context) {
	s := service.Contract{}
	req := dto.ContractInsertReq{}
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

func (e Contract) Update(c *gin.Context) {
	s := service.Contract{}
	req := dto.ContractUpdateReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	req.SetUpdateBy(user.GetUserId(c))
	p := actions.GetPermissionFromContext(c)
	if err = s.Update(&req, p); err != nil {
		e.Error(http.StatusInternalServerError, err, "更新失败")
		return
	}
	e.OK(req.GetId(), "更新成功")
}

func (e Contract) Delete(c *gin.Context) {
	s := service.Contract{}
	req := dto.ContractById{}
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

func (e Contract) ByProject(c *gin.Context) {
	s := service.Contract{}
	err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	projectID, convErr := strconv.Atoi(c.Param("projectId"))
	if convErr != nil || projectID <= 0 {
		e.Error(http.StatusBadRequest, convErr, "项目ID非法")
		return
	}
	p := actions.GetPermissionFromContext(c)
	list := make([]models.Contract, 0)
	if err = s.ListByProject(projectID, p, &list); err != nil {
		e.Error(http.StatusInternalServerError, err, "查询失败")
		return
	}
	e.OK(list, "查询成功")
}

func (e Contract) Export(c *gin.Context) {
	s := service.Contract{}
	err := e.MakeContext(c).
		MakeOrm().
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	buf, err := s.ExportContracts(map[string]interface{}{
		"projectId": c.Query("projectId"),
		"code":      c.Query("code"),
		"name":      c.Query("name"),
		"type":      c.Query("type"),
	})
	if err != nil {
		e.Error(http.StatusInternalServerError, err, "导出失败")
		return
	}
	filename := url.QueryEscape(fmt.Sprintf("合同台账_%s.xlsx", time.Now().Format("2006-01-02")))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+filename)
	c.Header("Content-Transfer-Encoding", "binary")
	_, _ = c.Writer.Write(buf.Bytes())
}
