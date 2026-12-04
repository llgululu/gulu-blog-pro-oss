package service

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

type accountUsers struct {
	user     model.User
	conflict bool
}

func (r *accountUsers) FindByID(context.Context, primitive.ObjectID) (*model.User, error) {
	u := r.user
	return &u, nil
}
func (r *accountUsers) FindByUsername(_ context.Context, name string) (*model.User, error) {
	if name != r.user.Username {
		return nil, mongo.ErrNoDocuments
	}
	u := r.user
	return &u, nil
}
func (r *accountUsers) UpdateUsername(_ context.Context, _ primitive.ObjectID, name string) error {
	if r.conflict {
		return mongo.WriteException{WriteErrors: mongo.WriteErrors{{Code: 11000}}}
	}
	r.user.Username = name
	return nil
}
func (r *accountUsers) UpdateRefreshToken(_ context.Context, _ primitive.ObjectID, token string) error {
	r.user.RefreshToken = token
	return nil
}
func (r *accountUsers) ClearRefreshToken(context.Context, primitive.ObjectID) error {
	r.user.RefreshToken = ""
	return nil
}

func TestChangeUsernameValidatesPasswordAndPreservesIdentity(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct password"), bcrypt.MinCost)
	for _, tc := range []struct {
		name, username, password string
		conflict, wantErr        bool
	}{
		{"rename", "new-admin", "correct password", false, false},
		{"trim username", " new-admin ", "correct password", false, false},
		{"wrong password", "new-admin", "wrong", false, true},
		{"empty password", "new-admin", "", false, true},
		{"empty username", "", "correct password", false, true},
		{"short username", "ab", "correct password", false, true},
		{"whitespace", "new admin", "correct password", false, true},
		{"duplicate", "new-admin", "correct password", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := primitive.NewObjectID()
			r := &accountUsers{user: model.User{ID: id, Username: "admin", Password: string(hash), RefreshToken: "existing-session"}, conflict: tc.conflict}
			s := &AuthService{userRepo: r}
			user, err := s.ChangeUsername(context.Background(), id, tc.username, tc.password)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				if r.user.Username != "admin" {
					t.Fatal("failed change mutated username")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if user.Username != "new-admin" || r.user.Username != "new-admin" {
				t.Fatal("username not persisted")
			}
			if user.ID != id || r.user.Password != string(hash) || r.user.RefreshToken != "existing-session" {
				t.Fatal("rename changed identity, password, or session")
			}
			if _, err := r.FindByUsername(context.Background(), "admin"); err == nil {
				t.Fatal("old username still resolves")
			}
		})
	}
}
