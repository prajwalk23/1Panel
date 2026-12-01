// fork: small shared helpers of the GitHub views.
import i18n from '@/lang';

export const statusType = (status: string): '' | 'success' | 'danger' | 'warning' | 'info' => {
    switch (status) {
        case 'success':
            return 'success';
        case 'failed':
            return 'danger';
        case 'running':
        case 'waiting':
            return 'warning';
        case 'canceled':
        case 'skipped':
            return 'info';
    }
    return '';
};

export const statusLabel = (status: string): string => {
    if (!status) {
        return i18n.global.t('github.never');
    }
    const key = 'github.status' + status.charAt(0).toUpperCase() + status.slice(1);
    const label = i18n.global.t(key);
    return label === key ? status : label;
};

export const shortCommit = (commit: string): string => {
    return commit ? commit.substring(0, 7) : '-';
};

export const isZeroTime = (value: string): boolean => {
    return !value || value.startsWith('0001-01-01');
};

export const formatTime = (value: string): string => {
    if (isZeroTime(value)) {
        return '-';
    }
    const date = new Date(value);
    if (isNaN(date.getTime())) {
        return value;
    }
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(
        date.getMinutes(),
    )}:${pad(date.getSeconds())}`;
};

export const formatDuration = (start: string, end: string): string => {
    if (isZeroTime(start) || isZeroTime(end)) {
        return '-';
    }
    const seconds = Math.max(0, Math.round((new Date(end).getTime() - new Date(start).getTime()) / 1000));
    if (seconds < 60) {
        return `${seconds}s`;
    }
    const minutes = Math.floor(seconds / 60);
    return `${minutes}m ${seconds % 60}s`;
};

export const formatMillis = (ms: number): string => {
    if (!ms || ms < 0) {
        return '-';
    }
    const seconds = ms / 1000;
    if (seconds < 60) {
        return `${seconds.toFixed(seconds < 10 ? 2 : 0)}s`;
    }
    const minutes = Math.floor(seconds / 60);
    return `${minutes}m ${Math.round(seconds % 60)}s`;
};

export const triggerLabel = (trigger: string): string => {
    const map: Record<string, string> = {
        webhook: 'github.triggerWebhook',
        manual: 'github.triggerManual',
        rollback: 'github.triggerRollback',
        create: 'github.triggerCreate',
        boot: 'github.triggerBoot',
    };
    return map[trigger] ? i18n.global.t(map[trigger]) : trigger;
};

// True when a git host on the internet cannot reach the address: localhost, a private or
// link-local IP, a host name without a dot, or something that is not a URL at all.
export const isLocalAddress = (address: string): boolean => {
    let host = '';
    try {
        host = new URL(address).hostname.toLowerCase().replace(/^\[|\]$/g, '');
    } catch {
        return true;
    }
    if (host.includes(':')) {
        return host === '::' || host === '::1' || /^(f[cd][0-9a-f]{2}|fe[89ab][0-9a-f]):/.test(host);
    }
    const ipv4 = host.match(/^(\d+)\.(\d+)\.\d+\.\d+$/);
    if (ipv4) {
        const [a, b] = [Number(ipv4[1]), Number(ipv4[2])];
        return (
            a === 0 ||
            a === 10 ||
            a === 127 ||
            (a === 100 && b >= 64 && b <= 127) ||
            (a === 169 && b === 254) ||
            (a === 172 && b >= 16 && b <= 31) ||
            (a === 192 && b === 168)
        );
    }
    return !host.includes('.') || /\.(localhost|local|lan|internal|home\.arpa)$/.test(host);
};

// The server's address (bound domain, else system address) wins over the address in the browser
// when a domain is bound, or when the browser one is local and the server one is not.
const preferPanelAddress = (address: string, bindDomain: boolean): boolean =>
    bindDomain || (isLocalAddress(window.location.origin) && !isLocalAddress(address));

export const webhookDisplayBase = (base: string, bindDomain: boolean): string =>
    preferPanelAddress(base, bindDomain) ? base : window.location.origin;

// The webhook URL as the admin should paste it (the server cannot always know the address the
// admin uses, so the browser address is the default).
export const webhookDisplayURL = (info?: { url: string; path: string; bindDomain: boolean }): string => {
    if (!info || !info.path) {
        return '';
    }
    return preferPanelAddress(info.url, info.bindDomain) ? info.url : window.location.origin + info.path;
};
