package user

import (
	"context"
	"fmt"
	"log"
	"sync"

	"firebase.google.com/go/v4/db"
)

type FirebaseUserRepository struct {
	mu 		sync.Mutex
	db		*db.Client
}

func NewFirebaseUserRepository(db *db.Client) *FirebaseUserRepository {
	return &FirebaseUserRepository{
		db: db,
	}
}

func (r *FirebaseUserRepository) Save(id string, user User) {
	ctx := context.Background()
	ref := r.db.NewRef(fmt.Sprintf("users/%s", id))

    if err := ref.Set(ctx, user); err != nil {
        log.Fatal(err)
    }
}

func (r *FirebaseUserRepository) GetByID(id string) User {
	ctx := context.Background()
	ref := r.db.NewRef(fmt.Sprintf("users/%s", id))

	var user User
	if err := ref.Get(ctx, &user); err != nil {
        log.Fatal(err)
    }

	return user
}

