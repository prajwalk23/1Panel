package service

// fork: unattended upgrades of the installed apps the user ticked.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/1Panel-dev/1Panel/agent/app/dto/request"
	"github.com/1Panel-dev/1Panel/agent/app/dto/response"
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/1Panel-dev/1Panel/agent/app/repo"
	"github.com/1Panel-dev/1Panel/agent/buserr"
	"github.com/1Panel-dev/1Panel/agent/constant"
	"github.com/1Panel-dev/1Panel/agent/global"
	"github.com/1Panel-dev/1Panel/agent/utils/alert_push"
	"github.com/robfig/cron/v3"
)

const (
	appAutoUpgradeSettingKey = "AppAutoUpgrade"
	appAutoUpgradeAlertType  = "appAutoUpdate"

	autoUpgradePolicyPatch  = "patch"
	autoUpgradePolicyMinor  = "minor"
	autoUpgradePolicyLatest = "latest"

	// A new version is only applied once it has been out for this long.
	autoUpgradeReleaseWait = 24 * time.Hour
	autoUpgradeSummarySize = 10

	autoUpgradeSuccess = "success"
	autoUpgradeFailed  = "failed"
	autoUpgradeWaiting = "waiting"
	autoUpgradeManual  = "manual"
	autoUpgradeSkipped = "skipped"

	autoUpgradeReasonNotRunning     = "notRunning"
	autoUpgradeReasonIgnored        = "ignored"
	autoUpgradeReasonBusy           = "busy"
	autoUpgradeReasonError          = "error"
	autoUpgradeReasonTooNew         = "tooNew"
	autoUpgradeReasonPolicy         = "policy"
	autoUpgradeReasonFeishu         = "feishu"
	autoUpgradeReasonKept           = "kept"
	autoUpgradeReasonRollbackFailed = "rollbackFailed"
)

var (
	autoUpgradeVersionPattern = regexp.MustCompile(`^v?(\d+)\.(\d+)(?:\.\d+)*([-_+].*)?$`)
	autoUpgradeDigits         = regexp.MustCompile(`\d+`)

	autoUpgradeRiskyApps = []string{
		constant.AppMysql, constant.AppMysqlCluster, constant.AppMariaDB,
		constant.AppPostgresql, constant.AppPostgres, constant.AppPostgresqlCluster,
		constant.AppRedis, constant.AppRedisCluster, constant.AppMongodb,
		constant.AppOpenresty, constant.AppOpenclaw, vllmAppKeyForUpgrade,
	}

	autoUpgradeConfigMu sync.Mutex
	autoUpgradeRunning  atomic.Bool
	autoUpgradeSchedule struct {
		sync.Mutex
		entry cron.EntryID
	}
)

type appAutoUpgradeSelection struct {
	InstallID uint `json:"installID"`
	// CreatedAt keeps a later installation that reuses the ID from inheriting the tick.
	CreatedAt int64 `json:"createdAt"`
}

type appAutoUpgradeConfig struct {
	Enable  bool                        `json:"enable"`
	Time    string                      `json:"time"`
	Policy  string                      `json:"policy"`
	Apps    []appAutoUpgradeSelection   `json:"apps"`
	LastRun *response.AppAutoUpgradeRun `json:"lastRun,omitempty"`
}

func (c appAutoUpgradeConfig) isSelected(install model.AppInstall) bool {
	return slices.Contains(c.Apps, selectionOf(install))
}

func selectionOf(install model.AppInstall) appAutoUpgradeSelection {
	return appAutoUpgradeSelection{InstallID: install.ID, CreatedAt: install.CreatedAt.Unix()}
}

// autoUpgradeOps are the parts of a run that reach outside the panel database.
type autoUpgradeOps struct {
	versions func(install model.AppInstall) ([]dto.AppVersion, error)
	upgrade  func(req request.AppInstallUpgrade) (<-chan appUpgradeOutcome, error)
	notify   func(summary string)
	now      func() time.Time
}

func defaultAutoUpgradeOps() autoUpgradeOps {
	return autoUpgradeOps{
		versions: func(install model.AppInstall) ([]dto.AppVersion, error) {
			// openclaw needs the compose check to detect a configuration that must be confirmed by hand
			loadCompose := install.App.Key == constant.AppOpenclaw
			return (&AppInstallService{}).GetUpdateVersions(request.AppUpdateVersion{AppInstallID: install.ID, LoadCompose: &loadCompose})
		},
		upgrade: func(req request.AppInstallUpgrade) (<-chan appUpgradeOutcome, error) {
			return startAppUpgrade(context.Background(), req, nil, true)
		},
		notify: pushAppAutoUpgradeAlert,
		now:    time.Now,
	}
}

