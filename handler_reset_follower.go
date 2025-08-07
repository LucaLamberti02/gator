package main

import (
	"context"
	"fmt"

	"github.com/LucaLamberti/gator/internal/database"
)

func handlerREsetFollower(s *state, cmd command, user database.User) error {

	err := s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		Url: cmd.Args[0],
		ID:  user.ID,
	})
	if err != nil {
		return fmt.Errorf("did not delete")
	}
	return nil

}
