// Package models holds the application's models, one file per table.
package models

import (
	"time"

	"github.com/laravel/go-framework/feature"
	"github.com/laravel/go-framework/mail"
)

// User is a person with an account in the application.
type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// FeatureScope is the key that feature flags store the user's values under.
func (u *User) FeatureScope() string {
	return feature.KeyOf("User", u.ID)
}

// MailAddress returns the address that email to the user goes to, so a
// user is a mail recipient, as in r.Mailer().To(user).
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}
