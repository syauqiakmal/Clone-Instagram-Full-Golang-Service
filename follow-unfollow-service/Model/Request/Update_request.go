package Request


type UpdateRequest struct {
	Email 		string `json:"email" binding:"required"`
	Password 	string `json:"password" binding:"required"`
	Username    string `json:"username" binding:"required"`
    FullName    string `json:"fullname"`
    Bio         string `json:"bio"`
    Avatar      string `json:"avatar"`	
}