package utils

import (
	"testing"

	"github.com/kindlewit/go-festility/src/constants"
	"github.com/stretchr/testify/assert"
)

func TestBuildPaginationOptions(t *testing.T) {
	tests := []struct {
		name      string
		optionals []int64
		wantLimit int64
		wantSkip  int64
	}{
		{"defaults", nil, constants.SlotPageLimit, 0},
		{"limit only", []int64{12}, 12, 0},
		{"limit and skip", []int64{12, 8}, 12, 8},
		{"zero values", []int64{0, 0}, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := BuildPaginationOptions(tt.optionals...)
			if assert.NotNil(t, opts) && assert.NotNil(t, opts.Limit) && assert.NotNil(t, opts.Skip) {
				assert.Equal(t, tt.wantLimit, *opts.Limit)
				assert.Equal(t, tt.wantSkip, *opts.Skip)
			}
		})
	}
}

func TestGetPaginationOptionsFromPage(t *testing.T) {
	tests := []struct {
		name      string
		page      int
		size      int
		wantLimit int64
		wantSkip  int64
	}{
		{"first page", 1, 10, 10, 0},
		{"later page", 3, 10, 10, 20},
		{"single item page", 2, 1, 1, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limit, skip := GetPaginationOptionsFromPage(tt.page, tt.size)
			assert.Equal(t, tt.wantLimit, limit)
			assert.Equal(t, tt.wantSkip, skip)
		})
	}
}
