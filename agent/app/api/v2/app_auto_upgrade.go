package v2

// fork: unattended upgrades of installed apps.

import (
	"github.com/1Panel-dev/1Panel/agent/app/api/v2/helper"
	"github.com/1Panel-dev/1Panel/agent/app/dto/request"
	"github.com/1Panel-dev/1Panel/agent/app/service"
	"github.com/gin-gonic/gin"
)

// @Tags App
// @Summary Get app auto update settings
// @Success 200 {object} response.AppAutoUpgradeInfo
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /apps/installed/autoupgrade [get]
func (b *BaseApi) GetAppAutoUpgrade(c *gin.Context) {
	res, err := service.GetAppAutoUpgrade()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

// @Tags App
// @Summary Update app auto update settings
// @Accept json
// @Param request body request.AppAutoUpgradeUpdate true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /apps/installed/autoupgrade [post]
// @x-panel-log {"bodyKeys":["enable","time","policy"],"paramKeys":[],"BeforeFunctions":[],"formatEN":"Update app auto update, enable [enable] time [time] policy [policy]"}
func (b *BaseApi) UpdateAppAutoUpgrade(c *gin.Context) {
	var req request.AppAutoUpgradeUpdate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := service.UpdateAppAutoUpgrade(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags App
// @Summary Run app auto update now
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /apps/installed/autoupgrade/run [post]
// @x-panel-log {"bodyKeys":[],"paramKeys":[],"BeforeFunctions":[],"formatEN":"Run app auto update now"}
func (b *BaseApi) RunAppAutoUpgrade(c *gin.Context) {
	if err := service.RunAppAutoUpgradeNow(); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}