func loadAppAutoUpgradeConfig() (appAutoUpgradeConfig, error) {
	config := appAutoUpgradeConfig{Time: "03:30", Policy: autoUpgradePolicyPatch}
	var setting model.Setting
	if err := global.DB.Where("key = ?", appAutoUpgradeSettingKey).Limit(1).Find(&setting).Error; err != nil {
		return config, err
	}
	if setting.Value == "" {
		return config, nil
	}
	if err := json.Unmarshal([]byte(setting.Value), &config); err != nil {
		return config, fmt.Errorf("read app auto update setting: %w", err)
	}
	return config, nil
}

func changeAppAutoUpgradeConfig(change func(config *appAutoUpgradeConfig)) (appAutoUpgradeConfig, error) {
	autoUpgradeConfigMu.Lock()
	defer autoUpgradeConfigMu.Unlock()
	config, err := loadAppAutoUpgradeConfig()
	if err != nil {
		return config, err
	}
	change(&config)
	data, err := json.Marshal(config)
	if err != nil {
		return config, err
	}
	return config, settingRepo.UpdateOrCreate(appAutoUpgradeSettingKey, string(data))
}

func GetAppAutoUpgrade() (response.AppAutoUpgradeInfo, error) {
	var info response.AppAutoUpgradeInfo
	config, err := loadAppAutoUpgradeConfig()
	if err != nil {
		return info, err
	}
	installs, err := appInstallRepo.ListBy(context.Background())
	if err != nil {
		return info, err
	}
	info = response.AppAutoUpgradeInfo{
		Enable:  config.Enable,
		Time:    config.Time,
		Policy:  config.Policy,
		Running: autoUpgradeRunning.Load(),
		LastRun: config.LastRun,
		Apps:    make([]response.AppAutoUpgradeApp, 0, len(installs)),
	}
	for _, install := range installs {
		if install.App.Type == "php" {
			continue
		}
		info.Apps = append(info.Apps, response.AppAutoUpgradeApp{
			InstallID: install.ID,
			Name:      install.Name,
			AppKey:    install.App.Key,
			AppName:   install.App.Name,
			Version:   install.Version,
			Status:    install.Status,
			Risky:     slices.Contains(autoUpgradeRiskyApps, install.App.Key),
			Selected:  config.isSelected(install),
		})
	}
	sort.Slice(info.Apps, func(i, j int) bool { return info.Apps[i].Name < info.Apps[j].Name })
	return info, nil
}

func UpdateAppAutoUpgrade(req request.AppAutoUpgradeUpdate) error {
	if _, err := appAutoUpgradeSpec(req.Time); err != nil {
		return err
	}
	installs, err := appInstallRepo.ListBy(context.Background())
	if err != nil {
		return err
	}
	byID := make(map[uint]model.AppInstall, len(installs))
	for _, install := range installs {
		byID[install.ID] = install
	}
	apps := make([]appAutoUpgradeSelection, 0, len(req.InstallIDs))
	for _, id := range req.InstallIDs {
		install, ok := byID[id]
		if !ok || slices.Contains(apps, selectionOf(install)) {
			continue
		}
		apps = append(apps, selectionOf(install))
	}
	config, err := changeAppAutoUpgradeConfig(func(config *appAutoUpgradeConfig) {
		config.Enable = req.Enable
		config.Time = req.Time
		config.Policy = req.Policy
		config.Apps = apps
	})
	if err != nil {
		return err
	}
	return scheduleAppAutoUpgrade(config)
}

// StartAppAutoUpgradeJob restores the daily run after the agent starts.
func StartAppAutoUpgradeJob() {
	config, err := loadAppAutoUpgradeConfig()
	if err == nil {
		err = scheduleAppAutoUpgrade(config)
	}
	if err != nil {
		global.LOG.Errorf("schedule app auto update failed, err: %v", err)
	}
}

// appAutoUpgradeSpec turns the daily "HH:MM" run time into a cron spec.
func appAutoUpgradeSpec(runTime string) (string, error) {
	parsed, err := time.Parse("15:04", runTime)
	if err != nil {
		return "", fmt.Errorf("invalid run time %q, expected HH:MM", runTime)
	}
	return fmt.Sprintf("%d %d * * *", parsed.Minute(), parsed.Hour()), nil
}

func scheduleAppAutoUpgrade(config appAutoUpgradeConfig) error {
	autoUpgradeSchedule.Lock()
	defer autoUpgradeSchedule.Unlock()
	if global.Cron == nil {
		return nil
	}
	if autoUpgradeSchedule.entry != 0 {
		global.Cron.Remove(autoUpgradeSchedule.entry)
		autoUpgradeSchedule.entry = 0
	}
	if !config.Enable {
		return nil
	}
	spec, err := appAutoUpgradeSpec(config.Time)
	if err != nil {
		return err
	}
	autoUpgradeSchedule.entry, err = global.Cron.AddFunc(spec, func() {
		if err := startAppAutoUpgradeRun(false); err != nil {
			global.LOG.Errorf("start scheduled app auto update failed, err: %v", err)
		}
	})
	return err
}

