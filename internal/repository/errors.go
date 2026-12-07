package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/Aakash-Gupta101/bookstore-api/internal/service"
)

func translateError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return service.ErrNotFound
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return fmt.Errorf("%w: author does not exist", service.ErrInvalidInput)
	default:
		return err
	}
}
