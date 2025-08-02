package Response

type FollowUserResponse struct {
	Message     string                `json:"message"`
	CurrentUser FollowUserData        `json:"current_user"`
	TargetUser  FollowUserData        `json:"target_user"`
}

type FollowUserData struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Followers int64  `json:"followers,omitempty"`
	Following int64  `json:"following,omitempty"`
}