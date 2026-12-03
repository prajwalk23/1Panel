<template>
    <DrawerPro v-model="open" :header="$t('app.autoUpgrade')" @close="handleClose" size="large">
        <template #content>
            <div v-loading="loading">
                <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
                    <el-form-item :label="$t('app.autoUpgradeEnable')">
                        <el-switch v-permission v-model="form.enable" />
                    </el-form-item>
                    <el-form-item :label="$t('app.autoUpgradeTime')" prop="time">
                        <el-time-picker v-model="form.time" format="HH:mm" value-format="HH:mm" :clearable="false" />
                        <span class="input-help w-full">{{ $t('app.autoUpgradeTimeHelper') }}</span>
                    </el-form-item>
                    <el-form-item :label="$t('app.autoUpgradePolicy')" prop="policy">
                        <el-select v-model="form.policy" class="!w-72">
                            <el-option value="patch" :label="$t('app.autoUpgradePolicyPatch')" />
                            <el-option value="minor" :label="$t('app.autoUpgradePolicyMinor')" />
                            <el-option value="latest" :label="$t('app.autoUpgradePolicyLatest')" />
                        </el-select>
                        <span class="input-help w-full">{{ $t('app.autoUpgradePolicyHelper') }}</span>
                    </el-form-item>
                </el-form>

                <el-alert v-if="showWarning" class="mb-3" type="warning" :closable="false" show-icon>
                    <template #title>{{ $t('app.autoUpgradeRiskWarning') }}</template>
                </el-alert>

                <el-table ref="tableRef" :data="apps" row-key="installID" max-height="360" @selection-change="onSelect">
                    <el-table-column type="selection" width="45" />
                    <el-table-column prop="name" :label="$t('commons.table.name')" min-width="160">
                        <template #default="{ row }">
                            <span>{{ row.name }}</span>
                            <el-tag v-if="row.risky" class="ml-2" type="warning" size="small">
                                {{ $t('app.autoUpgradeRisky') }}
                            </el-tag>
                        </template>
                    </el-table-column>
                    <el-table-column prop="appName" :label="$t('app.app')" min-width="120" />
                    <el-table-column prop="version" :label="$t('app.version')" min-width="120" />
                </el-table>

                <div class="mt-3">
                    <span class="input-help">{{ $t('app.autoUpgradeAlertHelper') }}</span>
                    <el-link class="ml-1 !text-xs" type="primary" @click="toAlert">
                        {{ $t('xpack.alert.alertNotice') }}
                    </el-link>
                </div>

                <template v-if="lastRun || running">
                    <el-divider content-position="left">{{ $t('app.autoUpgradeLastRun') }}</el-divider>
                    <div class="mb-2">
                        <el-tag v-if="running">{{ $t('app.autoUpgradeRunning') }}</el-tag>
                        <span v-else-if="lastRun">{{ formatTime(lastRun.startedAt) }}</span>
                    </div>
                    <el-table :data="lastRun?.results || []" :empty-text="$t('app.autoUpgradeNothing')">
                        <el-table-column prop="name" :label="$t('commons.table.name')" min-width="140" />
                        <el-table-column :label="$t('app.version')" min-width="160">
                            <template #default="{ row }">
                                {{ row.to ? `${row.from} → ${row.to}` : row.from }}
                            </template>
                        </el-table-column>
                        <el-table-column :label="$t('commons.table.status')" min-width="260">
                            <template #default="{ row }">
                                <el-tag :type="statusType(row.status)" size="small">
                                    {{ $t('app.autoUpgradeStatus_' + row.status) }}
                                </el-tag>
                                <div v-if="row.reason" class="input-help">
                                    {{ $t('app.autoUpgradeReason_' + row.reason) }}
                                </div>
                                <div v-if="row.message" class="input-help break-all">{{ row.message }}</div>
                            </template>
                        </el-table-column>
                    </el-table>
                </template>
            </div>
        </template>
        <template #footer>
            <span class="dialog-footer">
                <el-button @click="handleClose">{{ $t('commons.button.cancel') }}</el-button>
                <el-button v-permission :disabled="loading || running || selected.length === 0" @click="onRun">
                    {{ $t('app.autoUpgradeRunNow') }}
                </el-button>
                <el-button v-permission type="primary" :disabled="loading" @click="onSave">
                    {{ $t('commons.button.save') }}
                </el-button>
            </span>
        </template>
    </DrawerPro>
</template>

<script lang="ts" setup>
import { computed, nextTick, onUnmounted, reactive, ref } from 'vue';
import { useRouter } from 'vue-router';
import { ElMessageBox, FormInstance } from 'element-plus';
import { App } from '@/api/interface/app';
import { getAppAutoUpgrade, runAppAutoUpgrade, updateAppAutoUpgrade } from '@/api/modules/app';
import { MsgSuccess } from '@/utils/message';
import { Rules } from '@/global/form-rules';
import i18n from '@/lang';
import bus from '@/global/bus';

