package user

import (
	"context"

	"keel-api/internal/database"
	"keel-api/internal/ent"
	"keel-api/internal/ent/user"
)

type Repo struct{}

func (r Repo) FindByOpenID(ctx context.Context, openID string) (*ent.User, error) {

	user, err := database.DB.User.
		Query().
		Where(
			user.OpenidEQ(openID),
			user.DeletedAtIsNil(),
		).
		Only(ctx)

	if err != nil {
		return nil, err
	}

	return user, nil
}
