package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleIndex(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	SetupRouter(router)
	t.Run("does not serve the index for an unknown path", func(t *testing.T) {
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/missing", nil))
		assert.Equal(t, http.StatusNotFound, resp.Code)
		assert.NotContains(t, resp.Body.String(), "Welcome to festility!")
	})
	t.Run("advertises the registered paths once each", func(t *testing.T) {
		resp := httptest.NewRecorder()
		before := time.Now().Unix()
		router.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/", nil))
		after := time.Now().Unix()
		require.Equal(t, http.StatusOK, resp.Code)
		assert.Contains(t, resp.Header().Get("Content-Type"), "application/json")
		var index struct {
			Success   bool     `json:"success"`
			Message   string   `json:"message"`
			Timestamp int64    `json:"timestamp"`
			Endpoints []string `json:"endpoints"`
		}
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &index))
		assert.True(t, index.Success)
		assert.Equal(t, "Welcome to festility!", index.Message)
		assert.GreaterOrEqual(t, index.Timestamp, before)
		assert.LessOrEqual(t, index.Timestamp, after)

		// The index uses {id} for Gin's :id and lists paths shared by GET and POST once.
		paths := make(map[string]bool)
		for _, route := range router.Routes() {
			if route.Path == "/" {
				continue
			}
			parts := strings.Split(route.Path, "/")
			for i, part := range parts {
				if strings.HasPrefix(part, ":") {
					parts[i] = "{" + part[1:] + "}"
				}
			}
			paths[strings.Join(parts, "/")] = true
		}
		expected := make([]string, 0, len(paths))
		for path := range paths {
			expected = append(expected, path)
		}
		assert.ElementsMatch(t, expected, index.Endpoints)
	})
}
