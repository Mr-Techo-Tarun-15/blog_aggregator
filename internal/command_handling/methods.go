package commandHandling

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/Mr-Techo-Tarun-15/blog_aggregator/internal/database"
	"github.com/Mr-Techo-Tarun-15/blog_aggregator/internal/rss"
	"github.com/google/uuid"
)

func MiddlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {
	return func(s *State, cmd Command) error {
		user, err := s.Db.GetUser(context.Background(), sql.NullString{String: s.Cfg.CurrentUserName, Valid: true})
		if err != nil {
			return err
		}

		return handler(s, cmd, user)
	}
}

func HandlerLogin(s *State, cmd Command) error {
	if len(cmd.Arguments) == 0 {
		return fmt.Errorf("login command requires 1 argument: username")
	}

	username := cmd.Arguments[0]

	_, err := s.Db.GetUser(context.Background(), sql.NullString{String: username, Valid: true})
	if err == sql.ErrNoRows {
		return err
	}
	if err != nil {
		return fmt.Errorf("user does not exist")
	}

	err = s.Cfg.SetUser(cmd.Arguments[0])
	if err != nil {
		return err
	}

	fmt.Println("login successful\nuser has been set!")
	return nil
}

func HandlerRegister(s *State, cmd Command) error {
	if len(cmd.Arguments) < 1 {
		return fmt.Errorf("no user to register")
	}

	username := cmd.Arguments[0]

	_, err := s.Db.GetUser(context.Background(), sql.NullString{String: username, Valid: true})
	if err == nil {
		return fmt.Errorf("user already exists")
	}

	if err != sql.ErrNoRows {
		return err
	}

	newUser, err := s.Db.CreateUser(
		context.Background(),
		database.CreateUserParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name: sql.NullString{
				String: username,
				Valid:  true,
			},
		},
	)
	if err != nil {
		return err
	}

	fmt.Println(newUser)
	err = s.Cfg.SetUser(username)
	if err != nil {
		return err
	}

	fmt.Println("user has been created and registered")

	return nil
}

func HandlerReset(s *State, _ Command) error {
	err := s.Db.ClearTable(context.Background())
	if err != nil {
		fmt.Println("error: unable to clear database:")
		os.Exit(1)
		return err
	}
	fmt.Println("success! database cleared")
	return nil
}

func HandlerUsers(s *State, cmd Command) error {
	names, err := s.Db.GetUsers(context.Background())
	if err != nil {
		fmt.Println("problem attaining users")
		os.Exit(1)
		return err
	}

	for _, name := range names {
		if name.String == s.Cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", name.String)
		} else {
			fmt.Printf("* %s\n", name.String)
		}

	}
	return nil
}

func HandlerAgg(s *State, cmd Command) error {
	scrapeFeeds := func(s *State) (rss.RSSFeed, error) {
		nextFeed, err := s.Db.GetNextFeedToFetch(context.Background())
		if err != nil {
			return rss.RSSFeed{}, err
		}

		err = s.Db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
			LastFetchedAt: nextFeed.LastFetchedAt,
			UpdatedAt:     nextFeed.UpdatedAt,
			ID:            nextFeed.ID,
		},
		)
		if err != nil {
			return rss.RSSFeed{}, err
		}

		feed, err := s.Db.FeedFromURL(context.Background(), nextFeed.Url)
		if err != nil {
			return rss.RSSFeed{}, err
		}

		RSSFeed, err := rss.FetchFeed(context.Background(), feed.Url.String)
		if err != nil {
			return rss.RSSFeed{}, err
		}

		_, err = s.Db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       sql.NullString{String: feed.Name.String, Valid: feed.Name.Valid},
			Url:         sql.NullString{String: feed.Url.String, Valid: feed.Url.Valid},
			Description: sql.NullString{String: "", Valid: false},
			PublishedAt: time.Now(),
			FeedID:      uuid.NullUUID{UUID: feed.ID, Valid: true},
		})
		if err != nil {
			return rss.RSSFeed{}, err
		}

		return *RSSFeed, nil
	}

	if len(cmd.Arguments) < 1 {
		return fmt.Errorf("missing argument: 'time_between_reqs'")
	}

	if len(cmd.Arguments) > 1 {
		return fmt.Errorf("too many arguments, only 1 argument is required: 'time_between_reqs'")
	}

	timeBetweenRequests := cmd.Arguments[0]
	timeBetweenRequestsDuration, err := time.ParseDuration(timeBetweenRequests)
	if err != nil {
		return err
	}

	ticker := time.NewTicker(timeBetweenRequestsDuration)
	for ; ; <-ticker.C {
		newRSSFeed, err := scrapeFeeds(s)
		if err != nil {
			return err
		}

		fmt.Printf("Channel Title: %s\n", newRSSFeed.Channel.Title)
		fmt.Printf("Channel Description: %s\n", newRSSFeed.Channel.Description)
		for _, item := range newRSSFeed.Channel.Item {
			fmt.Printf("Title: %s\n", item.Title)
			fmt.Printf("Link: %s\n", item.Link)
			fmt.Printf("Description: %s\n", item.Description)
			fmt.Printf("PubDate: %s\n", item.PubDate)
		}
	}
}