// RunAppAutoUpgradeNow starts a run in the background, whether or not the schedule is enabled.
func RunAppAutoUpgradeNow() error {
	return startAppAutoUpgradeRun(true)
}

func startAppAutoUpgradeRun(manual bool) error {
	if !autoUpgradeRunning.CompareAndSwap(false, true) {
		return buserr.New("TaskIsExecuting")
	}
	go func() {
		defer autoUpgradeRunning.Store(false)
		defer func() {
			if recovered := recover(); recovered != nil {
				global.LOG.Errorf("app auto update panicked: %v", recovered)
			}
		}()
		if err := runAppAutoUpgrade(manual, defaultAutoUpgradeOps()); err != nil {
			global.LOG.Errorf("app auto update failed, err: %v", err)
		}
	}()
	return nil
}

// runAppAutoUpgrade upgrades the ticked apps strictly one after another.
func runAppAutoUpgrade(manual bool, ops autoUpgradeOps) error {
	config, err := loadAppAutoUpgradeConfig()
	if err != nil {
		return err
	}
	if !manual && !config.Enable {
		return nil
	}
	run := response.AppAutoUpgradeRun{StartedAt: ops.now().Unix(), Results: []response.AppAutoUpgradeResult{}}
	saveRun := func() error {
		snapshot := run
		snapshot.Results = slices.Clone(run.Results)
		_, err := changeAppAutoUpgradeConfig(func(config *appAutoUpgradeConfig) { config.LastRun = &snapshot })
		return err
	}
	if err = saveRun(); err != nil {
		return err
	}
	for _, selected := range config.Apps {
		// The user may have switched the feature off or unticked the app while earlier apps ran.
		current, err := loadAppAutoUpgradeConfig()
		if err != nil {
			return err
		}
		if !manual && !current.Enable {
			break
		}
		if !slices.Contains(current.Apps, selected) {
			continue
		}
		install, err := appInstallRepo.GetFirst(repo.WithByID(selected.InstallID))
		if err != nil || selectionOf(install) != selected {
			continue
		}
		result := autoUpgradeApp(install, current.Policy, ops)
		if result == nil {
			continue
		}
		run.Results = append(run.Results, *result)
		if result.Status == autoUpgradeFailed {
			// Retrying the same broken upgrade every night would only repeat the downtime.
			if _, err = changeAppAutoUpgradeConfig(func(config *appAutoUpgradeConfig) {
				config.Apps = slices.DeleteFunc(config.Apps, func(item appAutoUpgradeSelection) bool { return item == selected })
			}); err != nil {
				return err
			}
		}
		if err = saveRun(); err != nil {
			return err
		}
	}
	run.FinishedAt = ops.now().Unix()
	if err = saveRun(); err != nil {
		return err
	}
	if summary := appAutoUpgradeSummary(run.Results); summary != "" {
		ops.notify(summary)
	}
	return nil
}

// autoUpgradeApp handles one app and returns nil when it is already up to date.
func autoUpgradeApp(install model.AppInstall, policy string, ops autoUpgradeOps) *response.AppAutoUpgradeResult {
	result := &response.AppAutoUpgradeResult{InstallID: install.ID, Name: install.Name, From: install.Version}
	finish := func(status, reason, message string) *response.AppAutoUpgradeResult {
		result.Status, result.Reason, result.Message = status, reason, message
		return result
	}
	if install.Status != constant.StatusRunning {
		return finish(autoUpgradeSkipped, autoUpgradeReasonNotRunning, "")
	}
	if ignoreUpdate(install) {
		return finish(autoUpgradeSkipped, autoUpgradeReasonIgnored, "")
	}
	versions, err := ops.versions(install)
	if err != nil {
		return finish(autoUpgradeSkipped, autoUpgradeReasonError, err.Error())
	}
	if len(versions) == 0 {
		return nil
	}

	// versions are ordered newest first
	var target *dto.AppVersion
	tooNew, feishu := "", ""
	for i := range versions {
		version := versions[i]
		if !allowedByAutoUpgradePolicy(install.App.Key, install.Version, version.Version, policy) {
			continue
		}
		if version.FeishuLegacy {
			feishu = version.Version
			continue
		}
		detail, err := appDetailRepo.GetFirst(repo.WithByID(version.DetailId))
		if err != nil {
			return finish(autoUpgradeSkipped, autoUpgradeReasonError, err.Error())
		}
		if ops.now().Sub(appVersionReleaseTime(detail)) < autoUpgradeReleaseWait {
			if tooNew == "" {
				tooNew = version.Version
			}
			continue
		}
		target = &version
		break
	}
	if target == nil {
		switch {
		case tooNew != "":
			result.To = tooNew
			return finish(autoUpgradeWaiting, autoUpgradeReasonTooNew, "")
		case feishu != "":
			result.To = feishu
			return finish(autoUpgradeManual, autoUpgradeReasonFeishu, "")
		default:
			result.To = versions[0].Version
			return finish(autoUpgradeManual, autoUpgradeReasonPolicy, "")
		}
	}

	result.To = target.Version
	done, err := ops.upgrade(request.AppInstallUpgrade{
		InstallID: install.ID,
		DetailID:  target.DetailId,
		// Both are forced: without them there is nothing to go back to.
		Backup:      true,
		DeleteImage: false,
		PullImage:   true,
	})
	if err != nil {
		var businessErr buserr.BusinessError
		if errors.As(err, &businessErr) && businessErr.Msg == "TaskIsExecuting" {
			return finish(autoUpgradeSkipped, autoUpgradeReasonBusy, "")
		}
		return finish(autoUpgradeFailed, autoUpgradeReasonKept, err.Error())
	}
	outcome := <-done
	switch {
	case outcome.Err == nil:
		return finish(autoUpgradeSuccess, "", "")
	case outcome.RollbackFailed:
		return finish(autoUpgradeFailed, autoUpgradeReasonRollbackFailed, outcome.Err.Error())
	default:
		return finish(autoUpgradeFailed, autoUpgradeReasonKept, outcome.Err.Error())
	}
}

