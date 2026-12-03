package request

type AppAutoUpgradeUpdate struct {
	Enable     bool   `json:"enable"`
	Time       string `json:"time" validate:"required"`
	Policy     string `json:"policy" validate:"required,oneof=patch minor latest"`
	InstallIDs []uint `json:"installIDs"`
}
