package response

import "go-contact-rest-api/entity"

type UserResponse struct {
	Username  string `json:"username"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at,omitempty"`
	UpdatedAt int64  `json:"updated_at,omitempty"`
}

func UserToResponse(user *entity.User) *UserResponse {
	return &UserResponse{
		Username: user.Username,
		Name:     user.Name,
	}
}

func GetUserResponse(user *entity.User) *UserResponse {
	return UserToResponse(user)
}
