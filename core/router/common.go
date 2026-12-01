package router

func commonGroups() []CommonRouter {
	return []CommonRouter{
		&BaseRouter{},
		&BackupRouter{},
		&LogRouter{},
		&SettingRouter{},
		&CommandRouter{},
		&GroupRouter{},
		&ScriptRouter{},
		&RuntimeDiagnosticsRouter{},
		&PanelMCPRouter{},
		&GithubRouter{},      // fork
		&MemoryLimitRouter{}, // fork
		&MemoLockRouter{},    // fork
	}
}
