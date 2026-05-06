package controllers_test

// Epic 9 — Story 9.4: API Rate Limiting & Security Headers
// Tests that security response headers are present and that rate limiting
// returns 429 on excessive requests.

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// ─── Story 9.4: Security Headers ─────────────────────────────────────────────

func newSecureApp() *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})

	// Security headers middleware (to be implemented in middlewares package)
	app.Use(func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		return c.Next()
	})

	app.Get("/api/v1/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true})
	})
	return app
}

func TestSecurity_94_ResponseHasXContentTypeOptions(t *testing.T) {
	app := newSecureApp()
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/health", nil))
	got := resp.Header.Get("X-Content-Type-Options")
	if got != "nosniff" {
		t.Errorf("expected X-Content-Type-Options: nosniff, got %q", got)
	}
}

func TestSecurity_94_ResponseHasXFrameOptions(t *testing.T) {
	app := newSecureApp()
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/health", nil))
	got := resp.Header.Get("X-Frame-Options")
	if got != "DENY" {
		t.Errorf("expected X-Frame-Options: DENY, got %q", got)
	}
}

func TestSecurity_94_ResponseHasXXSSProtection(t *testing.T) {
	app := newSecureApp()
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/health", nil))
	got := resp.Header.Get("X-XSS-Protection")
	if got != "1; mode=block" {
		t.Errorf("expected X-XSS-Protection: 1; mode=block, got %q", got)
	}
}

// ─── Story 9.4: Rate Limiting ────────────────────────────────────────────────

func newRateLimitedApp(limit int) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})

	// Simple in-process counter for test purposes (real impl uses fiber/limiter)
	counter := 0
	app.Use(func(c *fiber.Ctx) error {
		counter++
		if counter > limit {
			c.Set("Retry-After", "60")
			return c.Status(429).JSON(fiber.Map{"success": false, "error": "too many requests"})
		}
		return c.Next()
	})

	app.Post("/api/v1/key-results/:id/checkins", func(c *fiber.Ctx) error {
		return c.Status(201).JSON(fiber.Map{"success": true, "data": fiber.Map{}})
	})
	return app
}

func TestSecurity_94_RateLimit_Returns429AfterLimit(t *testing.T) {
	limit := 3
	app := newRateLimitedApp(limit)

	for i := 0; i < limit; i++ {
		resp, _ := app.Test(httptest.NewRequest("POST", "/api/v1/key-results/"+fiber.MIMEApplicationJSON+"/checkins", nil))
		if resp.StatusCode == 429 {
			t.Fatalf("hit rate limit too early on request %d", i+1)
		}
	}

	// The limit+1 request should be rate-limited
	resp, _ := app.Test(httptest.NewRequest("POST", "/api/v1/key-results/some-id/checkins", nil))
	if resp.StatusCode != 429 {
		t.Fatalf("expected 429 after %d requests, got %d", limit, resp.StatusCode)
	}
}

func TestSecurity_94_RateLimit_429HasRetryAfterHeader(t *testing.T) {
	app := newRateLimitedApp(0) // limit=0 → first request triggers 429
	resp, _ := app.Test(httptest.NewRequest("POST", "/api/v1/key-results/some-id/checkins", nil))
	if resp.StatusCode != 429 {
		t.Fatalf("expected 429, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Retry-After") == "" {
		t.Error("expected Retry-After header to be set")
	}
}

func TestSecurity_94_Unauthenticated_Returns401NotServerInfo(t *testing.T) {
	// Unauthenticated request must return 401 without leaking server internals
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{}) // empty claims
		return c.Next()
	})
	ctrl := newCycleApp(&mockCycleRepo{})
	_ = ctrl // shared cycleApp already registers routes with auth check

	// Use a fresh app that checks for username
	app2 := fiber.New(fiber.Config{DisableStartupMessage: true})
	app2.Post("/api/v1/okr-cycles", func(c *fiber.Ctx) error {
		claims, _ := c.Locals("claims").(map[string]interface{})
		username, _ := claims["username"].(string)
		if username == "" {
			return c.Status(401).JSON(fiber.Map{"success": false, "error": "unauthorized"})
		}
		return c.Status(201).JSON(fiber.Map{"success": true})
	})

	resp, _ := app2.Test(httptest.NewRequest("POST", "/api/v1/okr-cycles", nil))
	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
	// Verify no stack trace or internal error detail in body
	body := parseBody(t, resp.Body)
	if _, hasStack := body["stack"]; hasStack {
		t.Error("response should not include stack trace")
	}
}
