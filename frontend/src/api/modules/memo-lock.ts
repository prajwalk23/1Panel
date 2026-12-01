// fork: password protection of the dashboard memo (core settings endpoints).
import http from '@/api';
import { encryptPassword } from '@/utils/auth';

export namespace MemoLock {
    export interface Status {
        protected: boolean;
        ownPassword: boolean;
    }
    export interface Result {
        needOldPassword: boolean;
        content: string;
    }
}

const credentials = (password: string, oldPassword = '') => ({
    password: encryptPassword(password),
    oldPassword: encryptPassword(oldPassword),
});

export const getMemoLockStatus = () => {
    return http.get<MemoLock.Status>(`/core/settings/memo-lock`);
};

export const enableMemoLock = (password: string, ownPassword: boolean) => {
    return http.post(`/core/settings/memo-lock/enable`, { password: encryptPassword(password), ownPassword });
};

export const unlockMemo = (password: string, oldPassword?: string) => {
    return http.post<MemoLock.Result>(`/core/settings/memo-lock/unlock`, credentials(password, oldPassword));
};

export const saveProtectedMemo = (password: string, content: string) => {
    return http.post(`/core/settings/memo-lock/save`, { password: encryptPassword(password), content });
};

export const disableMemoLock = (password: string, oldPassword?: string) => {
    return http.post<MemoLock.Result>(`/core/settings/memo-lock/disable`, credentials(password, oldPassword));
};

export const resetMemoLock = (password: string) => {
    return http.post(`/core/settings/memo-lock/reset`, credentials(password));
};
