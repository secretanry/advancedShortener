package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/wb-go/wbf/dbpg"

	"base/modules/monitoring"
	"base/services/url_shortener"
)

type URLShortenerRepositoryImpl struct {
	wbfDB *dbpg.DB
}

func NewURLShortenerRepository(wbfDB *dbpg.DB) url_shortener.URLShortenerRepository {
	return &URLShortenerRepositoryImpl{
		wbfDB: wbfDB,
	}
}

func (r *URLShortenerRepositoryImpl) CreateShortURL(ctx context.Context, shortURL *url_shortener.ShortURL) error {
	logger := monitoring.GetLogger()
	logger.Debug().
		Str("short_code", shortURL.ShortCode).
		Str("original_url", shortURL.OriginalURL).
		Interface("custom_code", shortURL.CustomCode).
		Msg("Creating short URL in database")

	insertQuery := `INSERT INTO short_urls (short_code, original_url, custom_code, created_at, updated_at, expires_at, is_active, click_count)
                    VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`

	createdAt := time.Now().UTC()
	updatedAt := createdAt

	var expiresAt *time.Time
	if shortURL.ExpiresAt != nil {
		expiresAt = shortURL.ExpiresAt
	}

	err := r.wbfDB.Master.QueryRowContext(ctx, insertQuery,
		shortURL.ShortCode, shortURL.OriginalURL, shortURL.CustomCode,
		createdAt, updatedAt, expiresAt, shortURL.IsActive, shortURL.ClickCount).Scan(&shortURL.ID)

	if err != nil {
		logger.Error().
			Str("short_code", shortURL.ShortCode).
			Err(err).
			Msg("Failed to create short URL in database")
		return fmt.Errorf("failed to create short URL: %w", err)
	}

	shortURL.CreatedAt = createdAt
	shortURL.UpdatedAt = updatedAt

	logger.Debug().
		Str("short_code", shortURL.ShortCode).
		Uint("id", shortURL.ID).
		Msg("Short URL created successfully in database")

	return nil
}

func (r *URLShortenerRepositoryImpl) GetShortURLByCode(ctx context.Context, code string) (*url_shortener.ShortURL, error) {
	logger := monitoring.GetLogger()
	logger.Debug().
		Str("short_code", code).
		Msg("Querying short URL by code")

	query := `SELECT id, short_code, original_url, custom_code, created_at, updated_at, expires_at, is_active, click_count 
              FROM short_urls WHERE short_code = $1 AND is_active = true`

	var (
		shortURL  url_shortener.ShortURL
		expiresAt sql.NullTime
	)

	row := r.wbfDB.Master.QueryRowContext(ctx, query, code)

	err := row.Scan(
		&shortURL.ID, &shortURL.ShortCode, &shortURL.OriginalURL, &shortURL.CustomCode,
		&shortURL.CreatedAt, &shortURL.UpdatedAt, &expiresAt, &shortURL.IsActive, &shortURL.ClickCount,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			logger.Debug().
				Str("short_code", code).
				Msg("Short URL not found in database")
			return nil, fmt.Errorf("short URL not found")
		}
		logger.Error().
			Str("short_code", code).
			Err(err).
			Msg("Failed to query short URL by code")
		return nil, fmt.Errorf("failed to get short URL by code: %w", err)
	}

	if expiresAt.Valid {
		shortURL.ExpiresAt = &expiresAt.Time
	}

	logger.Debug().
		Str("short_code", code).
		Uint("id", shortURL.ID).
		Str("original_url", shortURL.OriginalURL).
		Msg("Short URL retrieved successfully from database")

	return &shortURL, nil
}

func (r *URLShortenerRepositoryImpl) GetShortURLByCustomCode(ctx context.Context, customCode string) (*url_shortener.ShortURL, error) {
	query := `SELECT id, short_code, original_url, custom_code, created_at, updated_at, expires_at, is_active, click_count 
              FROM short_urls WHERE custom_code = $1 AND is_active = true`

	var (
		shortURL  url_shortener.ShortURL
		expiresAt sql.NullTime
	)

	row := r.wbfDB.Master.QueryRowContext(ctx, query, customCode)

	err := row.Scan(
		&shortURL.ID, &shortURL.ShortCode, &shortURL.OriginalURL, &shortURL.CustomCode,
		&shortURL.CreatedAt, &shortURL.UpdatedAt, &expiresAt, &shortURL.IsActive, &shortURL.ClickCount,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("short URL not found")
		}
		return nil, fmt.Errorf("failed to get short URL by custom code: %w", err)
	}

	if expiresAt.Valid {
		shortURL.ExpiresAt = &expiresAt.Time
	}

	return &shortURL, nil
}

func (r *URLShortenerRepositoryImpl) IncrementClickCount(ctx context.Context, shortURLID uint) error {
	query := `UPDATE short_urls SET click_count = click_count + 1, updated_at = $1 WHERE id = $2`
	updatedAt := time.Now().UTC()

	_, err := r.wbfDB.Master.ExecContext(ctx, query, updatedAt, shortURLID)
	if err != nil {
		return fmt.Errorf("failed to increment click count: %w", err)
	}

	return nil
}

func (r *URLShortenerRepositoryImpl) CreateClickAnalytics(ctx context.Context, analytics *url_shortener.ClickAnalytics) error {
	insertQuery := `INSERT INTO click_analytics (short_url_id, user_agent, ip_address, referer, country, city, clicked_at, device_type, browser, os)
                    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`

	clickedAt := time.Now().UTC()

	err := r.wbfDB.Master.QueryRowContext(ctx, insertQuery,
		analytics.ShortURLID, analytics.UserAgent, analytics.IPAddress, analytics.Referer,
		analytics.Country, analytics.City, clickedAt, analytics.DeviceType, analytics.Browser, analytics.OS).Scan(&analytics.ID)

	if err != nil {
		return fmt.Errorf("failed to create click analytics: %w", err)
	}

	analytics.ClickedAt = clickedAt
	return nil
}

func (r *URLShortenerRepositoryImpl) GetClickAnalyticsByShortURLID(ctx context.Context, shortURLID uint, limit int) ([]url_shortener.ClickAnalytics, error) {
	query := `SELECT id, short_url_id, user_agent, ip_address, referer, country, city, clicked_at, device_type, browser, os 
              FROM click_analytics WHERE short_url_id = $1 ORDER BY clicked_at DESC`

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}

	var analytics []url_shortener.ClickAnalytics

	rows, err := r.wbfDB.Master.QueryContext(ctx, query, shortURLID)
	if err != nil {
		return nil, fmt.Errorf("failed to get click analytics: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var analyticsItem url_shortener.ClickAnalytics

		err := rows.Scan(
			&analyticsItem.ID, &analyticsItem.ShortURLID, &analyticsItem.UserAgent, &analyticsItem.IPAddress,
			&analyticsItem.Referer, &analyticsItem.Country, &analyticsItem.City, &analyticsItem.ClickedAt,
			&analyticsItem.DeviceType, &analyticsItem.Browser, &analyticsItem.OS,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan click analytics row: %w", err)
		}

		analytics = append(analytics, analyticsItem)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error after scanning click analytics rows: %w", err)
	}

	return analytics, nil
}
