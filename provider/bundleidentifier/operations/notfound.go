package operations

import "net/http"

// isNotFound reports whether the App Store Connect API answered 404.
func isNotFound(resp *http.Response) bool {
	return resp != nil && resp.StatusCode == http.StatusNotFound
}
