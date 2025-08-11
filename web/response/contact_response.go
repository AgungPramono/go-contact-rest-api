package response

import "go-contact-rest-api/entity"

type ContactResponse struct {
	Id        string `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
}

func ToContactResponse(contact *entity.Contact) (*ContactResponse, error) {
	return &ContactResponse{
		Id:        contact.ID,
		FirstName: contact.FirstName,
		LastName:  contact.LastName,
		Phone:     contact.Phone,
		Email:     contact.Email,
	}, nil
}
