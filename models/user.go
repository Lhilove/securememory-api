package models

type User struct {
	UserId   string `json:"userid"`
	FullName string `json:"fullname"`
	Email    string `json:"email"`
	Age      int    `json:"age"`
	Password string `json:"-"`
}

// fake db
var Users []User

// middleware
func (u *User) IsEmpty() bool {
	// return true if course name is empty
	// return u.UserId == "" && u.FullName == ""
	return u.FullName == ""
}
