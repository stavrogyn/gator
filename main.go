package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gogregator/internal/config"
	"gogregator/internal/database"
	"gogregator/pkg/rss"

	"github.com/google/uuid"

	_ "github.com/lib/pq"
)

type state struct {
	config *config.Config
	db     *database.Queries
}

type command struct {
	name string
	args []string
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		currentUserID := s.config.CurrentUserName

		currentUser, err := s.db.GetUserByName(context.Background(), currentUserID)
		if err != nil {
			return fmt.Errorf("failed to get current user: %w", err)
		}

		return handler(s, cmd, currentUser)
	}
}

func addFeed(s *state, cmd command, currentUser database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: addfeed <url>")
	}

	url := cmd.args[0]

	createdAt, updatedAt := time.Now(), time.Now()

	if feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		Url:       url,
		UserID:    currentUser.ID,
		Name:      currentUser.Name,
	}); err != nil {

		if strings.Contains(err.Error(), "pq: duplicate key value violates unique constraint \"feeds_url_key\"") {
			return fmt.Errorf("feed already exists")
		}

		return fmt.Errorf("failed to create feed: %w", err)
	} else {
		if _, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
			FeedID:    feed.ID,
			UserID:    currentUser.ID,
		}); err != nil {
			return fmt.Errorf("failed to create feed follow: %w", err)
		} else {
			fmt.Printf("Feed %s added successfully and followed by %s\n", feed.Name, currentUser.Name)
			return nil
		}
	}
}

func users(s *state, _ command) error {
	users, err := s.db.GetUsers(context.Background())

	currentUserName := s.config.CurrentUserName

	if err != nil {
		return fmt.Errorf("failed to get users: %w", err)
	}

	for _, user := range users {

		if user.Name == currentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil
}

func reset(s *state, _ command) error {
	if err := s.db.DeleteAllUsers(context.Background()); err != nil {
		return fmt.Errorf("failed to delete all users: %w", err)
	}

	fmt.Println("All users deleted")

	return nil
}

func register(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: register <username>")
	}

	username := cmd.args[0]

	if _, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	}); err != nil {

		if strings.Contains(err.Error(), "pq: duplicate key value violates unique constraint \"users_name_key\"") {
			return fmt.Errorf("user already exists")
		}

		return fmt.Errorf("failed to create user: %w", err)
	}

	if err := s.config.SetUser(username); err != nil {
		return fmt.Errorf("failed to set user into config: %w", err)
	}

	fmt.Printf("User %s created successfully\n", username)

	return nil
}

func login(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: login <username>")
	}

	username := cmd.args[0]

	if err := s.config.SetUser(username); err != nil {
		return fmt.Errorf("failed to set user into config: %w", err)
	}

	if _, err := s.db.GetUserByName(context.Background(), username); err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	fmt.Printf("Logged in as %s\n", username)

	return nil
}

type commands struct {
	cmds map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	if fn, ok := c.cmds[cmd.name]; ok {
		return fn(s, cmd)
	}

	return fmt.Errorf("unknown command: %s", cmd.name)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmds[name] = f
}

func feeds(s *state, _ command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get feeds: %w", err)
	}

	for _, feed := range feeds {
		fmt.Printf("* %s - %s - %s\n", feed.Name, feed.Url, feed.Name_2.String)
	}

	return nil
}

func scrapeFeeds(s *state) error {
	feedToFetch, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get next feed to fetch: %w", err)
	}

	feed, err := rss.FetchFeed(context.Background(), feedToFetch.Url)

	if err != nil {
		return fmt.Errorf("failed to fetch feed: %w", err)
	}

	if err := s.db.MarkFeedAsFetched(context.Background(), feedToFetch.ID); err != nil {
		return fmt.Errorf("failed to mark feed as fetched: %w", err)
	}

	for _, item := range feed.Channel.Item {
		publishedAt, err := time.Parse(time.RFC1123, item.PubDate)
		if err != nil {
			return fmt.Errorf("failed to parse published at: %w", err)
		}

		if _, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			FeedID:      feedToFetch.ID,
			PublishedAt: publishedAt,
		}); err != nil {
			if strings.Contains(err.Error(), "pq: duplicate key value violates unique constraint \"posts_url_key\"") {
				fmt.Printf("Post %s already exists\n", item.Title)
				continue
			}

			return fmt.Errorf("failed to create post: %w", err)
		}

		fmt.Printf("Post %s created successfully\n", item.Title)
		return nil
	}

	return nil
}

