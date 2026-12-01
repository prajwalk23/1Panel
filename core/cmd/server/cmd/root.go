package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/user"
	"path"
	"time"

	"github.com/1Panel-dev/1Panel/core/i18n"
	"github.com/1Panel-dev/1Panel/core/server"
	"github.com/1Panel-dev/1Panel/core/utils/common"
	"github.com/1Panel-dev/1Panel/core/utils/ctl_conf"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

var language string

func init() {
	RootCmd.PersistentFlags().StringVarP(&language, "language", "l", "en", "Set the language")
}

// webTerminalEnv is set by the agent on shells of the web terminal.
// fork: must match WebTerminalEnv in agent/utils/terminal/panel_cli_guard.go.
const webTerminalEnv = "LC_PANEL_WEB_TERMINAL"

var RootCmd = &cobra.Command{
	Use: "1panel",
	// fork: panel commands are refused in the web terminal. Starting the server is not, so a
	// service restart can never be blocked by an inherited variable.
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.HasParent() && os.Getenv(webTerminalEnv) == "1" {
			i18n.UseI18nForCmd(language)
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true // main prints the error
			return errors.New(i18n.GetMsgByKeyForCmd("WebTerminalBlocked"))
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		_ = os.Unsetenv(webTerminalEnv) // fork: not for commands the server runs itself
		server.Start()
		return nil
	},
}

type setting struct {
	ID        uint      `gorm:"primarykey;AUTO_INCREMENT" json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Key       string    `json:"key" gorm:"type:varchar(256);not null;"`
	Value     string    `json:"value" gorm:"type:varchar(256)"`
	About     string    `json:"about" gorm:"type:longText"`
}

func loadDBConn(dbName string) (*gorm.DB, error) {
	baseDir, err := loadBaseDir()
	if err != nil {
		return nil, err
	}

	db, err := common.GetDBWithPath(path.Join(baseDir, "1panel/db", dbName))
	if err != nil {
		return nil, fmt.Errorf("init my db conn failed, err: %v", err)
	}
	return db, nil
}

func loadBaseDir() (string, error) {
	baseDir, err := ctl_conf.LoadFromFile("/usr/local/bin/1pctl", "BASE_DIR")
	if err != nil {
		return "", fmt.Errorf("handle load `BASE_DIR` failed, err: %v", err)
	}
	if len(baseDir) == 0 {
		return "", fmt.Errorf("error `BASE_DIR` find in /usr/local/bin/1pctl")
	}
	return baseDir, nil
}

func getSettingByKey(db *gorm.DB, key string) string {
	var setting setting
	_ = db.Where("key = ?", key).First(&setting).Error
	return setting.Value
}

type LoginLog struct{}

func shouldShowInitialPassword(db *gorm.DB) bool {
	logCount := int64(0)
	_ = db.Model(&LoginLog{}).Where("status = ?", "Success").Count(&logCount).Error
	return logCount == 0
}

func setSettingByKey(db *gorm.DB, key, value string) error {
	return db.Model(&setting{}).Where("key = ?", key).Updates(map[string]interface{}{"value": value}).Error
}

func isRoot() bool {
	currentUser, err := user.Current()
	if err != nil {
		return false
	}
	return currentUser.Uid == "0"
}
