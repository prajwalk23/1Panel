<!-- fork: dashboard memo card with optional panel password protection. -->
<template>
    <CardWithHeader :header="$t('home.memo')" class="memo-card">
        <template #header-r>
            <template v-if="!editing">
                <el-tooltip v-if="!isProtected || unlocked" :content="$t('commons.button.edit')" placement="top">
                    <el-button class="h-button-setting" :disabled="!canEdit" @click="startEdit" link icon="Edit" />
                </el-tooltip>
                <el-tooltip :content="$t('memoLock.security')" placement="top">
                    <el-button
                        class="h-button-setting"
                        :disabled="!canEdit"
                        @click="openDialog('settings')"
                        link
                        icon="Lock"
                    />
                </el-tooltip>
            </template>
            <template v-else>
                <el-tooltip :content="$t('commons.button.save')" placement="top">
                    <el-button class="h-button-setting" @click="save" link icon="Check" :loading="saving" />
                </el-tooltip>
                <el-tooltip :content="$t('commons.button.cancel')" placement="top">
                    <el-button class="h-button-setting" @click="cancelEdit" link icon="Close" />
                </el-tooltip>
            </template>
        </template>
        <template #body>
            <el-scrollbar height="286px">
                <div class="memo-container ml-5 mr-5">
                    <el-input
                        v-if="editing"
                        v-model="editContent"
                        type="textarea"
                        :rows="10"
                        :maxlength="500"
                        :placeholder="$t('home.memoPlaceholder')"
                        show-word-limit
                    />
                    <div v-else-if="isProtected && !unlocked" class="memo-locked">
                        <el-icon :size="32"><Lock /></el-icon>
                        <span class="memo-placeholder">{{ $t('memoLock.locked') }}</span>
                        <el-button type="primary" plain :disabled="!canEdit" @click="openDialog('unlock')">
                            {{ $t('memoLock.unlock') }}
                        </el-button>
                    </div>
                    <div v-else class="memo-content">
                        <MarkDownEditor v-if="content" :content="content" />
                        <div v-else class="memo-empty">
                            <span class="memo-placeholder">
                                {{ $t('home.memoPlaceholder') }}
                            </span>
                        </div>
                    </div>
                </div>
            </el-scrollbar>
        </template>
    </CardWithHeader>

    <el-dialog
        v-model="dialogVisible"
        :title="dialogTitle"
        width="min(440px, 92vw)"
        append-to-body
        destroy-on-close
        :close-on-click-modal="false"
        @closed="clearForm"
    >
        <el-form label-position="top" @submit.prevent="submit" v-loading="submitting">
            <el-form-item v-if="dialogMode === 'settings'" :label="$t('memoLock.protection')">
                <el-switch v-model="form.enable" @change="needOldPassword = false" />
                <span class="input-help">{{ $t('memoLock.help', [IDLE_MINUTES]) }}</span>
            </el-form-item>
            <el-alert v-if="dialogMode === 'reset'" type="warning" :closable="false" class="mb-4">
                {{ $t('memoLock.resetConfirm') }}
            </el-alert>
            <el-form-item v-if="enabling" :label="$t('memoLock.passwordType')">
                <el-radio-group v-model="form.ownPassword" @change="clearPasswords">
                    <el-radio :value="false">{{ $t('memoLock.usePanel') }}</el-radio>
                    <el-radio :value="true">{{ $t('memoLock.useOwn') }}</el-radio>
                </el-radio-group>
                <span class="input-help">
                    {{ form.ownPassword ? $t('memoLock.ownHelp') : $t('memoLock.panelHelp') }}
                </span>
            </el-form-item>
            <el-alert v-if="enabling" type="warning" :closable="false" show-icon class="mb-4">
                {{ form.ownPassword ? $t('memoLock.forgotOwn') : $t('memoLock.forgotPanel') }}
            </el-alert>
            <el-form-item v-if="needsPassword" :label="passwordLabel">
                <el-input
                    v-model="form.password"
                    type="password"
                    show-password
                    autocomplete="new-password"
                    @keyup.enter="submit"
                />
                <span v-if="creatingPassword" class="input-help">
                    {{ $t('memoLock.passwordRule', [MIN_PASSWORD]) }}
                </span>
            </el-form-item>
            <el-form-item
                v-if="creatingPassword"
                :label="$t('memoLock.confirmPassword')"
                :error="mismatch ? $t('memoLock.passwordMismatch') : ''"
            >
                <el-input
                    v-model="form.confirm"
                    type="password"
                    show-password
                    autocomplete="new-password"
                    @keyup.enter="submit"
                />
            </el-form-item>
            <el-form-item v-if="needOldPassword" :label="$t('memoLock.oldPassword')">
                <el-input
                    v-model="form.oldPassword"
                    type="password"
                    show-password
                    autocomplete="new-password"
                    @keyup.enter="submit"
                />
                <span class="input-help">{{ $t('memoLock.oldPasswordHelp') }}</span>
            </el-form-item>
        </el-form>
        <template #footer>
            <el-button
                v-if="dialogMode !== 'reset' && isProtected && !unlocked"
                class="memo-reset"
                type="danger"
                link
                :disabled="submitting"
                @click="openDialog('reset')"
            >
                {{ $t('memoLock.reset') }}
            </el-button>
            <el-button v-if="dialogMode === 'settings' && unlocked" @click="lock">
                {{ $t('memoLock.lockNow') }}
            </el-button>
            <el-button @click="dialogVisible = false">{{ $t('commons.button.cancel') }}</el-button>
            <el-button :type="dialogMode === 'reset' ? 'danger' : 'primary'" :disabled="!canSubmit" @click="submit">
                {{ $t('commons.button.confirm') }}
            </el-button>
        </template>
    </el-dialog>
