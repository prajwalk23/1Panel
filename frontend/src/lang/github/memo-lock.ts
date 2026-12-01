// fork: messages of the dashboard memo protection (key `memoLock`).
export const memoLockEn = {
    security: 'Security',
    protection: 'Password protection',
    help: 'The memo is encrypted and a password is needed to open it. It locks when you leave or refresh the dashboard, or after {0} minutes without activity.',
    passwordType: 'Encrypt with',
    usePanel: 'Panel password',
    useOwn: 'Own password',
    panelHelp: 'Follows panel password changes. Anyone with root access to the server can still recover the memo.',
    ownHelp: 'A separate password that the panel does not store.',
    forgotOwn:
        'If you forget this password it cannot be reset and the memo cannot be recovered. You can only erase it.',
    forgotPanel:
        'If the panel password is reset because you forgot it, the memo still needs the old one. Without it the memo cannot be recovered, only erased.',
    locked: 'This memo is password protected',
    unlock: 'Unlock',
    lockNow: 'Lock now',
    password: 'Panel password',
    memoPassword: 'Memo password',
    confirmPassword: 'Confirm password',
    passwordRule: 'At least {0} characters',
    passwordMismatch: 'The passwords do not match',
    oldPassword: 'Previous panel password',
    oldPasswordHelp: 'The panel password changed since the memo was encrypted. Enter the previous one.',
    reset: 'Erase memo',
    resetConfirm:
        'A forgotten password cannot be reset. This permanently erases the memo and turns password protection off.',
};
