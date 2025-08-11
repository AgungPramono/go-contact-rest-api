package response

type Auth struct {
	Id             string
	Username       string
	TokenExpiredAt int64
}
