# Fork patches

This fork (`prajwalk23/1Panel`) adds a **GitHub** section to 1Panel. Almost all fork code lives in
new files. This page lists every **upstream file** the fork edits, so conflicts after an upstream
sync are quick to resolve. Keep it up to date whenever an upstream file is touched.

Base: upstream tag `v2.6.1` (6a889e606). Upstream changes are ported by hand from stable tags only (see `fork/README.md`).

## Edited upstream files

| File | Change | On conflict |
|---|---|---|
| `agent/router/common.go` | `&GithubRouter{},` appended to `commonGroups()` | keep upstream list, re-append our line |
| `agent/init/migration/migrate.go` | `migrations.AddGithubTables,` and `migrations.AddGithubScripts,` appended to `agentDBMigrations()` | keep upstream entries, keep ours **last** (order only matters for new installs; IDs are unique) |
| `agent/init/business/business.go` | `go service.InitGithub()` in `Init()` | re-add the line |
| `agent/i18n/i18n.go` | `Init()` also loads `lang/github/*.yaml` via `loadGithubLangFiles()` | re-add the call |
| `core/router/common.go` | `&GithubRouter{},` appended to `commonGroups()` | re-append our line |
| `core/init/migration/migrate.go` | `migrations.AddGithubMenu,` appended | keep ours last |
| `core/init/migration/helper/menu.go` | `GitHub-Menu` entry in `LoadMenus()` and `MenuSort()` | re-add the entries |
| `core/app/dto/setting.go`, `core/app/service/setting.go`, `frontend/src/api/interface/setting.ts`, `frontend/src/components/system-upgrade/index.vue` | `ForkVersion` field in `SettingBaseInfo`, filled from `global.ForkVersion`, and the footer shows it instead of `systemVersion` | re-add the field and the one-line `forkVersion \|\| systemVersion` |
| `core/app/service/upgrade.go` | fork block at the top of `SearchUpgrade` (answers from the fork releases), `LoadNotes` (release body of the fork release) and `Upgrade` (hands over to the fork updater) | re-add all three blocks |
| `core/i18n/i18n.go` | `Init()` also loads `lang/github/*.yaml` via `loadGithubLangFiles()` | re-add the call |
| `frontend/src/lang/index.ts` | messages pass through `withGithubMessages()` | re-wrap both places |
| `agent/init/migration/migrate.go` | also `migrations.AddRuntimeGithubFields,`, `AddWebsiteGithubFields,` and `AddGithubManager,` appended | keep ours **last** |
| `agent/app/model/runtime.go` | `GitMode`/`GitCloneURL`/`GitBranch`/`GitKeyID`/`GitUpdateStrategy` columns on `Runtime` | re-add the 5 fields |
| `agent/app/dto/request/runtime.go`, `agent/app/dto/response/runtime.go` | git source fields on `RuntimeCreate`/`RuntimeUpdate`/`RuntimeDTO` | re-add the fields |
| `agent/app/service/runtime.go` | `validateRuntimeGit`/`applyRuntimeGitFromCreate` on create, clone + project link in `executeRuntimeCreateTask`, `githubDeleteLinked` in runtime delete, code-dir existence check relaxed for git | re-add the calls |
| `frontend/src/views/website/runtime/{python,node,java,go,dotnet}/operate/index.vue` | `<GitSource>` (create mode only) + `gitSource`/`gitEnabled` state, mapped into the create request | re-add the component and the apply block in `submit` |
| `frontend/src/views/website/runtime/{python,node,java,go,dotnet}/index.vue` | `GitHub` tag + "Git Manager" button on rows with `gitMode === 'git'`, `<GitManagerDrawer>` | re-add the button, tag click and drawer |
| `frontend/src/lang/modules/en.ts`, `zh.ts` | `runtime.git*` keys | re-add the keys |
| `agent/app/model/website.go` | git source columns on `Website`, plus transient `GitAuthMode`/`GitTokenUser`/`GitToken` (`gorm:"-"`) | re-add the fields |
| `agent/app/dto/request/website.go` | git fields incl. `GitAuthMode`/`GitTokenUser`/`GitToken` on `WebsiteCreate` | re-add the fields |
| `agent/app/service/website.go` | validate + apply the git source for PHP runtime and static sites, `githubLinkWebsite` after create, `githubDeleteLinked` in delete, template copy skipped for git sites | re-add the calls |
| `agent/app/service/website_utils.go` | clone the repo instead of the default index file for git PHP sites | re-add the branch |
| `agent/app/service/website.go` (default html) | `GetDefaultHtml`/`UpdateDefaultHtml` use `defaultHtmlSpecFor`/`readDefaultHtml` from `website_error_pages.go`; error pages call `EnableErrorPages`; interface gets `ResetDefaultHtml`/`EnableErrorPages`/`HealDefaultPages` | re-apply, the logic lives in `website_error_pages.go` |
| `agent/app/service/website_utils.go` (error pages) | `ensureErrorPageFiles` + `include` of the shared error snippet in the new site conf; `GetDefaultHtml("stop")` before stopping a site | re-add both |
| `agent/app/dto/request/website.go`, `agent/app/dto/response/website.go` | `WebsiteHtmlReset`, `IsDefault` on `WebsiteHtmlRes` | re-add the fields |
| `agent/router/ro_website.go`, `agent/app/api/v2/website.go` | `POST /websites/default/html/reset`, `/websites/default/html/error-pages` and `/websites/error-pages/site` + handlers, and the entries in `core/cmd/server/docs/{docs.go,swagger.json,x-log.json}`, `agent/cmd/server/docs/x-log.json` | re-add the route, handler and doc entries |
| `agent/cmd/server/nginx_conf/nginx_conf.go`, `error.html` | `ErrorHTML` embed, the template of the 4xx/5xx error pages | re-add the embed |
| `agent/init/hook/hook.go` | `go ...HealDefaultPages()` at start | re-add the call |
| `agent/app/model/website.go`, `agent/init/migration/migrations/website_github.go`, `agent/init/migration/migrate.go` | `ErrorPagesOff` column on `Website` (per-site opt-out of the shared error pages) + `AddWebsiteErrorPagesOff` migration | re-add the field and the migration |
| `agent/app/service/website_error_pages.go` | `SetSiteErrorPages` (adds or removes the shared `include` for one site); `EnableErrorPages` skips sites with `ErrorPagesOff` | fork-only file |
| `frontend/src/views/website/website/config/basic/index.vue`, `config/basic/error-pages/index.vue` | "Error pages" tab with the "Use the global error pages" checkbox | re-add the tab |
| `frontend/src/views/website/website/default/index.vue`, `api/modules/website.ts`, `api/interface/website.ts`, `lang/github/en.ts` | error page options, reset-to-default button, `resetDefaultHtml`, `github.errorPage*` keys | re-add the options and the button |
| `frontend/src/api/interface/website.ts` | git fields incl. auth on `WebSiteCreateReq`, `gitMode` on `WebsiteDTO` | re-add the fields |
| `frontend/src/views/website/website/create/index.vue` | `<GitSource>` for PHP runtime and static sites, request mapping in `submit` | re-add the component and mapping |
| `frontend/src/lang/modules/en.ts` | `enableHTTPS` label "Enable HTTPS" | re-apply the label |
| `agent/utils/common/sqlite.go`, `core/utils/common/sqlite.go` | PRAGMAs moved into the DSN (`_pragma=`), `cache_size(-1024)`, `SetMaxOpenConns(2)` | keep ours |
| `agent/cmd/server/main.go`, `core/cmd/server/main.go` | `debug.SetMemoryLimit(512 MiB)` unless `GOMEMLIMIT` is set | re-add the block |
| `core/router/common.go`, `agent/cron/cron.go`, `frontend/src/lang/github/index.ts`, `frontend/src/views/setting/panel/index.vue` | panel memory limit: `&MemoryLimitRouter{}`, `service.SyncPanelMemoryLimit()` + 1m job, `memoryLimit` messages merge, "Memory limit" row + dialog | re-add the lines |
| `core/server/server.go` | MCP bridge + Docker prepare/sync only start when `mcp_settings.enabled` | re-add the `mcpEnabled` gates |
| `core/init/hook/hook.go` | writes settings `PanelRunningVersion` (read by the agent `upgrade-rollback-clean` job and the new version alert) and `PanelForkRepo` (new version alert) | re-add the block |
| `agent/init/migration/migrate.go` | `DisableGPUMonitor`, `AddForkCleanCronjobs` appended; `AddMemorySustainedAlertType` appended to `migrateAlertDB`; `MigrateVMDatabase` removed | keep ours **last**, keep the VM entry removed |
| `agent/app/service/cronjob_helper.go` | `handleSystemClean` switches on `forkCleanMode(cronjob.Config)` | re-add the switch |
| `agent/app/service/alert_helper.go`, `agent/utils/alert/alert.go` | `memorySustained` in `resourceTypes`, `resetAlertState`, `resourceTask`, `getModuleName`, `GetAlertDetailContent` | re-add the cases |
| `agent/i18n/lang/*.yaml` | `MemorySustainedAlert` after `ResourceAlert` | re-add the key |
| `frontend/src/views/setting/alert/{dash/index,dash/task/index,log/index,setting/time-range/index}.vue`, `frontend/src/lang/modules/*.ts` | `memorySustained` alert type and `xpack.alert.memorySustained*` / `sustained*` keys | re-add the entries |
| `core/init/migration/migrate.go` | `StripVMAndAIMenus` appended; `AddVirtualMachineMenu`, `MoveVirtualMachineMenuToXpack`, `MoveVirtualMachineMenuToTopLevel` removed | keep ours last, keep the VM entries removed |
| `core/init/migration/migrations/init.go` | `AddVirtualMachineMenu` removed | keep it removed |
| `core/init/migration/helper/menu.go` | `AI-Menu` and `VirtualMachine` removed from `LoadMenus()` / `MenuSort()` (VM) | keep them removed |
| `agent/app/api/v2/entry.go`, `agent/app/service/entry.go`, `agent/router/common.go`, `agent/server/server.go`, `agent/utils/xpack/community.go`, `core/utils/xpack/community.go`, `core/init/router/proxy.go` | VM wiring removed (`vmService`, `vmRepo`, `VMRouter`, `kvm.Init`, `VMCountLimit`, `X-1Panel-VM-Limit`) | keep it removed |
| `Makefile`, `.github/workflows/{fork-ci,release}.yml` | `prepare_vm_helper` / `prepare.sh` removed | keep it removed |
| `frontend/src/views/app-store/installed/{detail,upgrade}/index.vue`, `views/terminal/terminal/index.vue`, `views/host/file-management/index.vue`, `views/host/monitor/export/index.vue`, `views/home/status/index.vue`, `views/log/operation/index.vue`, `utils/app.ts`, `package.json` | AI/GPU/VM references removed (GPU config, account sync, terminal AI setting, file AI search, GPU export, `GPUHistory` link, `/ai/...` jumps, `vms` log filter, `@novnc/novnc`) | keep them removed |
| `agent/init/router/router.go` | `registerGithubHook(Router)` | re-add the line |
| `core/init/router/router.go` | `githubHookSourcePolicy()` passed to `WhiteAllow`, `registerGithubHook(Router)` after `registerMCPTransport` | re-add both |
| `core/constant/common.go` | `/github*` paths in `WebUrlMap` | re-add the entries |
| `frontend/src/views/website/website/config/basic/index.vue` | `Git` tab (`name="17"`) when `website.gitMode === 'git'` | re-add the pane and import |
| `frontend/src/api/interface/runtime.ts` | `gitMode`/`gitCloneURL` on `Runtime`, `gitAuthMode`/`gitTokenUser`/`gitToken` on `RuntimeCreate` | re-add the fields |
| `agent/app/service/alert_helper.go`, `agent/utils/alert/alert.go`, `agent/i18n/lang/en.yaml` | the `panelUpdate` alert takes its version from `loadPanelUpdateVersion` (fork releases) and `PanelVersionAlert` shows `{{ .version }}` | re-add the call, the param and the placeholder |
| `core/router/common.go`, `core/app/service/setting.go`, `core/app/auth/auth.go`, `core/cmd/server/docs/x-log.json` | memo protection: `&MemoLockRouter{}`, `UpdateMemo` goes through `auth.UpdatePlainMemo` (refused while protected), `rekeyMemo(old, new)` in `HandlePasswordExpired`, 4 `/core/settings/memo-lock/*` log entries | re-add the lines |
| `frontend/src/views/home/index.vue`, `frontend/src/lang/github/index.ts` | memo card moved to `views/home/memo/index.vue` (`<MemoCard>`, carousel autoplay follows its `busy` event), `memoLock` messages merge | keep `<MemoCard>`; port upstream memo card changes into it |
| `agent/app/service/{app_upgrade,app_auto_upgrade}.go` | app auto-upgrade: `startAppUpgrade(probeCtx, req, load, auto)` reports the result on a channel; `UpgradeAppWithHooks` calls it with `auto=false` | keep our signature, take upstream's body |
| `agent/app/service/{app_upgrade,app_compose_custom}.go` | settings changed on the container edit page are kept across app upgrades (`preserveComposeCustomizations` in `stageUpgradeConfiguration`) | re-add the block; pass a copy to `getUpgradeCompose`, it can modify the install |
| `frontend/src/views/website/website/index.vue` | runtime languages are options in the group dropdown (`groupFilter`, `listRuntimeTypes`); upstream's type cascader is not used | keep our dropdown |
| `agent/app/service/website.go`, `agent/app/repo/website.go`, `agent/router/ro_website.go`, `agent/app/api/v2/website.go` | `GET /websites/runtime/types` for that dropdown (the `runtimeType` search filter itself is upstream code) | re-add |
| `frontend/src/views/website/website/{components/https,config/basic/https}/index.vue`, `create/index.vue` | Create new / Existing / Import SSL options (`allowCreate`) | re-add next to upstream's props |
| `frontend/src/views/website/ssl/dns-record/index.vue` | "Manage DNS providers" button | re-add |
| `agent/app/service/website_auth_basic.go` | `checkPathAuthSiteInclude` accepts the shared error pages snippet. Without this, path authentication refuses every site that has it (no security migration, no create or edit, no PHP switch) | re-add the early return; `website_path_auth_fork_test.go` covers it |
| `agent/app/service/{app_store_index,app_icon_sync}_test.go` | use `newAppStoreTestServer`: upstream forces TLS verification (#14336) and these two tests were not updated | take upstream's file if it passes |
| `agent/app/service/website_auth_basic_test.go` | `TestCollectSyncedPathAuthConfigsAcrossPHPSwitches` matches #14594 (adds the `.pass` file, keeps the saved modifier) | take upstream's file if it passes |
| `frontend/src/views/{container/network/detail,host/process/process/detail,website/website/config/basic/proxy/create}/index.vue`, `views/setting/alert/setting/drawer/custom-webhook-form.vue` | type fixes only, so `npm run type-check` reports 0 errors (checked in `fork-ci.yml`) | take upstream's file if the type check still passes |
| `frontend/tests/website-dns-record.test.mjs` | `dnsRecordHostHelper` is not checked (stale in upstream v2.6.1) | take upstream's file if it passes |

## Removed upstream features

- **VM / KVM**: `agent/utils/vm/`, `agent/init/kvm/`, `agent/app/{api/v2,dto,model,repo,service}/vm*.go`,
  `agent/router/ro_vm.go`, `agent/init/migration/migrations/vm.go`, `core/init/migration/migrations/vm.go`,
  `frontend/src/views/vm/`, `frontend/src/{routers,routers/modules,api/modules,api/interface,utils}/vm.ts`.
- **AI UI**: `frontend/src/views/ai/`, `routers/modules/ai.ts`, `api/modules/{ai,model-chat,panel-mcp}.ts`,
  `api/interface/panel-mcp.ts`, `utils/panel-mcp.ts`, `components/{model-chat,ai-model-list,agent-provider-label,agent-provider-logo}/`,
  `views/terminal/setting/ai/`, `views/host/file-management/ai-search/`. The agent/core AI Go code is kept
  (dormant). `api/interface/ai.ts` is kept because `api/interface/app.ts` and `utils/agent.ts` use its types;
  `feishu-transition.vue` moved to `views/app-store/installed/upgrade/`.
- **AI provider images**: `frontend/src/assets/images/ai-providers/`.
- **Non-English languages** and `docs/README.*`. `x-panel-log` annotations and `x-log.json` carry no `formatZH`:
  strip it from ported code.
- **Host > Network management** (new in upstream 2.6): `agent/utils/hostnetwork/`, host network API, service and
  DTO, `frontend/src/views/host/network/`, `api/modules/host-network.ts`, its routes (`ro_host.go`,
  `routers/modules/host.ts`), `/hosts/network` web URL, menu entry 78 and `AddNetworkMenu`,
  `HostNetworkRouteTokenPattern`, `ErrNetwork*` messages, `networkManage` strings, API doc entries.
- **Store-based update check** (upstream 2.6, `components/system-upgrade/`, `store/modules/global.ts`,
  `views/home/index.vue`): not ported, the fork's update popup and red dot replace it.
- On upstream sync, leave these out of the port.

Every edit is marked with a `// fork:` comment so `git grep "fork:"` finds them all.

## Mirrored upstream logic (check after every sync)

`core/app/service/github_update.go` (`installForkPackage`) repeats the install steps of
`UpgradeService.Upgrade()` in `core/app/service/upgrade.go`: copy `1panel-core`/`1panel-agent`,
`1pctl` (+ `BASE_DIR`/`LANGUAGE` update), init scripts, `lang/`, `GeoIP.mmdb`, with rollback steps 1-4.
After an upstream sync, diff `Upgrade()` against `installForkPackage` and port any new step.

It also calls these package-private helpers from `upgrade.go`. A rename upstream breaks the build:
`loadArch`, `loadServiceInfo`, `checkUpgradeSpace`, `handleBackup`, `handleRollback`, `dropBackupCopies`.

## New files (no conflict risk)

- Tests for upstream code: `agent/app/service/{app_store_tls,website_path_auth}_fork_test.go`
- Agent: `agent/utils/github/`, `agent/app/model/github.go`, `agent/app/dto/github.go`,
  `agent/app/repo/github.go`, `agent/app/service/github*.go`, `agent/app/api/v2/github.go`,
  `agent/router/ro_github.go`, `agent/init/migration/migrations/github*.go`, `agent/i18n/lang/github/`,
  `agent/i18n/github.go`, `agent/app/service/runtime_github.go`,
  `agent/init/migration/migrations/runtime_github.go`,
  `agent/init/migration/migrations/website_github.go`, `agent/init/migration/migrations/github_aapanel.go`,
  `agent/app/service/github_{address,hook,history,link}.go`, `agent/init/router/github_hook.go`, `agent/utils/github/hook.go`
- Frontend: `frontend/src/views/github/components/` (`git-source` create form, `source-fields`, `git-manager`), `frontend/src/views/github/composables/`, `frontend/src/views/website/website/config/basic/git/`
- Core: `core/init/router/github_hook.go` (public `/hook` webhook), `core/global/fork.go`, `core/utils/github/`, `core/app/service/github_update.go`,
  `core/app/dto/github.go`, `core/app/api/v2/github_update.go`, `core/router/ro_github.go`,
  `core/init/migration/migrations/github_menu.go`, `core/init/migration/helper/github_menu.go`,
  `core/i18n/lang/github/`, `core/i18n/github.go`
- Frontend: `frontend/src/routers/modules/github.ts`, `frontend/src/views/github/`,
  `frontend/src/api/modules/github.ts`, `frontend/src/api/interface/github.ts`, `frontend/src/lang/github/`
- Memory / cleanup / alert: `agent/init/migration/migrations/fork_memory.go`,
  `agent/app/service/{device_clean_auto,alert_mem_sustained,alert_panel_update}.go` (+ tests),
  `core/init/migration/migrations/fork_menu_strip.go` (+ test),
  `frontend/src/views/app-store/installed/upgrade/feishu-transition.vue`
- Panel memory limit (Settings > Panel): `core/app/{dto,service,api/v2}/memory_limit.go`,
  `core/router/ro_memory_limit.go`, `agent/app/service/memory_limit.go`,
  `frontend/src/api/modules/memory-limit.ts`, `frontend/src/lang/github/memory-limit.ts`,
  `frontend/src/views/setting/panel/memory-limit/`
- Dashboard memo protection: `core/app/auth/memo_lock.go` (+ test), `core/app/{dto,api/v2}/memo_lock.go`,
  `core/router/ro_memo_lock.go`, `frontend/src/api/modules/memo-lock.ts`, `frontend/src/lang/github/memo-lock.ts`,
  `frontend/src/views/home/memo/`
- Fork tooling: `.github/workflows/fork-ci.yml`, `.github/workflows/release.yml`, `fork/`

## Upstream workflows

`sync2gitee.yml`, `issue-translator.yml` and `add-labels-for-pr.yml` are **deleted** in the fork.
When merging upstream, always keep the fork's `.github/workflows` as on `main` (this also resolves a
modify/delete conflict when upstream edits one of the deleted files). Steps: `fork/README.md`.
