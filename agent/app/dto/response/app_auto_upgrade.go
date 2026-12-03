package response

type AppAutoUpgradeInfo struct {
	Enable  bool                `json:"enable"`
	Time    string              `json:"time"`
	Policy  string              `json:"policy"`
	Running bool                `json:"running"`
	Apps    []AppAutoUpgradeApp `json:"apps"`
	LastRun *AppAutoUpgradeRun  `json:"lastRun"`
}

type AppAutoUpgradeApp struct {
	InstallID uint   `json:"installID"`
	Name      string `json:"name"`
	AppKey    string `json:"appKey"`
	AppName   string `json:"appName"`
	Version   string `json:"version"`
	Status    string `json:"status"`
	Risky     bool   `json:"risky"`
	Selected  bool   `json:"selected"`
}

type AppAutoUpgradeRun struct {
	StartedAt  int64                  `json:"startedAt"`
	FinishedAt int64                  `json:"finishedAt"`
	Results    []AppAutoUpgradeResult `json:"results"`
}

type AppAutoUpgradeResult struct {
	InstallID uint   `json:"installID"`
	Name      string `json:"name"`
	From      string `json:"from"`
	To        string `json:"to"`
	Status    string `json:"status"`
	Reason    string `json:"reason"`
	Message   string `json:"message"`
}
