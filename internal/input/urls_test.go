package input

import "testing"

// Тест: если Scheme отсутствует -- добавляем "https://"
func TestNormalizeURL_AddsHTTPSWhenMissingSheme(t *testing.T) {
	got := NormalizeURL("example.com")
	want := "https://example.com"
	if got != want {
		t.Fatalf("got: %q, want %q", got, want)
	}
}

//Тест: если Scheme уже есть -- не трогаем строку
func TestNormalizeURL_LeavesExistingSheme(t *testing.T) {
	got := NormalizeURL("http://example.com")
	want := "http://example.com"
	if got != want {
		t.Fatalf("got: %q, want %q", got, want)
	}
}

/* func NormalizeURL(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}

	u, err := url.Parse(s)
	if err == nil && u.Scheme != "" {
		return s
	}

	return "https://" + s
} */
