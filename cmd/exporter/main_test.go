package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetEnv(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		_, err := getEnv("TRANSMISSION_EXPORTER_TEST_MISSING")
		assert.Error(t, err)
	})

	t.Run("empty", func(t *testing.T) {
		t.Setenv("TRANSMISSION_EXPORTER_TEST_EMPTY", "")
		_, err := getEnv("TRANSMISSION_EXPORTER_TEST_EMPTY")
		assert.Error(t, err)
	})

	t.Run("whitespace only", func(t *testing.T) {
		t.Setenv("TRANSMISSION_EXPORTER_TEST_WHITESPACE", "   ")
		_, err := getEnv("TRANSMISSION_EXPORTER_TEST_WHITESPACE")
		assert.Error(t, err)
	})

	t.Run("set", func(t *testing.T) {
		t.Setenv("TRANSMISSION_EXPORTER_TEST_SET", "value")
		value, err := getEnv("TRANSMISSION_EXPORTER_TEST_SET")
		assert.NoError(t, err)
		assert.Equal(t, "value", value)
	})
}
