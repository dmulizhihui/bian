package environment

import "testing"

func TestLoadCredentialsRequiresSecrets(t *testing.T) {
	t.Setenv("BINANCE_API_KEY", "")
	t.Setenv("BINANCE_API_SECRET", "")
	if _, _, _, err := LoadCredentials(); err == nil {
		t.Fatal("LoadCredentials() should reject missing secrets")
	}
}

func TestLoadCredentialsUsesEnvironmentAndDefaultURL(t *testing.T) {
	t.Setenv("BINANCE_API_KEY", "test-key")
	t.Setenv("BINANCE_API_SECRET", "test-secret")
	t.Setenv("BINANCE_BASE_URL", "")

	apiKey, apiSecret, baseURL, err := LoadCredentials()
	if err != nil {
		t.Fatalf("LoadCredentials() returned error: %v", err)
	}
	if apiKey != "test-key" || apiSecret != "test-secret" {
		t.Fatalf("LoadCredentials() returned unexpected credentials: %q, %q", apiKey, apiSecret)
	}
	if baseURL != Url {
		t.Fatalf("LoadCredentials() default URL = %q, want %q", baseURL, Url)
	}
}

func TestLoadCredentialsUsesCustomURL(t *testing.T) {
	t.Setenv("BINANCE_API_KEY", "test-key")
	t.Setenv("BINANCE_API_SECRET", "test-secret")
	t.Setenv("BINANCE_BASE_URL", "https://example.test")

	_, _, baseURL, err := LoadCredentials()
	if err != nil {
		t.Fatalf("LoadCredentials() returned error: %v", err)
	}
	if baseURL != "https://example.test" {
		t.Fatalf("LoadCredentials() custom URL = %q", baseURL)
	}
}
