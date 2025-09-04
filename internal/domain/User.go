package domain

type User struct {
	ID uint `json:"id"`
	FirstName uint `json:"first_name"`
	LastName uint `json:"last_name"`
	Email uint `json:"email"`
	Phone uint `json:"phone"`
	Password uint `json:"password"`
	Code uint `json:"code"`
	Expiry uint `json:"expiry"`
	Verified uint `json:"verified"`
	UserType uint `json:"user_type"`
}