<template>
    <el-alert v-if="address && isLocalAddress(address)" type="warning" :closable="false">
        <template #title>{{ $t('github.webhookLocalAddress') }}</template>
        <el-link icon="Position" type="primary" @click="jumpToPath(router, '/settings/panel')">
            {{ $t('firewall.quickJump') }}
        </el-link>
    </el-alert>
</template>

<script lang="ts" setup>
// fork: warns that a git host cannot reach the webhook address shown to the admin.
import { useRouter } from 'vue-router';
import { jumpToPath } from '@/utils/router';
import { isLocalAddress } from '@/views/github/helper';

defineProps({
    address: {
        type: String,
        default: '',
    },
});

const router = useRouter();
</script>
