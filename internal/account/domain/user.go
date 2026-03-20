package domain

import "time"

var EmptyUser User

type User struct {
	ID        int64     `db:"id"`
	Username  string    `db:"username"`
	Password  string    `db:"password"`
	Email     string    `db:"email"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func NewUser(username, password, email string) (User, error) {
	hashedPassword, err := HashPassword(password)
	if err != nil {
		return EmptyUser, err
	}

	return User{
		Username:  username,
		Password:  hashedPassword,
		Email:     email,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}, nil
}
