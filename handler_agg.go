package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"
	"strings"
	"github.com/PotatoesInHD/GatorDontPlay/internal/database"
	"github.com/google/uuid"
)


func handlerAgg(s *state, cmd command) error {
  	if len(cmd.args) == 0 {
		return errors.New("command has no argument")
		}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("not a valid time: %w", err)
	}

	if timeBetweenRequests < 30*time.Second {
		return errors.New("duration must be at least 30s")
	}

	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()
	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func scrapeFeeds(s *state) error {
	//get next feed
	dbNextFeedToFetch, err := s.dbPtr.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("next feed to fetch failed: %w", err)
	}
	//mark as fetched
	dbMarkedFeed, err := s.dbPtr.MarkFeedFetched(context.Background(), dbNextFeedToFetch.ID)
	if err != nil {
		return fmt.Errorf("mark feed fetch failed: %w", err)
	}

	feed, err := fetchFeed(context.Background(), dbMarkedFeed.Url)
	if err != nil {
		return fmt.Errorf("fetch feed failed: %w", err)
	}

	for _, item := range feed.Channel.Item {
		//prepping param values
		timeNow := time.Now()
		//if time not valid will leave it as null
		pubTime := sql.NullTime{}
		t, err := time.Parse(time.UnixDate, item.PubDate)
		if err == nil {
			pubTime.Time = t
			pubTime.Valid = true
		}
		//if description empty will leave it as null
		description := sql.NullString{}
		if item.Description != "" {
		description.String = item.Description
		description.Valid = true
		}
		//loading up db create post params
		dbCreatePostParams := database.CreatePostParams{
			ID: 		uuid.New(),
			CreatedAt:	timeNow,
			UpdatedAt:  timeNow,
			Title:      item.Title,
			Url:        item.Link,
			Description:description,
			PublishedAt:pubTime,
			FeedID:     dbMarkedFeed.ID,
		}
		//create post.. if duplicate key just continue
		_, err = s.dbPtr.CreatePost(context.Background(), dbCreatePostParams)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				continue
			} else {
				log.Println("error creating post:", err)
			}
		}

	}

	return nil
}

func handlerBrowse(s *state, cmd command, dbUser database.User) error {
	limit := 2
	if len(cmd.args) > 0 {
		limitArg, err := strconv.Atoi(cmd.args[0])
		if err == nil {
			limit = limitArg
		}
	}

	dbGetPostsForUserParams := database.GetPostsForUserParams{
		UserID: dbUser.ID,
		Limit:  int32(limit),
	}

	posts, err := s.dbPtr.GetPostsForUser(context.Background(), dbGetPostsForUserParams)
	if err != nil {
		return fmt.Errorf("get posts for user failed: %w", err)
	}

	for _, post := range posts {
		fmt.Printf("Title: %s\n", post.Title)
		fmt.Printf("URL: %s\n", post.Url)
		fmt.Printf("Description: %s\n", post.Description.String)
	}

	return nil
}
