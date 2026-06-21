package service

import (
	"errors"

	"github.com/go-admin-team/go-admin-core/sdk/service"
	"gorm.io/gorm"

	"east-pems/app/project/models"
	"east-pems/app/project/service/dto"
	"east-pems/common/actions"
	cDto "east-pems/common/dto"
)

type Progress struct {
	service.Service
}

func (e *Progress) GetPage(c *dto.ProgressGetPageReq, p *actions.DataPermission, list *[]models.Progress, count *int64) error {
	var data models.Progress
	return e.Orm.Debug().
		Scopes(
			cDto.MakeCondition(c.GetNeedSearch()),
			cDto.Paginate(c.GetPageSize(), c.GetPageIndex()),
			actions.Permission(data.TableName(), p),
		).
		Order("record_date desc, progress_id desc").
		Find(list).Limit(-1).Offset(-1).
		Count(count).Error
}

func (e *Progress) Get(d *dto.ProgressById, p *actions.DataPermission, model *models.Progress) error {
	var data models.Progress
	err := e.Orm.Model(&data).Scopes(actions.Permission(data.TableName(), p)).First(model, d.GetId()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("查看对象不存在或无权查看")
	}
	return err
}

func (e *Progress) ListByProject(projectID int, p *actions.DataPermission, list *[]models.Progress) error {
	var data models.Progress
	return e.Orm.Scopes(actions.Permission(data.TableName(), p)).
		Where("project_id = ?", projectID).
		Order("record_date desc, progress_id desc").
		Find(list).Error
}

func (e *Progress) Insert(c *dto.ProgressInsertReq) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var data models.Progress
		c.Generate(&data)
		if err := ensureProjectExists(tx, data.ProjectId); err != nil {
			return err
		}
		if err := tx.Create(&data).Error; err != nil {
			return err
		}
		c.ProgressId = data.ProgressId
		return nil
	})
}

func (e *Progress) Update(c *dto.ProgressUpdateReq, p *actions.DataPermission) error {
	return e.Orm.Transaction(func(tx *gorm.DB) error {
		var model models.Progress
		db := tx.Scopes(actions.Permission(model.TableName(), p)).First(&model, c.GetId())
		if db.Error != nil {
			return db.Error
		}
		if db.RowsAffected == 0 {
			return errors.New("无权更新该数据")
		}
		c.Generate(&model)
		if err := ensureProjectExists(tx, model.ProjectId); err != nil {
			return err
		}
		return tx.Model(&model).Where("progress_id = ?", model.ProgressId).Updates(&model).Error
	})
}

func (e *Progress) Remove(c *dto.ProgressById, p *actions.DataPermission) error {
	var data models.Progress
	db := e.Orm.Model(&data).Scopes(actions.Permission(data.TableName(), p)).Delete(&data, c.GetId())
	if db.Error != nil {
		return db.Error
	}
	if db.RowsAffected == 0 {
		return errors.New("无权删除该数据")
	}
	return nil
}
