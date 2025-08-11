package response

type Auth struct {
	Id             string `json:"id,omitempty"`
	Username       string
	TokenExpiredAt int64
}
