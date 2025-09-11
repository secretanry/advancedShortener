-- URL Shortener Database Schema

-- Create short_urls table
CREATE TABLE IF NOT EXISTS short_urls (
    id SERIAL PRIMARY KEY,
    short_code VARCHAR(20) NOT NULL UNIQUE,
    original_url TEXT NOT NULL,
    custom_code VARCHAR(20) UNIQUE,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    expires_at TIMESTAMP,
    is_active BOOLEAN NOT NULL DEFAULT true,
    click_count BIGINT NOT NULL DEFAULT 0
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_short_urls_short_code ON short_urls(short_code);
CREATE INDEX IF NOT EXISTS idx_short_urls_custom_code ON short_urls(custom_code);
CREATE INDEX IF NOT EXISTS idx_short_urls_expires_at ON short_urls(expires_at);
CREATE INDEX IF NOT EXISTS idx_short_urls_is_active ON short_urls(is_active);

-- Create click_analytics table
CREATE TABLE IF NOT EXISTS click_analytics (
    id SERIAL PRIMARY KEY,
    short_url_id INTEGER NOT NULL REFERENCES short_urls(id) ON DELETE CASCADE,
    user_agent TEXT,
    ip_address VARCHAR(45),
    referer TEXT,
    country VARCHAR(2),
    city VARCHAR(100),
    clicked_at TIMESTAMP NOT NULL,
    device_type VARCHAR(20),
    browser VARCHAR(50),
    os VARCHAR(50)
);

-- Create indexes for analytics queries
CREATE INDEX IF NOT EXISTS idx_click_analytics_short_url_id ON click_analytics(short_url_id);
CREATE INDEX IF NOT EXISTS idx_click_analytics_clicked_at ON click_analytics(clicked_at);
CREATE INDEX IF NOT EXISTS idx_click_analytics_device_type ON click_analytics(device_type);
CREATE INDEX IF NOT EXISTS idx_click_analytics_browser ON click_analytics(browser);
CREATE INDEX IF NOT EXISTS idx_click_analytics_os ON click_analytics(os);
CREATE INDEX IF NOT EXISTS idx_click_analytics_country ON click_analytics(country);