</template>

<script lang="ts" setup>
import { computed, onActivated, onBeforeUnmount, onDeactivated, onMounted, reactive, ref, watch } from 'vue';
import { useIdle } from '@vueuse/core';
import { Lock } from '@element-plus/icons-vue';
import CardWithHeader from '@/components/card-with-header/index.vue';
import MarkDownEditor from '@/components/mkdown-editor/index.vue';
import i18n from '@/lang';
import { MsgSuccess } from '@/utils/message';
import { getMemo, updateMemo } from '@/api/modules/setting';
import {
    disableMemoLock,
    enableMemoLock,
    getMemoLockStatus,
    resetMemoLock,
    saveProtectedMemo,
    unlockMemo,
} from '@/api/modules/memo-lock';

defineProps<{ canEdit: boolean }>();
// busy tells the dashboard to stop rotating the carousel while the user is typing.
const emit = defineEmits<{ (e: 'busy', value: boolean): void }>();

const IDLE_MINUTES = 5;
const IDLE_MS = IDLE_MINUTES * 60 * 1000;
// Same minimum as the backend.
const MIN_PASSWORD = 6;

type DialogMode = 'unlock' | 'settings' | 'reset';

const isProtected = ref(false);
const isOwnPassword = ref(false);
const unlocked = ref(false);
const content = ref('');
const editContent = ref('');
const editing = ref(false);
const saving = ref(false);

const dialogVisible = ref(false);
const dialogMode = ref<DialogMode>('unlock');
const submitting = ref(false);
const needOldPassword = ref(false);
const form = reactive({ enable: false, ownPassword: false, password: '', confirm: '', oldPassword: '' });

// The password is kept only while the memo is open, to be able to save it.
let sessionPassword = '';

const switchChanged = computed(() => form.enable !== isProtected.value);
const needsPassword = computed(() => dialogMode.value !== 'settings' || switchChanged.value);
const enabling = computed(() => dialogMode.value === 'settings' && form.enable && !isProtected.value);
const creatingPassword = computed(() => enabling.value && form.ownPassword);
const mismatch = computed(() => form.confirm !== '' && form.confirm !== form.password);
const dialogTitle = computed(() =>
    i18n.global.t(`memoLock.${dialogMode.value === 'settings' ? 'security' : dialogMode.value}`),
);
// Erasing the memo always takes the panel password.
const passwordLabel = computed(() => {
    const own = creatingPassword.value || (dialogMode.value !== 'reset' && isProtected.value && isOwnPassword.value);
    return i18n.global.t(own ? 'memoLock.memoPassword' : 'memoLock.password');
});
const canSubmit = computed(() => {
    if (submitting.value || !form.password) return false;
    if (needOldPassword.value && !form.oldPassword) return false;
    if (creatingPassword.value) {
        return [...form.password].length >= MIN_PASSWORD && form.confirm === form.password;
    }
    return dialogMode.value !== 'settings' || switchChanged.value;
});

const clearPasswords = () => {
    form.password = '';
    form.confirm = '';
    form.oldPassword = '';
};

const clearForm = () => {
    clearPasswords();
    form.ownPassword = false;
    needOldPassword.value = false;
};