func agg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: agg <time_between_reqs>")
	}

	time_between_reqs := cmd.args[0]

	interval, err := time.ParseDuration(time_between_reqs)

	if err != nil {
		return fmt.Errorf("failed to parse time between requests: %w", err)
	} else {
		fmt.Printf("Collecting data every %s\n", interval)
	}

	ticker := time.NewTicker(interval)

	for range ticker.C {
		if err := scrapeFeeds(s); err != nil {
			return fmt.Errorf("failed to scrape feeds: %w", err)
		}
	}

	return nil
}

func unfollow(s *state, cmd command, currentUser database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: unfollow <url>")
	}

	url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("failed to get feed: %w", err)
	}

	err = s.db.DeleteFeedFollowByUserIDAndFeedID(context.Background(), database.DeleteFeedFollowByUserIDAndFeedIDParams{
		UserID: currentUser.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to delete feed follow: %w", err)
	} else {
		fmt.Printf("Feed %s unfollowed successfully by %s\n", feed.Name, currentUser.Name)
		return nil
	}
}

func follow(s *state, cmd command, currentUser database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: follow <feed_id>")
	}

	url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)

	if err != nil {
		return fmt.Errorf("failed to get feed: %w", err)
	}

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    feed.ID,
		UserID:    currentUser.ID,
	})

	if err != nil {
		return fmt.Errorf("failed to create feed follow: %w", err)
	}

	fmt.Printf("Feed %s followed successfully by %s\n", feed.Name, currentUser.Name)

	return nil
}

func following(s *state, _ command, currentUser database.User) error {
	following, err := s.db.GetFeedFollowsByUserID(context.Background(), currentUser.ID)
	if err != nil {
		return fmt.Errorf("failed to get following: %w", err)
	}

	for _, following := range following {
		fmt.Printf("* %s - %s - %s\n", following.Name, following.Url, following.Name_2)
	}

	return nil
}

func browse(s *state, cmd command, currentUser database.User) error {
	var limit int32 = 2

	if len(cmd.args) > 0 {
		passedLimit, err := strconv.ParseInt(cmd.args[0], 10, 32)
		if err != nil {
			return fmt.Errorf("failed to parse limit: %w", err)
		}
		limit = int32(passedLimit)
	}

	posts, err := s.db.GetPostsByUserID(context.Background(), database.GetPostsByUserIDParams{
		UserID: currentUser.ID,
		Limit:  limit,
	})
	if err != nil {
		return fmt.Errorf("failed to get posts: %w", err)
	}

	for _, post := range posts {
		fmt.Printf("* %s - %s - %s\n", post.Title, post.Url, post.PublishedAt.Format(time.RFC1123))
	}

	return nil
}

func main() {
	config, err := config.Read()

	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
		os.Exit(1)
	}

	db, err := sql.Open("postgres", config.DBUrl)

	if err != nil {
		fmt.Printf("Error opening database: %v\n", err)
		os.Exit(1)
	}

	defer db.Close()

	dbQueries := database.New(db)

	s := &state{config: config, db: dbQueries}

	commands := &commands{cmds: make(map[string]func(*state, command) error)}

	commands.register("login", login)
	commands.register("register", register)
	commands.register("reset", reset)
	commands.register("users", users)
	commands.register("agg", agg)
	commands.register("addfeed", middlewareLoggedIn(addFeed))
	commands.register("feeds", feeds)
	commands.register("follow", middlewareLoggedIn(follow))
	commands.register("following", middlewareLoggedIn(following))
	commands.register("unfollow", middlewareLoggedIn(unfollow))
	commands.register("browse", middlewareLoggedIn(browse))

	args := os.Args[1:]

	if len(args) == 0 {
		fmt.Println("Usage: gogregator <command>")
		os.Exit(1)
	}

	if err := commands.run(s, command{name: args[0], args: args[1:]}); err != nil {
		fmt.Printf("Error running command: %v\n", err)
		os.Exit(1)
	}

}