func HandlerAddfeed(s *State, cmd Command, user database.User) error {
	if len(cmd.Arguments) < 2 {
		return fmt.Errorf("two arguemnts requried: feed name and url")
	}

	feedName := cmd.Arguments[0]
	url := cmd.Arguments[1]

	newFeed, err := s.Db.CreateFeed(
		context.Background(),
		database.CreateFeedParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      sql.NullString{String: feedName, Valid: true},
			Url:       sql.NullString{String: url, Valid: true},
			UserID:    uuid.NullUUID{UUID: user.ID, Valid: true},
		},
	)

	if err != nil {
		return err
	}

	s.Db.CreateFeedFollow(
		context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			UserID:    uuid.NullUUID{UUID: user.ID, Valid: true},
			FeedID:    uuid.NullUUID{UUID: newFeed.ID, Valid: true},
		},
	)

	fmt.Println(newFeed)

	return nil
}

func HandlerFeeds(s *State, cmd Command) error {
	feedsRowList, err := s.Db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	fmt.Println("\n--- Feeds ---")
	for _, feed := range feedsRowList {
		fmt.Printf("ID: %s\n", feed.ID.String())
		fmt.Printf("CreatedAt: %s\n", feed.CreatedAt.String())
		fmt.Printf("UpdatedAt: %s\n", feed.UpdatedAt.String())
		fmt.Printf("Name: %s\n", feed.Name.String)
		fmt.Printf("URL: %s\n", feed.Url.String)
		fmt.Printf("UserID: %s\n", feed.UserID.UUID.String())
		fmt.Printf("Maker: %s\n", feed.Name_2.String)
		fmt.Println("---------------------")
	}
	fmt.Print("\n")

	return nil
}

func HandlerFollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Arguments) < 1 {
		return fmt.Errorf("missing 'url' argument")
	}

	if len(cmd.Arguments) > 1 {
		return fmt.Errorf("too many arguments, only 1 argument is required: url")
	}

	url := cmd.Arguments[0]

	feed, err := s.Db.FeedFromURL(context.Background(), sql.NullString{String: url, Valid: true})
	if err != nil {
		return err
	}

	newFeedFollow, err := s.Db.CreateFeedFollow(
		context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			UserID:    uuid.NullUUID{UUID: user.ID, Valid: true},
			FeedID:    uuid.NullUUID{UUID: feed.ID, Valid: true},
		},
	)
	if err != nil {
		return err
	}

	fmt.Printf("Feed Name: %s\n", newFeedFollow.FeedName.String)
	fmt.Printf("Current user: %s\n", newFeedFollow.UserName.String)

	return nil
}

func HandlerFollowing(s *State, cmd Command, user database.User) error {

	feedFollowsForUserRowList, err := s.Db.GetFeedFollowsForUser(context.Background(), uuid.NullUUID{UUID: user.ID, Valid: true})
	if err != nil {
		return err
	}

	fmt.Printf("\n--- Feed Names %s is Following ---\n", user.Name.String)
	for _, feedFollowsForUserRow := range feedFollowsForUserRowList {
		fmt.Printf("* %s\n", feedFollowsForUserRow.FeedName.String)
	}

	return nil
}

func HandlerUnfollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Arguments) < 1 {
		return fmt.Errorf("missing 'url' argument")
	}

	if len(cmd.Arguments) > 1 {
		return fmt.Errorf("too many arguments, only 1 argument is required: url")
	}

	url := cmd.Arguments[0]

	feed, err := s.Db.FeedFromURL(context.Background(), sql.NullString{String: url, Valid: true})
	if err != nil {
		return err
	}

	err = s.Db.UnfollowFeed(
		context.Background(),
		database.UnfollowFeedParams{
			UserID: uuid.NullUUID{UUID: user.ID, Valid: true},
			FeedID: uuid.NullUUID{UUID: feed.ID, Valid: true},
		},
	)
	if err != nil {
		return err
	}

	fmt.Printf("User %s has unfollowed feed %s\n", user.Name.String, feed.Name.String)

	return nil
}

func HandlerBrowse(s *State, cmd Command) error {
	var limit int32
	if len(cmd.Arguments) > 1 {
		return fmt.Errorf("too many arguments, only 1 argument is required: limit")
	}

	if len(cmd.Arguments) == 1 {
		parsedLimit, err := strconv.ParseInt(cmd.Arguments[0], 10, 32)
		if err != nil {
			return fmt.Errorf("invalid limit argument: %w", err)
		}
		limit = int32(parsedLimit)
	} else {
		limit = 2
	}

	posts, err := s.Db.GetPosts(context.Background(), limit)
	if err != nil {
		return err
	}

	fmt.Printf("\n--- Posts (limit: %d) ---\n", limit)
	for _, post := range posts {
		fmt.Printf("ID: %s\n", post.ID.String())
		fmt.Printf("CreatedAt: %s\n", post.CreatedAt.String())
		fmt.Printf("UpdatedAt: %s\n", post.UpdatedAt.String())
		fmt.Printf("Title: %s\n", post.Title.String)
		fmt.Printf("URL: %s\n", post.Url.String)
		fmt.Printf("Description: %s\n", post.Description.String)
		fmt.Printf("PublishedAt: %s\n", post.PublishedAt.String())
		fmt.Printf("FeedID: %s\n", post.FeedID.UUID.String())
		fmt.Println("---------------------")
	}
	fmt.Print("\n")

	return nil
}
