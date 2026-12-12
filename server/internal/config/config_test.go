package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDBConfigURL(t *testing.T) {
	c := DBConfig{
		User:     "rastro",
		Password: "p@ss:w/rd",
		Name:     "rastro",
		Host:     "localhost",
		Port:     5432,
	}

	assert.Equal(t, "postgres://rastro:p%40ss%3Aw%2Frd@localhost:5432/rastro", c.URL())
}
