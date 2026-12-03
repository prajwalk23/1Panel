package service

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/1Panel-dev/1Panel/agent/app/dto/request"
	"github.com/1Panel-dev/1Panel/agent/app/dto/response"
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/1Panel-dev/1Panel/agent/buserr"
	"github.com/1Panel-dev/1Panel/agent/constant"
	"gorm.io/gorm"
)

func TestAutoUpgradePolicy(t *testing.T) {
	cases := []struct {
		current, target      string
		patch, minor, latest bool
	}{
		{"1.2.3", "1.2.9", true, true, true},
		{"1.2.3", "1.4.0", false, true, true},
		{"1.2.3", "2.0.0", false, false, true},
		{"v1.2.3", "v1.2.4", true, true, true},
		{"0.4.1", "0.4.2", true, true, true},
		{"0.4.1", "0.5.0", false, false, true},
		{"8.4", "8.4.1", true, true, true},
		{"17.4-alpine", "17.5-alpine", false, true, true},
		{"1.2.3", "1.2.4-rc1", false, false, true},
		{"1.2.3-alpine", "1.2.4", false, false, true},
		{"17.1.0-ce.0", "17.1.1-ce.0", true, true, true},
		{"latest", "1.2.4", false, false, true},
		{"16", "17", false, false, true},
	}
	for _, c := range cases {
		for policy, want := range map[string]bool{
			autoUpgradePolicyPatch: c.patch, autoUpgradePolicyMinor: c.minor, autoUpgradePolicyLatest: c.latest,
		} {
			if got := allowedByAutoUpgradePolicy("demo", c.current, c.target, policy); got != want {
				t.Errorf("%s -> %s with %s: got %v, want %v", c.current, c.target, policy, got, want)
			}
		}
	}
}

func TestAppVersionReleaseTime(t *testing.T) {
	seen := time.Unix(2000, 0)
	detail := model.AppDetail{BaseModel: model.BaseModel{CreatedAt: seen}}
	if got := appVersionReleaseTime(detail); !got.Equal(seen) {
		t.Fatalf("without a store timestamp: %v", got)
	}
	detail.LastModified = 1700000000
	if got := appVersionReleaseTime(detail); got.Unix() != 1700000000 {
		t.Fatalf("seconds: %v", got)
	}
}

