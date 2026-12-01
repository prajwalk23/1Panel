package dto

// fork: password protection of the dashboard memo. Passwords arrive encrypted with the
// panel public key, as on the login page.

type MemoLockStatus struct {
	Protected   bool `json:"protected"`
	OwnPassword bool `json:"ownPassword"`
}

type MemoLockEnable struct {
	Password string `json:"password" validate:"required"`
	// OwnPassword protects the memo with this password instead of the panel password.
	OwnPassword bool `json:"ownPassword"`
}

type MemoLockRequest struct {
	Password    string `json:"password" validate:"required"`
	OldPassword string `json:"oldPassword"`
}

type MemoLockSave struct {
	Password string `json:"password" validate:"required"`
	Content  string `json:"content" validate:"max=500"`
}

type MemoLockResult struct {
	NeedOldPassword bool   `json:"needOldPassword"`
	Content         string `json:"content"`
}
