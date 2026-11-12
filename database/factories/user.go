// Package factories holds the application's model factories, which make
// models with fake values for tests and seeders.
package factories

import (
	"time"

	"github.com/laravel/go-framework/factory"

	"app/models"
)

// User makes a verified user whose password is "password".
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(time.Now()),
		Password:        fake.Password(),
	}
})

// Unverified makes the user's email address unverified.
func Unverified(user *models.User) {
	user.EmailVerifiedAt = nil
}
