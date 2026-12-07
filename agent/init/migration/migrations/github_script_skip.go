package migrations

import (
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// fork: "skip if already up to date" switch of a deploy script. Additive only (new column).
var AddGithubScriptSkip = &gormigrate.Migration{
	ID: "20261207-fork-add-github-script-skip",
	Migrate: func(tx *gorm.DB) error {
		return tx.AutoMigrate(&model.GithubScript{})
	},
}
