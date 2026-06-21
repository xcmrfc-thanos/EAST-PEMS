package apis

import (
	"net/http"
	"strconv"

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

type Progress struct {
	api.Api
}

func (e Progress) GetPage(c *gin.Context) {
	s := service.Progress{}
	req := dto.ProgressGetPageReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	p := actions.GetPermissionFromContext(c)
	list := make([]models.Progress, 0)
	var count int64
	if err = s.GetPage(&req, p, &list, &count); err != nil {
		e.Error(http.StatusInternalServerError, err, "查询失败")
		return
	}
	e.PageOK(list, int(count), req.GetPageIndex(), req.GetPageSize(), "查询成功")
}

func (e Progress) ByProject(c *gin.Context) {
	s := service.Progress{}
	err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	projectID, err := strconv.Atoi(c.Param("projectId"))
	if err != nil || projectID <= 0 {
		e.Error(http.StatusBadRequest, err, "项目ID非法")
		return
	}
	p := actions.GetPermissionFromContext(c)
	list := make([]models.Progress, 0)
	if err = s.ListByProject(projectID, p, &list); err != nil {
		e.Error(http.StatusInternalServerError, err, "查询失败")
		return
	}
	e.OK(list, "查询成功")
}

func (e Progress) Get(c *gin.Context) {
	s := service.Progress{}
	req := dto.ProgressById{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, nil).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(http.StatusBadRequest, err, err.Error())
		return
	}
	var object models.Progress
	p := actions.GetPermissionFromContext(c)
	if err = s.Get(&req, p, &object); err != nil {
		e.Error(http.StatusUnprocessableEntity, err, "查询失败")
		return
	}
	e.OK(object, "查询成功")
}

func (e Progress) Insert(c *gin.Context) {
	s := service.Progress{}
	req := dto.ProgressInsertReq{}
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

func (e Progress) Update(c *gin.Context) {
	s := service.Progress{}
	req := dto.ProgressUpdateReq{}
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

func (e Progress) Delete(c *gin.Context) {
	s := service.Progress{}
	req := dto.ProgressById{}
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
