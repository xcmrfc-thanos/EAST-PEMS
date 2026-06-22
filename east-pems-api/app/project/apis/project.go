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

type Project struct {
	api.Api
}

func (e Project) GetPage(c *gin.Context) {
	s := service.Project{}
	req := dto.ProjectGetPageReq{}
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
	list := make([]models.Project, 0)
	var count int64
	if err = s.GetPage(&req, p, &list, &count); err != nil {
		e.Error(http.StatusInternalServerError, err, "查询失败")
		return
	}
	e.PageOK(list, int(count), req.GetPageIndex(), req.GetPageSize(), "查询成功")
}

func (e Project) Get(c *gin.Context) {
	s := service.Project{}
	req := dto.ProjectById{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, nil).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	var object models.Project
	p := actions.GetPermissionFromContext(c)
	if err = s.Get(&req, p, &object); err != nil {
		e.Error(http.StatusUnprocessableEntity, err, "查询失败")
		return
	}
	e.OK(object, "查询成功")
}

func (e Project) Insert(c *gin.Context) {
	s := service.Project{}
	req := dto.ProjectInsertReq{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, binding.JSON).
		MakeService(&s.Service).
		Errors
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

func (e Project) Update(c *gin.Context) {
	s := service.Project{}
	req := dto.ProjectUpdateReq{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, binding.JSON).
		MakeService(&s.Service).
		Errors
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

func (e Project) Delete(c *gin.Context) {
	s := service.Project{}
	req := dto.ProjectById{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, binding.JSON).
		MakeService(&s.Service).
		Errors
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

// SearchOrg 按关键字搜索单位名称，供下拉远程检索使用。
func (e Project) SearchOrg(c *gin.Context) {
	s := service.Project{}
	err := e.MakeContext(c).
		MakeOrm().
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}

	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	names, err := s.SearchOrgNames(c.Query("keyword"), pageSize)
	if err != nil {
		e.Error(http.StatusInternalServerError, err, "查询失败")
		return
	}
	e.OK(names, "查询成功")
}

func (e Project) Dashboard(c *gin.Context) {
	s := service.Project{}
	err := e.MakeContext(c).
		MakeOrm().
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	summary, err := s.Dashboard()
	if err != nil {
		e.Error(http.StatusInternalServerError, err, "查询失败")
		return
	}
	e.OK(summary, "查询成功")
}

func (e Project) Summary(c *gin.Context) {
	s := service.Project{}
	req := dto.ProjectById{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, nil).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	p := actions.GetPermissionFromContext(c)
	summary, err := s.Summary(req.Id, p)
	if err != nil {
		e.Error(http.StatusInternalServerError, err, "查询失败")
		return
	}
	e.OK(summary, "查询成功")
}

func (e Project) Export(c *gin.Context) {
	s := service.Project{}
	err := e.MakeContext(c).
		MakeOrm().
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	buf, err := s.ExportProjects(map[string]interface{}{
		"name":   c.Query("name"),
		"status": c.Query("status"),
	})
	if err != nil {
		e.Error(http.StatusInternalServerError, err, "导出失败")
		return
	}
	filename := url.QueryEscape(fmt.Sprintf("工程项目清单_%s.xlsx", timeNow()))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+filename)
	c.Header("Content-Transfer-Encoding", "binary")
	_, _ = c.Writer.Write(buf.Bytes())
}

func timeNow() string {
	return time.Now().Format("2006-01-02")
}
