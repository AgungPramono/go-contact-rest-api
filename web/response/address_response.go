package response

import "go-contact-rest-api/entity"

type AddressResponse struct {
	Id         string `json:"id"`
	Street     string `json:"street"`
	City       string `json:"city"`
	Province   string `json:"province"`
	Country    string `json:"country"`
	PostalCode string `json:"postalCode"`
}

func ToAddressResponse(address *entity.Address) *AddressResponse {
	return &AddressResponse{
		Id:         address.ID,
		Street:     address.Street,
		City:       address.City,
		Province:   address.Province,
		Country:    address.Country,
		PostalCode: address.PostalCode,
	}
}