// appVersionReleaseTime is when the store published the version. Local and custom apps carry no
// store timestamp, so the moment this panel first saw the version is used instead.
func appVersionReleaseTime(detail model.AppDetail) time.Time {
	if detail.LastModified <= 0 {
		return detail.CreatedAt
	}
	published := int64(detail.LastModified)
	if published > 1e12 { // milliseconds
		return time.UnixMilli(published)
	}
	return time.Unix(published, 0)
}

func allowedByAutoUpgradePolicy(appKey, current, target, policy string) bool {
	if policy == autoUpgradePolicyLatest {
		return true
	}
	if isHermesApp(appKey) {
		var currentOK, targetOK bool
		current, currentOK = hermesComparableVersion(current)
		target, targetOK = hermesComparableVersion(target)
		if !currentOK || !targetOK {
			return false
		}
	}
	from := autoUpgradeVersionPattern.FindStringSubmatch(current)
	to := autoUpgradeVersionPattern.FindStringSubmatch(target)
	if from == nil || to == nil {
		return false
	}
	// The suffix names the image flavor (-alpine, -rc): it must not change.
	if autoUpgradeDigits.ReplaceAllString(from[3], "") != autoUpgradeDigits.ReplaceAllString(to[3], "") {
		return false
	}
	sameMajor, sameMinor := from[1] == to[1], from[2] == to[2]
	switch policy {
	case autoUpgradePolicyPatch:
		return sameMajor && sameMinor
	case autoUpgradePolicyMinor:
		// Before 1.0 a minor release may break anything.
		return sameMajor && (from[1] != "0" || sameMinor)
	default:
		return false
	}
}

// appAutoUpgradeSummary describes what changed. It is empty when nothing was upgraded or failed.
func appAutoUpgradeSummary(results []response.AppAutoUpgradeResult) string {
	var updated, failed []string
	for _, result := range results {
		item := fmt.Sprintf("%s %s → %s", result.Name, result.From, result.To)
		switch result.Status {
		case autoUpgradeSuccess:
			updated = append(updated, item)
		case autoUpgradeFailed:
			if result.Reason == autoUpgradeReasonRollbackFailed {
				item += " (rollback failed)"
			} else {
				item += " (previous version kept)"
			}
			failed = append(failed, item)
		}
	}
	var parts []string
	for _, group := range []struct {
		title string
		items []string
	}{{"Failed", failed}, {"Updated", updated}} {
		if len(group.items) == 0 {
			continue
		}
		items := group.items
		if len(items) > autoUpgradeSummarySize {
			items = append(slices.Clone(items[:autoUpgradeSummarySize]), fmt.Sprintf("+%d more", len(group.items)-autoUpgradeSummarySize))
		}
		parts = append(parts, fmt.Sprintf("%s (%d): %s", group.title, len(group.items), strings.Join(items, ", ")))
	}
	return strings.Join(parts, "; ")
}

func pushAppAutoUpgradeAlert(summary string) {
	if err := alert_push.PushAlert(dto.PushAlert{
		TaskName:  "App auto update",
		AlertType: appAutoUpgradeAlertType,
		EntryID:   0,
		Param:     summary,
	}); err != nil {
		// No enabled alert of this type is the usual reason.
		global.LOG.Infof("app auto update alert not sent: %v", err)
	}
}
