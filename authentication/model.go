package authentication

type LoginData struct {
	Username string `json:"username"`
	Password string `json:"password" gorm:"-"`
}

type RegisterData struct {
	Username string `json:"username" validate:"required,min=6,max=20,username"`
	Password string `json:"password" validate:"required,min=8,max=64,password"`
	Email    string `json:"email" validate:"required,email"`
	Name     string `json:"name" validate:"required"`
}

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-" gorm:"column:password_hash"`
	Email    string `json:"email"`
	Name     string `json:"name"`
}