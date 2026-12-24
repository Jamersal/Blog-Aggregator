package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"errors"

	"log"

	"github.com/Jamersal/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	fmt.Printf("Fetching feed: %s\n", feed.Name)
	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		return err
	}

	parsedFeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}
	for _, item := range parsedFeed.Channel.Item {
		var publishedAt sql.NullTime
		var parsedTime time.Time
		id := uuid.New()
		now := time.Now()
		parsedTime, err = time.Parse(time.RFC1123, item.PubDate)

		if err != nil {
			parsedTime, err = time.Parse(time.RFC822, item.PubDate)
		}
		if err != nil {
			parsedTime, err = time.Parse(time.RFC3339, item.PubDate)

		}
		if err == nil {
			publishedAt.Time = parsedTime
			publishedAt.Valid = true
		}

		params := database.CreatePostParams{
			ID:        id,
			CreatedAt: now,
			UpdatedAt: now,
			Title: sql.NullString{
				String: item.Title,
				Valid:  true,
			},
			Url: sql.NullString{
				String: item.Link,
				Valid:  true,
			},
			Description: sql.NullString{
				String: item.Description,
				Valid:  true,
			},
			PublishedAt: publishedAt,
			FeedID:      feed.ID,
		}
		_, err = s.db.CreatePost(context.Background(), params)
		var PostError *pq.Error
		if err != nil {

			if errors.As(err, &PostError) && PostError.Code == "23505" {

				continue
			}
			log.Println(err)
			continue
		}
		fmt.Printf("Found post: %s\n", item.Title)

	}
	return nil

}
