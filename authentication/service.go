package authentication

import (
	"expanse-tracker/internal/database"

	"expanse-tracker/utils"

	"github.com/go-playground/validator/v10"
)

func LoginService(loginData LoginData) (string, error) {
	var user User
	if err := database.DB.Where("username = ?", loginData.Username).First(&user).Error; err != nil {
		return "", err
	}

	checkPassword := utils.CheckPasswordHash(loginData.Password, user.Password)
	if !checkPassword {
		return "", utils.ErrInvalidPassword
	}

	
	token := utils.GenerateJWT(user.Username, user.Email, user.ID)

	return token, nil
}

func RegisterService(registerData RegisterData) (User, error) {
	var user User
if err := utils.Validate.Struct(registerData); err != nil {
	errs := err.(validator.ValidationErrors)
	errors := make(map[string]string)

	for _, e := range errs {
		field, tag := e.Field(), e.Tag()

		switch field {
		case "Username":
			switch tag {
			case "required":
				errors["username"] = "Username is required"
			case "min":
				errors["username"] = "Username must be at least 6 characters"
			case "max":
				errors["username"] = "Username must be at most 20 characters"
			case "username":
				errors["username"] = "Username must only contain letters and numbers"
			}

		case "Password":
			switch tag {
			case "required":
				errors["password"] = "Password is required"
			case "min":
				errors["password"] = "Password must be at least 8 characters"
			case "max":
				errors["password"] = "Password must be at most 64 characters"
			case "password":
				errors["password"] = "Password must include at least 1 uppercase, 1 lowercase, 1 number, and 1 special character"
			}

		case "Email":
			if tag == "required" || tag == "email" {
				errors["email"] = "Please provide a valid email address"
			}

		case "Name":
			if tag == "required" {
				errors["name"] = "Name is required"
			}
		}
	}
	return user, &utils.ValidationError{Errors: errors}
}

	hashedPassword, err := utils.HashedPassword(registerData.Password)
	if err != nil {
		return user, err
	}
    	user = User{
		Username: registerData.Username,
		Password: hashedPassword,
		Email:    registerData.Email,
		Name:     registerData.Name,
	}

	if err := database.DB.Table("users").Create(&user).Error; err != nil {
		return user, err
	}

	return user , err
}