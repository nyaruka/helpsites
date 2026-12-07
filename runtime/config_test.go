package runtime_test

import (
	"testing"
	"time"

	"github.com/nyaruka/helpsites/v26/runtime"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig(t *testing.T) {
	cfg := runtime.NewDefaultConfig()
	assert.ErrorContains(t, cfg.Parse(), "StorageURL")

	cfg.StorageURL = "https://storage.example.com/bucket/"
	require.NoError(t, cfg.Parse())

	assert.Equal(t, 8, cfg.DBMaxOpenConns)
	assert.Equal(t, 2, cfg.DBMaxIdleConns)

	cfg.DBMaxOpenConns = 0
	assert.ErrorContains(t, cfg.Parse(), "DBMaxOpenConns")
	cfg.DBMaxOpenConns = 8

	assert.Equal(t, 30*time.Second, cfg.DomainsRefresh)

	cfg.DomainsRefresh = 500 * time.Millisecond
	assert.ErrorContains(t, cfg.Parse(), "DomainsRefresh")
	cfg.DomainsRefresh = time.Second
	require.NoError(t, cfg.Parse())

	assert.Equal(t, "TembaCerts", cfg.CertsTable())

	cfg.DynamoTablePrefix = "Test"
	assert.Equal(t, "TestCerts", cfg.CertsTable())
}
