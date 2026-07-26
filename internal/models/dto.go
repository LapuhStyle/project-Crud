package models

type UserDTO struct {
	Email string `json:"email" validate:"required,min=7,max=20"`
	Pass  string `json:"pass" validate:"required,min=6,max=20"`
}

type UpperDTO struct {
	Type    string     `json:"type"`
	Payload PayloadDTO `json:"payload"`
}

type PayloadDTO struct {
	Text string `json:"text"`
}
