package user

type User struct {
	ID    uint   `json:"id" gorm:"primaryKey"`
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" gorm:"unique" validate:"required,email"`
}
