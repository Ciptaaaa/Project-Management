package utils

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func runHandler(t *testing.T, handler fiber.Handler) []*http.Cookie {
	t.Helper()

	app := fiber.New()
	app.Get("/probe", handler)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/probe", nil))
	if err != nil {
		t.Fatalf("app.Test() error: %v", err)
	}
	defer resp.Body.Close()

	return resp.Cookies()
}

func findCookie(t *testing.T, cookies []*http.Cookie, name string) *http.Cookie {
	t.Helper()

	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("cookie %q not found", name)
	return nil
}

func TestSecureCookie(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{"true turns Secure on", "true", true},
		{"false turns Secure off", "false", false},
		{"empty means off", "", false},
		{"uppercase TRUE does not count", "TRUE", false},
		{"capitalized True does not count", "True", false},
		{"1 does not count", "1", false},
		{"yes does not count", "yes", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("COOKIE_SECURE", tc.value)
			if got := secureCookie(); got != tc.want {
				t.Errorf("secureCookie() with COOKIE_SECURE=%q = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestSameSiteMode(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"empty falls back to Lax", "", fiber.CookieSameSiteLaxMode},
		{"None is forwarded", "None", "None"},
		{"Lax is forwarded", "Lax", "Lax"},
		{"Strict is forwarded", "Strict", "Strict"},
		{"lowercase none is forwarded as written", "none", "none"},
		{"a typo is forwarded too", "Non", "Non"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("COOKIE_SAMESITE", tc.value)
			if got := sameSiteMode(); got != tc.want {
				t.Errorf("sameSiteMode() with COOKIE_SAMESITE=%q = %q, want %q", tc.value, got, tc.want)
			}
		})
	}
}

func TestSameSiteMode_EnvUnset(t *testing.T) {
	t.Setenv("COOKIE_SAMESITE", "marker")
	if err := os.Unsetenv("COOKIE_SAMESITE"); err != nil {
		t.Fatalf("could not unset the env var: %v", err)
	}

	if got := sameSiteMode(); got != fiber.CookieSameSiteLaxMode {
		t.Errorf("sameSiteMode() without the env var = %q, want %q", got, fiber.CookieSameSiteLaxMode)
	}
}

func TestSetAuthCookies(t *testing.T) {
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("COOKIE_SAMESITE", "None")

	cookies := runHandler(t, func(c fiber.Ctx) error {
		SetAuthCookies(c, "access-token", "refresh-token", 15*time.Minute, 24*time.Hour)
		return c.SendStatus(fiber.StatusOK)
	})

	if len(cookies) != 2 {
		t.Fatalf("got %d cookies, want 2 (access and refresh)", len(cookies))
	}

	access := findCookie(t, cookies, AccessCookieName)
	if access.Value != "access-token" {
		t.Errorf("access cookie value = %q, want access-token", access.Value)
	}
	if access.Path != "/" {
		t.Errorf("access cookie path = %q, want /", access.Path)
	}
	if !access.HttpOnly {
		t.Error("access cookie is not HttpOnly, document.cookie could read it through XSS")
	}
	if !access.Secure {
		t.Error("COOKIE_SECURE=true but the access cookie is not Secure")
	}
	if access.SameSite != http.SameSiteNoneMode {
		t.Errorf("access cookie SameSite = %v, want None so cross-site fetches carry it", access.SameSite)
	}
	if access.MaxAge != int((15 * time.Minute).Seconds()) {
		t.Errorf("access cookie MaxAge = %d, want %d", access.MaxAge, int((15 * time.Minute).Seconds()))
	}

	refresh := findCookie(t, cookies, RefreshCookieName)
	if refresh.Value != "refresh-token" {
		t.Errorf("refresh cookie value = %q, want refresh-token", refresh.Value)
	}
	if refresh.Path != RefreshCookiePath {
		t.Errorf("refresh cookie path = %q, want %q", refresh.Path, RefreshCookiePath)
	}
	if !refresh.HttpOnly {
		t.Error("refresh cookie is not HttpOnly")
	}
	if refresh.MaxAge != int((24 * time.Hour).Seconds()) {
		t.Errorf("refresh cookie MaxAge = %d, want %d", refresh.MaxAge, int((24 * time.Hour).Seconds()))
	}
}

func TestSetAuthCookies_EmptyRefreshOnlySetsAccess(t *testing.T) {
	cookies := runHandler(t, func(c fiber.Ctx) error {
		SetAuthCookies(c, "new-access-token", "", 15*time.Minute, 24*time.Hour)
		return c.SendStatus(fiber.StatusOK)
	})

	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1 — the refresh cookie must not be overwritten", len(cookies))
	}
	if cookies[0].Name != AccessCookieName {
		t.Errorf("cookie set = %q, want %q", cookies[0].Name, AccessCookieName)
	}
}

func TestClearAuthCookies(t *testing.T) {
	cookies := runHandler(t, func(c fiber.Ctx) error {
		ClearAuthCookies(c)
		return c.SendStatus(fiber.StatusOK)
	})

	if len(cookies) != 2 {
		t.Fatalf("got %d cookies, want 2", len(cookies))
	}

	for _, c := range cookies {
		if c.Value != "" {
			t.Errorf("cookie %q still holds %q after logout", c.Name, c.Value)
		}
		if c.MaxAge >= 0 {
			t.Errorf("cookie %q MaxAge = %d, want a negative value so the browser drops it", c.Name, c.MaxAge)
		}
	}
	if got := findCookie(t, cookies, AccessCookieName).Path; got != "/" {
		t.Errorf("cleared access cookie path = %q, want /", got)
	}
	if got := findCookie(t, cookies, RefreshCookieName).Path; got != RefreshCookiePath {
		t.Errorf("cleared refresh cookie path = %q, want %q", got, RefreshCookiePath)
	}
}
