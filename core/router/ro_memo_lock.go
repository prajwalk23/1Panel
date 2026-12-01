package router

// fork: dashboard memo protection routes (/api/v2/core/settings/memo-lock).

import (
	v2 "github.com/1Panel-dev/1Panel/core/app/api/v2"
	"github.com/1Panel-dev/1Panel/core/middleware"
	"github.com/gin-gonic/gin"
)

type MemoLockRouter struct{}

func (s *MemoLockRouter) InitRouter(Router *gin.RouterGroup) {
	baseApi := v2.ApiGroupApp.BaseApi
	lockRouter := Router.Group("settings").
		Use(middleware.SessionAuth()).
		Use(middleware.PasswordExpired())
	{
		lockRouter.GET("/memo-lock", baseApi.LoadMemoLockStatus)
		lockRouter.POST("/memo-lock/enable", baseApi.EnableMemoLock)
		lockRouter.POST("/memo-lock/unlock", baseApi.UnlockMemo)
		lockRouter.POST("/memo-lock/save", baseApi.SaveProtectedMemo)
		lockRouter.POST("/memo-lock/disable", baseApi.DisableMemoLock)
		lockRouter.POST("/memo-lock/reset", baseApi.ResetMemoLock)
	}
}