const router = useRouter();
const open = ref(false);
const loading = ref(false);
const running = ref(false);
const node = ref('');
const apps = ref<App.AutoUpgradeApp[]>([]);
const selected = ref<App.AutoUpgradeApp[]>([]);
const lastRun = ref<App.AutoUpgradeRun>();
const formRef = ref<FormInstance>();
const tableRef = ref();
const form = reactive({
    enable: false,
    time: '03:30',
    policy: 'patch',
});
const rules = reactive({
    time: [Rules.requiredSelect],
    policy: [Rules.requiredSelect],
});
// apps the current run has unticked, so that saving does not tick them again
const unticked = new Set<number>();
let timer: ReturnType<typeof setTimeout> | null = null;

const showWarning = computed(() => form.policy === 'latest' || selected.value.some((item) => item.risky));

const acceptParams = async (operateNode: string) => {
    node.value = operateNode;
    apps.value = [];
    selected.value = [];
    lastRun.value = undefined;
    running.value = false;
    open.value = true;
    await load();
};

const load = async () => {
    stopPolling();
    loading.value = true;
    try {
        const res = await getAppAutoUpgrade(node.value);
        form.enable = res.data.enable;
        form.time = res.data.time;
        form.policy = res.data.policy;
        apps.value = res.data.apps || [];
        lastRun.value = res.data.lastRun;
        running.value = res.data.running;
        unticked.clear();
        await nextTick();
        tableRef.value?.clearSelection();
        apps.value.filter((item) => item.selected).forEach((item) => tableRef.value?.toggleRowSelection(item, true));
        if (running.value) {
            startPolling();
        }
    } finally {
        loading.value = false;
    }
};

const startPolling = () => {
    stopPolling();
    timer = setTimeout(poll, 5000);
};

const stopPolling = () => {
    if (timer) {
        clearTimeout(timer);
        timer = null;
    }
};

// poll refreshes the progress of a run without overwriting unsaved changes of the form.
const poll = async () => {
    try {
        const res = await getAppAutoUpgrade(node.value);
        if (!open.value) {
            return;
        }
        lastRun.value = res.data.lastRun;
        running.value = res.data.running;
        for (const result of res.data.lastRun?.results || []) {
            if (result.status !== 'failed' || unticked.has(result.installID)) {
                continue;
            }
            unticked.add(result.installID);
            const row = apps.value.find((item) => item.installID === result.installID);
            if (row) {
                tableRef.value?.toggleRowSelection(row, false);
            }
        }
        if (!running.value) {
            bus.emit('upgrade', true);
            return;
        }
    } catch (error) {}
    if (open.value) {
        startPolling();
    }
};

const onSelect = (rows: App.AutoUpgradeApp[]) => {
    selected.value = rows;
};

const save = async () => {
    const valid = await formRef.value?.validate().catch(() => false);
    if (!valid) {
        return false;
    }
    await updateAppAutoUpgrade(
        {
            enable: form.enable,
            time: form.time,
            policy: form.policy,
            installIDs: selected.value.map((item) => item.installID),
        },
        node.value,
    );
    return true;
};

const onSave = async () => {
    loading.value = true;
    try {
        if (await save()) {
            MsgSuccess(i18n.global.t('commons.msg.updateSuccess'));
        }
    } finally {
        loading.value = false;
    }
};

const onRun = () => {
    ElMessageBox.confirm(
        i18n.global.t('app.autoUpgradeRunHelper', [selected.value.length]),
        i18n.global.t('app.autoUpgradeRunNow'),
        {
            confirmButtonText: i18n.global.t('commons.button.confirm'),
            cancelButtonText: i18n.global.t('commons.button.cancel'),
            type: 'warning',
        },
    ).then(async () => {
        loading.value = true;
        try {
            if (!(await save())) {
                return;
            }
            await runAppAutoUpgrade(node.value);
            unticked.clear();
            lastRun.value = undefined;
            running.value = true;
            startPolling();
        } finally {
            loading.value = false;
        }
    });
};

const statusType = (status: string) => {
    switch (status) {
        case 'success':
            return 'success';
        case 'failed':
            return 'danger';
        case 'waiting':
        case 'manual':
            return 'warning';
        default:
            return 'info';
    }
};

const formatTime = (seconds: number) => new Date(seconds * 1000).toLocaleString();

const toAlert = () => {
    handleClose();
    router.push('/settings/alert');
};

const handleClose = () => {
    stopPolling();
    open.value = false;
};

onUnmounted(stopPolling);

defineExpose({
    acceptParams,
});
</script>