func TestAppAutoUpgradeSpec(t *testing.T) {
	if spec, err := appAutoUpgradeSpec("03:05"); err != nil || spec != "5 3 * * *" {
		t.Fatalf("spec %q, err %v", spec, err)
	}
	for _, bad := range []string{"", "24:00", "3", "03:60", "* * * * *"} {
		if _, err := appAutoUpgradeSpec(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestAppAutoUpgradeSummary(t *testing.T) {
	if got := appAutoUpgradeSummary([]response.AppAutoUpgradeResult{
		{Name: "a", Status: autoUpgradeWaiting}, {Name: "b", Status: autoUpgradeSkipped},
	}); got != "" {
		t.Fatalf("nothing changed, got %q", got)
	}
	got := appAutoUpgradeSummary([]response.AppAutoUpgradeResult{
		{Name: "web", From: "1.0.0", To: "1.0.1", Status: autoUpgradeSuccess},
		{Name: "db", From: "2.0.0", To: "2.0.1", Status: autoUpgradeFailed, Reason: autoUpgradeReasonKept},
		{Name: "mq", From: "3.0.0", To: "3.0.1", Status: autoUpgradeFailed, Reason: autoUpgradeReasonRollbackFailed},
	})
	want := "Failed (2): db 2.0.0 → 2.0.1 (previous version kept), mq 3.0.0 → 3.0.1 (rollback failed); Updated (1): web 1.0.0 → 1.0.1"
	if got != want {
		t.Fatalf("got %q", got)
	}
	var many []response.AppAutoUpgradeResult
	for i := 0; i < autoUpgradeSummarySize+3; i++ {
		many = append(many, response.AppAutoUpgradeResult{Name: fmt.Sprintf("app%d", i), Status: autoUpgradeSuccess})
	}
	if got := appAutoUpgradeSummary(many); !strings.Contains(got, "Updated (13)") || !strings.HasSuffix(got, "+3 more") {
		t.Fatalf("not truncated: %q", got)
	}
}

func autoUpgradeTestDB(t *testing.T) (*gorm.DB, []model.AppInstall) {
	t.Helper()
	db := appCacheTestDB(t)
	if err := db.AutoMigrate(&model.AppInstall{}, &model.AppIgnoreUpgrade{}); err != nil {
		t.Fatal(err)
	}
	app := model.App{Name: "demo", Key: "demo", Type: "website", Resource: constant.AppResourceRemote}
	if err := db.Create(&app).Error; err != nil {
		t.Fatal(err)
	}
	old := model.AppDetail{AppId: app.ID, Version: "1.0.1", LastModified: int(time.Now().Add(-48 * time.Hour).Unix())}
	young := model.AppDetail{AppId: app.ID, Version: "1.0.2", LastModified: int(time.Now().Add(-time.Hour).Unix())}
	for _, detail := range []*model.AppDetail{&old, &young} {
		if err := db.Create(detail).Error; err != nil {
			t.Fatal(err)
		}
	}
	var installs []model.AppInstall
	for _, name := range []string{"first", "second", "third"} {
		install := model.AppInstall{Name: name, AppId: app.ID, Version: "1.0.0", Status: constant.StatusRunning}
		if err := db.Omit("App").Create(&install).Error; err != nil {
			t.Fatal(err)
		}
		installs = append(installs, install)
	}
	return db, installs
}

func autoUpgradeTestVersions(db *gorm.DB, versions ...string) func(model.AppInstall) ([]dto.AppVersion, error) {
	return func(model.AppInstall) ([]dto.AppVersion, error) {
		var result []dto.AppVersion
		for _, version := range versions {
			var detail model.AppDetail
			if err := db.Where("version = ?", version).First(&detail).Error; err != nil {
				return nil, err
			}
			result = append(result, dto.AppVersion{Version: version, DetailId: detail.ID})
		}
		return result, nil
	}
}

func TestAutoUpgradeRunIsSequential(t *testing.T) {
	db, installs := autoUpgradeTestDB(t)
	ids := []uint{installs[0].ID, installs[1].ID, installs[2].ID}
	if err := UpdateAppAutoUpgrade(request.AppAutoUpgradeUpdate{Enable: true, Time: "03:30", Policy: autoUpgradePolicyPatch, InstallIDs: ids}); err != nil {
		t.Fatal(err)
	}

	var events []string
	var notified []string
	active := make(chan struct{}, 1)
	ops := autoUpgradeOps{
		versions: autoUpgradeTestVersions(db, "1.0.2", "1.0.1"),
		upgrade: func(req request.AppInstallUpgrade) (<-chan appUpgradeOutcome, error) {
			select {
			case active <- struct{}{}:
			default:
				t.Error("an upgrade started while another was still running")
			}
			if !req.Backup || !req.PullImage || req.DeleteImage {
				t.Errorf("unsafe request %+v", req)
			}
			var detail model.AppDetail
			if err := db.First(&detail, req.DetailID).Error; err != nil || detail.Version != "1.0.1" {
				t.Errorf("a version younger than a day must not be applied, got %s", detail.Version)
			}
			events = append(events, fmt.Sprintf("start %d", req.InstallID))
			done := make(chan appUpgradeOutcome)
			go func() {
				time.Sleep(10 * time.Millisecond)
				outcome := appUpgradeOutcome{}
				if req.InstallID == ids[1] {
					outcome.Err = errors.New("crash loop")
				}
				<-active
				done <- outcome
			}()
			return done, nil
		},
		notify: func(summary string) { notified = append(notified, summary) },
		now:    time.Now,
	}
	if err := runAppAutoUpgrade(false, ops); err != nil {
		t.Fatal(err)
	}

	want := fmt.Sprintf("[start %d start %d start %d]", ids[0], ids[1], ids[2])
	if fmt.Sprint(events) != want {
		t.Fatalf("order %v, want %s", events, want)
	}
	config, err := loadAppAutoUpgradeConfig()
	if err != nil {
		t.Fatal(err)
	}
	if len(config.Apps) != 2 || config.isSelected(installs[1]) {
		t.Fatalf("the failed app must be unticked: %+v", config.Apps)
	}
	if config.LastRun == nil || config.LastRun.FinishedAt == 0 || len(config.LastRun.Results) != 3 {
		t.Fatalf("last run %+v", config.LastRun)
	}
	if got := config.LastRun.Results[1]; got.Status != autoUpgradeFailed || got.Reason != autoUpgradeReasonKept {
		t.Fatalf("failed result %+v", got)
	}
	if len(notified) != 1 || !strings.Contains(notified[0], "Updated (2)") || !strings.Contains(notified[0], "Failed (1)") {
		t.Fatalf("one summary expected, got %q", notified)
	}
}

func TestAutoUpgradeRunWithoutChange(t *testing.T) {
	db, installs := autoUpgradeTestDB(t)
	if err := db.Model(&installs[2]).Update("status", "Stopped").Error; err != nil {
		t.Fatal(err)
	}
	ids := []uint{installs[0].ID, installs[2].ID}
	if err := UpdateAppAutoUpgrade(request.AppAutoUpgradeUpdate{Enable: false, Time: "03:30", Policy: autoUpgradePolicyPatch, InstallIDs: ids}); err != nil {
		t.Fatal(err)
	}
	ops := autoUpgradeOps{
		versions: autoUpgradeTestVersions(db, "1.0.2"),
		upgrade: func(request.AppInstallUpgrade) (<-chan appUpgradeOutcome, error) {
			t.Error("nothing may be upgraded")
			return nil, buserr.New("TaskIsExecuting")
		},
		notify: func(string) { t.Error("nothing to notify") },
		now:    time.Now,
	}

	// the schedule does nothing while disabled
	if err := runAppAutoUpgrade(false, ops); err != nil {
		t.Fatal(err)
	}
	if config, _ := loadAppAutoUpgradeConfig(); config.LastRun != nil {
		t.Fatalf("disabled schedule ran: %+v", config.LastRun)
	}
	// a manual run still honours the one day wait
	if err := runAppAutoUpgrade(true, ops); err != nil {
		t.Fatal(err)
	}
	config, err := loadAppAutoUpgradeConfig()
	if err != nil {
		t.Fatal(err)
	}
	results := config.LastRun.Results
	if len(results) != 2 || results[0].Status != autoUpgradeWaiting || results[1].Reason != autoUpgradeReasonNotRunning {
		t.Fatalf("results %+v", results)
	}
	if len(config.Apps) != 2 {
		t.Fatalf("waiting apps stay ticked: %+v", config.Apps)
	}
}

func TestAutoUpgradeSelectionIgnoresReusedID(t *testing.T) {
	install := model.AppInstall{BaseModel: model.BaseModel{ID: 4, CreatedAt: time.Unix(100, 0)}}
	config := appAutoUpgradeConfig{Apps: []appAutoUpgradeSelection{selectionOf(install)}}
	install.CreatedAt = time.Unix(200, 0)
	if config.isSelected(install) {
		t.Fatal("a new installation reusing the ID must not be ticked")
	}
}

func TestUpgradeStabilityTracker(t *testing.T) {
	start := time.Unix(0, 0)
	running := upgradeContainerState{ID: "a", Service: "web", Status: "running", RestartPolicy: "always"}
	at := func(seconds int) time.Time { return start.Add(time.Duration(seconds) * time.Second) }

	tracker := newUpgradeStabilityTracker([]string{"web"}, start)
	if done, err := tracker.observe(at(0), []upgradeContainerState{running}); done || err != nil {
		t.Fatal(done, err)
	}
	if done, err := tracker.observe(at(60), []upgradeContainerState{running}); !done || err != nil {
		t.Fatal(done, err)
	}

	// one restart restarts the window, repeated restarts fail
	tracker = newUpgradeStabilityTracker([]string{"web"}, start)
	_, _ = tracker.observe(at(0), []upgradeContainerState{running})
	restarted := running
	restarted.RestartCount = 1
	if done, err := tracker.observe(at(60), []upgradeContainerState{restarted}); done || err != nil {
		t.Fatal(done, err)
	}
	restarted.RestartCount = upgradeStableRestarts
	if _, err := tracker.observe(at(70), []upgradeContainerState{restarted}); err == nil {
		t.Fatal("crash loop accepted")
	}

	for name, state := range map[string]upgradeContainerState{
		"unhealthy": {Service: "web", Status: "running", Health: "unhealthy"},
		"dead":      {Service: "web", Status: "dead"},
		"exit 1":    {Service: "web", Status: "exited", ExitCode: 1, RestartPolicy: "no"},
	} {
		if _, err := newUpgradeStabilityTracker([]string{"web"}, start).observe(at(0), []upgradeContainerState{state}); err == nil {
			t.Errorf("%s accepted", name)
		}
	}

	// a finished one-shot service is fine
	job := upgradeContainerState{ID: "b", Service: "migrate", Status: "exited", RestartPolicy: "no"}
	tracker = newUpgradeStabilityTracker([]string{"web", "migrate"}, start)
	_, _ = tracker.observe(at(0), []upgradeContainerState{running, job})
	if done, err := tracker.observe(at(60), []upgradeContainerState{running, job}); !done || err != nil {
		t.Fatal(done, err)
	}

	// a missing service or a health check that never finishes fails at the deadline
	for name, states := range map[string][]upgradeContainerState{
		"missing":  nil,
		"starting": {{Service: "web", Status: "running", Health: "starting"}},
	} {
		tracker = newUpgradeStabilityTracker([]string{"web"}, start)
		if done, err := tracker.observe(at(0), states); done || err != nil {
			t.Fatal(name, done, err)
		}
		if _, err := tracker.observe(start.Add(upgradeStableDeadline), states); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