const lock = () => {
    sessionPassword = '';
    dialogVisible.value = false;
    clearForm();
    if (!unlocked.value) return;
    unlocked.value = false;
    content.value = '';
    cancelEdit();
};

const load = async () => {
    try {
        const status = await getMemoLockStatus();
        isProtected.value = status.data.protected;
        isOwnPassword.value = status.data.ownPassword;
        if (isProtected.value) {
            if (!unlocked.value) content.value = '';
            return;
        }
        unlocked.value = false;
        sessionPassword = '';
        const res = await getMemo();
        content.value = res.data || '';
    } catch (error) {
        content.value = '';
    }
};

const startEdit = () => {
    editContent.value = content.value;
    editing.value = true;
};

const cancelEdit = () => {
    editing.value = false;
    editContent.value = '';
};

const save = async () => {
    saving.value = true;
    try {
        const value = editContent.value;
        const withLock = isProtected.value;
        if (withLock) {
            await saveProtectedMemo(sessionPassword, value);
        } else {
            await updateMemo(value);
        }
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        // The memo may have locked while saving: do not show it again.
        if (withLock && !unlocked.value) return;
        content.value = value;
        cancelEdit();
    } finally {
        saving.value = false;
    }
};

const openDialog = (mode: DialogMode) => {
    clearForm();
    dialogMode.value = mode;
    form.enable = isProtected.value;
    dialogVisible.value = true;
};

const submit = async () => {
    if (!canSubmit.value) return;
    submitting.value = true;
    try {
        if (dialogMode.value === 'unlock') {
            const res = await unlockMemo(form.password, form.oldPassword);
            if (res.data.needOldPassword) {
                needOldPassword.value = true;
                return;
            }
            sessionPassword = form.password;
            content.value = res.data.content;
            unlocked.value = true;
        } else if (dialogMode.value === 'reset') {
            await resetMemoLock(form.password);
            await load();
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        } else if (form.enable) {
            await enableMemoLock(form.password, form.ownPassword);
            isProtected.value = true;
            isOwnPassword.value = form.ownPassword;
            content.value = '';
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        } else {
            const res = await disableMemoLock(form.password, form.oldPassword);
            if (res.data.needOldPassword) {
                needOldPassword.value = true;
                return;
            }
            await load();
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        }
        dialogVisible.value = false;
    } finally {
        submitting.value = false;
    }
};

// Auto lock. lastActive is checked too, because timers do not run while the computer sleeps.
const { idle, lastActive } = useIdle(IDLE_MS, { listenForVisibilityChange: false });
watch(idle, (value) => {
    if (value) lock();
});
watch(lastActive, (now, before) => {
    if (now - before >= IDLE_MS) lock();
});

watch(
    () => editing.value || dialogVisible.value,
    (value) => emit('busy', value),
);

onMounted(load);
// Kept-alive tabs: lock when leaving the dashboard, refresh the state when coming back.
onDeactivated(lock);
onActivated(load);
onBeforeUnmount(() => {
    lock();
    emit('busy', false);
});
</script>

<style scoped lang="scss">
.memo-container {
    height: 270px;
}

.memo-card {
    height: 368px;
}

.memo-locked {
    height: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 12px;
    color: var(--el-text-color-placeholder);
}

.memo-content {
    min-height: 218px;
    border-radius: 4px;
    overflow-wrap: anywhere;

    :deep(.md-editor) {
        background-color: transparent;
    }

    :deep(.md-editor-content .md-editor-preview) {
        padding: 0;
        font-size: 14px;
        line-height: 1.6;
        word-break: break-word;
        white-space: pre-wrap;
    }

    :deep(.md-editor-preview p),
    :deep(.md-editor-preview li),
    :deep(.md-editor-preview table),
    :deep(.md-editor-preview blockquote),
    :deep(.md-editor-preview code) {
        font-size: 14px;
        line-height: 1.6;
    }

    :deep(.md-editor-preview h1),
    :deep(.md-editor-preview h2),
    :deep(.md-editor-preview h3),
    :deep(.md-editor-preview h4),
    :deep(.md-editor-preview h5),
    :deep(.md-editor-preview h6) {
        margin: 0.5em 0;
        font-size: 12px;
        line-height: 1.4;
    }
}

.memo-empty {
    min-height: 275px;
    padding-top: 15px;
}

.memo-placeholder {
    color: var(--el-text-color-placeholder);
    display: inline-block;
    font-size: 13px;
}

.memo-reset {
    float: left;
    margin-top: 8px;
}
</style>
