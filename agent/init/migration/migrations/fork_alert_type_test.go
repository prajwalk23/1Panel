package migrations

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/1Panel-dev/1Panel/agent/constant"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestAddAppAutoUpdateAlertType(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "alert.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&model.AlertConfig{}); err != nil {
		t.Fatal(err)
	}
	row := model.AlertConfig{Type: constant.CommonConfig, Config: `{"alertSendTimeRange":{"resourceAlert":{"sendTimeRange":"00:00:00 - 23:59:59","type":["cpu"]}}}`}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := AddAppAutoUpdateAlertType.Migrate(db); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.First(&row, row.ID).Error; err != nil {
		t.Fatal(err)
	}
	var config dto.AlertCommonConfig
	if err := json.Unmarshal([]byte(row.Config), &config); err != nil {
		t.Fatal(err)
	}
	if got := config.AlertSendTimeRange.ResourceAlert.Type; !slices.Equal(got, []string{"cpu", "appAutoUpdate"}) {
		t.Fatalf("types %v", got)
	}
}
