package cmd

import (
	"testing"
	"time"

	"github.com/nyaruka/helpsites/v26/runtime"
	"github.com/stretchr/testify/assert"
)

func TestLoadConfig(t *testing.T) {
	cfg := runtime.NewDefaultConfig()
	err := loadConfig(cfg, []string{"-storage-url", "https://storage.example.com/bucket/", "-domains-refresh", "1m30s"})
	assert.NoError(t, err)
	assert.Equal(t, 90*time.Second, cfg.DomainsRefresh)

	// a bare number has no unit so isn't a duration
	cfg = runtime.NewDefaultConfig()
	err = loadConfig(cfg, []string{"-storage-url", "https://storage.example.com/bucket/", "-domains-refresh", "30"})
	assert.ErrorContains(t, err, "domains-refresh")

	cfg = runtime.NewDefaultConfig()
	err = loadConfig(cfg, []string{"-storage-url", "https://storage.example.com/bucket/", "-domains-refresh", "100ms"})
	assert.ErrorContains(t, err, "DomainsRefresh")
}
