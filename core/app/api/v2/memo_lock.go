package v2

// fork: dashboard memo password protection handlers.

import (
	"errors"
	"net/http"

	"github.com/1Panel-dev/1Panel/core/app/api/v2/helper"
	appauth "github.com/1Panel-dev/1Panel/core/app/auth"
	"github.com/1Panel-dev/1Panel/core/app/dto"
	"github.com/1Panel-dev/1Panel/core/buserr"
	"github.com/1Panel-dev/1Panel/core/utils/common"
	"github.com/gin-gonic/gin"
)

func memoLockError(c *gin.Context, err error) {
	var businessErr buserr.BusinessError
	if errors.As(err, &businessErr) {
		helper.ErrorWithDetail(c, http.StatusBadRequest, businessErr.Msg, nil)
		return
	}
	helper.InternalServer(c, err)
}

// @Tags System Setting
// @Summary Load dashboard memo protection status
// @Success 200 {object} dto.MemoLockStatus
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/memo-lock [get]
func (b *BaseApi) LoadMemoLockStatus(c *gin.Context) {
	protected, ownPassword, err := appauth.MemoProtection()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.MemoLockStatus{Protected: protected, OwnPassword: ownPassword})
}

// @Tags System Setting
// @Summary Protect the dashboard memo with the panel password or its own password
// @Accept json
// @Param request body dto.MemoLockEnable true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/memo-lock/enable [post]
// @x-panel-log {"bodyKeys":[],"paramKeys":[],"BeforeFunctions":[],"formatEN":"enable dashboard memo protection"}
func (b *BaseApi) EnableMemoLock(c *gin.Context) {
	var req dto.MemoLockEnable
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := appauth.EnableMemoLock(common.GetRealClientIP(c), req.Password, req.OwnPassword); err != nil {
		memoLockError(c, err)
		return
	}
	helper.Success(c)
}

// @Tags System Setting
// @Summary Open the protected dashboard memo
// @Accept json
// @Param request body dto.MemoLockRequest true "request"
// @Success 200 {object} dto.MemoLockResult
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/memo-lock/unlock [post]
func (b *BaseApi) UnlockMemo(c *gin.Context) {
	var req dto.MemoLockRequest
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	content, needOldPassword, err := appauth.UnlockMemo(common.GetRealClientIP(c), req.Password, req.OldPassword)
	if err != nil {
		memoLockError(c, err)
		return
	}
	helper.SuccessWithData(c, dto.MemoLockResult{NeedOldPassword: needOldPassword, Content: content})
}

// @Tags System Setting
// @Summary Update the protected dashboard memo
// @Accept json
// @Param request body dto.MemoLockSave true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/memo-lock/save [post]
// @x-panel-log {"bodyKeys":[],"paramKeys":[],"BeforeFunctions":[],"formatEN":"update dashboard memo"}
func (b *BaseApi) SaveProtectedMemo(c *gin.Context) {
	var req dto.MemoLockSave
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := appauth.SaveProtectedMemo(common.GetRealClientIP(c), req.Password, req.Content); err != nil {
		memoLockError(c, err)
		return
	}
	helper.Success(c)
}

// @Tags System Setting
// @Summary Remove the password protection of the dashboard memo
// @Accept json
// @Param request body dto.MemoLockRequest true "request"
// @Success 200 {object} dto.MemoLockResult
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/memo-lock/disable [post]
// @x-panel-log {"bodyKeys":[],"paramKeys":[],"BeforeFunctions":[],"formatEN":"disable dashboard memo protection"}
func (b *BaseApi) DisableMemoLock(c *gin.Context) {
	var req dto.MemoLockRequest
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	needOldPassword, err := appauth.DisableMemoLock(common.GetRealClientIP(c), req.Password, req.OldPassword)
	if err != nil {
		memoLockError(c, err)
		return
	}
	helper.SuccessWithData(c, dto.MemoLockResult{NeedOldPassword: needOldPassword})
}

// @Tags System Setting
// @Summary Erase the protected dashboard memo
// @Accept json
// @Param request body dto.MemoLockRequest true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /core/settings/memo-lock/reset [post]
// @x-panel-log {"bodyKeys":[],"paramKeys":[],"BeforeFunctions":[],"formatEN":"reset protected dashboard memo"}
func (b *BaseApi) ResetMemoLock(c *gin.Context) {
	var req dto.MemoLockRequest
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := appauth.ResetMemoLock(common.GetRealClientIP(c), req.Password); err != nil {
		memoLockError(c, err)
		return
	}
	helper.Success(c)
}
