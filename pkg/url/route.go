package url

import (
	"context"
	"fmt"
	"time"

	"git.github.com/awga0922/url-shortener/pkg/cache"
	"github.com/gofiber/fiber/v2"
	redis "github.com/redis/go-redis/v9"
	log "github.com/sirupsen/logrus"
)

type RouteRegistry struct {
	m *Manager
}

func NewRouteRegistry(m *Manager) *RouteRegistry {
	return &RouteRegistry{
		m: m,
	}
}

func (r *RouteRegistry) RegisterRoutes(router fiber.Router) {
	router.Post("/v1/shorten", r.createShortUrl())
	router.Delete("/v1/shorten/:id", r.deleteShortUrl())
	router.Put("/v1/shorten/:id", r.updateShortUrl())
	router.Get("/v1/shorten/:id", r.getOriginalUrl())
	router.Get("/v1/shorten/:id/stats", r.getAccessCount())
	router.Get("/v1/shorten/:code/redirect", r.redirectShortURL())

}

func (r *RouteRegistry) createShortUrl() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		log.Info("Creating new short URL")
		var shortUrlRequest *urlRequest
		if err := c.BodyParser(&shortUrlRequest); err != nil {
			log.Errorf("failed to parse short URL request: %+v", err)
			return err
		}
		if shortUrlRequest.URL == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "URL is required"})
		}
		response, err := r.m.insertShortUrl(ctx, shortUrlRequest)
		if err != nil {
			log.Errorf("failed to insert short URL: %+v", err)
			return err
		}
		log.Infof("Short URL created successfully: %+v", response)

		return c.Status(fiber.StatusCreated).JSON(response)
	}
}

func (r *RouteRegistry) updateShortUrl() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		id := c.Params("id")
		log.Infof("updating existing %s short URL", id)
		if id == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID is required"})
		}
		var shortUrlRequest *urlRequest
		if err := c.BodyParser(&shortUrlRequest); err != nil {
			log.Errorf("failed to parse short URL request: %+v", err)
			return err
		}
		if shortUrlRequest.URL == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "URL is required"})
		}
		response, err := r.m.updateShortUrl(ctx, shortUrlRequest, id)
		if err != nil {
			if err == ErrNotFound {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": fmt.Sprintf("Short_URL with ID %s not found", id)})
			}
			log.Errorf("failed to insert short URL: %+v", err)
			return err
		}
		log.Infof("Short URL updated successfully: %+v", response)

		return c.Status(fiber.StatusOK).JSON(response)
	}
}

func (r *RouteRegistry) deleteShortUrl() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		log.Info("Deleting short URL")
		id := c.Params("id")
		err := r.m.deleteShortUrl(ctx, id)
		if err != nil {
			if err == ErrNotFound {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": fmt.Sprintf("Short_URL with ID %s not found", id)})
			}
		}
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": fmt.Sprintf("Short_URL with ID %s deleted", id)})
	}
}

func (r *RouteRegistry) getOriginalUrl() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		id := c.Params("id")
		log.Infof("fetching original url for %s short URL", id)
		if id == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID is required"})
		}
		response, err := r.m.getOriginalUrl(ctx, id)
		if err != nil {
			if err == ErrNotFound {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": fmt.Sprintf("Short_URL with ID %s not found", id)})
			}
			log.Errorf("failed to get Original URL: %+v", err)
			return err
		}
		log.Infof("Original URL found successfully: %+v", response)

		return c.Status(fiber.StatusOK).JSON(response)
	}
}

func (r *RouteRegistry) getAccessCount() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		id := c.Params("id")
		log.Infof("fetching access count for %s short URL", id)
		if id == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID is required"})
		}
		response, err := r.m.getAccessCount(ctx, id)
		if err != nil {
			if err == ErrNotFound {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": fmt.Sprintf("Short_URL with ID %s not found", id)})
			}
			log.Errorf("failed to get Original URL: %+v", err)
			return err
		}
		log.Infof("data found successfully: %+v", response)

		return c.Status(fiber.StatusOK).JSON(response)
	}
}

func (r *RouteRegistry) redirectShortURL() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		code := c.Params("code")

		keyURL := "shortcode:" + code
		keyCount := "accesscount:" + code

		url, err := cache.Rdb.Get(ctx, keyURL).Result()
		if err == redis.Nil {
			// Not in cache, fetch from DB
			response, err := r.m.getAccessCount(ctx, code)
			if err != nil {
				log.Errorf("failed to get Original URL: %+v", err)
				return c.Status(fiber.StatusNotFound).SendString("Not found")
			}
			url = response.URL
			accesscount := response.AccessCount
			// Store URL and initial access count in Redis with 24h TTL
			pipe := cache.Rdb.TxPipeline()
			pipe.Set(ctx, keyURL, url, 24*time.Hour)
			pipe.Set(ctx, keyCount, accesscount+1, 24*time.Hour)
			_, _ = pipe.Exec(ctx)

		} else if err != nil {
			log.Errorf("cache error: %+v", err)
			return err

		} else {
			// URL exists in cache → increment count & refresh TTL for both
			pipe := cache.Rdb.TxPipeline()
			pipe.Incr(ctx, keyCount)
			pipe.Expire(ctx, keyURL, 24*time.Hour)
			pipe.Expire(ctx, keyCount, 24*time.Hour)
			_, _ = pipe.Exec(ctx)
		}
		go func(shortCode string) {
			bgCtx := context.Background()
			if err := r.m.incrementAccessCount(bgCtx, shortCode); err != nil {
				log.Errorf("failed to increment DB access count for %s: %+v", shortCode, err)
			}
		}(code)
		return c.Redirect(url, fiber.StatusFound)
	}
}
