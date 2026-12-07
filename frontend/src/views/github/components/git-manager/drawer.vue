<template>
    <DrawerPro v-model="visible" :header="$t('github.gitManager')" :resource="resource" size="large">
        <GitManager
            v-if="visible"
            :runtime-id="runtimeId"
            :website-id="websiteId"
            :project-id="projectId"
            :project-name="resource"
        />
    </DrawerPro>
</template>

<script lang="ts" setup>
// fork: Git Manager in a drawer (runtime list and GitHub project list).
import { onDeactivated, ref, watch } from 'vue';
import GitManager from '@/views/github/components/git-manager/index.vue';

const visible = ref(false);
const resource = ref('');
const runtimeId = ref(0);
const websiteId = ref(0);
const projectId = ref(0);
const emit = defineEmits<{ (e: 'close'): void }>();

const acceptParams = (params: { runtimeId?: number; websiteId?: number; projectId?: number; name?: string }) => {
    projectId.value = params.projectId || 0;
    runtimeId.value = params.runtimeId || 0;
    websiteId.value = params.websiteId || 0;
    resource.value = params.name || '';
    visible.value = true;
};

// A cached page keeps its drawer on screen after a quick jump to another page.
onDeactivated(() => (visible.value = false));

watch(visible, (value) => {
    if (!value) {
        emit('close');
    }
});

defineExpose({ acceptParams });
</script>
