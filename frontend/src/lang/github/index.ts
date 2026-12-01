// fork: merges the GitHub section messages into a locale. Locales without
// their own file fall back to English through vue-i18n's fallbackLocale.
import en from './en';
import { memoryLimitEn } from './memory-limit';
import { memoLockEn } from './memo-lock';

type LocaleMessage = Record<string, unknown>;

const githubMessages: Record<string, LocaleMessage> = { en };
const memoryLimitMessages: Record<string, LocaleMessage> = { en: memoryLimitEn };
const memoLockMessages: Record<string, LocaleMessage> = { en: memoLockEn };

export const withGithubMessages = (locale: string, messages: LocaleMessage): LocaleMessage => {
    const extra = githubMessages[locale];
    const memoryLimit = memoryLimitMessages[locale];
    const memoLock = memoLockMessages[locale];
    let merged: LocaleMessage = extra ? { ...messages, github: extra } : messages;
    if (memoryLimit) merged = { ...merged, memoryLimit };
    return memoLock ? { ...merged, memoLock } : merged;
};
