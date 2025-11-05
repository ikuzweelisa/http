package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeadersParse(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	v, ok := headers.Get("Host")
	assert.Equal(t, "localhost:42069", v)
	assert.True(t, ok)
	assert.Equal(t, 23, n)
	assert.False(t, done)

	headers = NewHeaders()
	data = []byte("Content-Type: application/json \r\n\r\n")
	_, done, err = headers.Parse(data)
	require.NoError(t, err)
	v, ok = headers.Get("content-type")
	assert.Equal(t, "application/json", v)
	assert.True(t, ok)
	assert.False(t, done)

	// Test: Valid single header with extra whitespace
	headers = NewHeaders()
	data = []byte("       Host: localhost:42069                           \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	v, ok = headers.Get("Host")
	assert.Equal(t, "localhost:42069", v)
	assert.True(t, ok)
	assert.Equal(t, 57, n)
	assert.False(t, done)

	// Test: Valid done
	headers = NewHeaders()
	data = []byte("\r\n a bunch of other stuff")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers.headers)
	assert.Empty(t, headers.headers)
	assert.Equal(t, 2, n)
	assert.True(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
	// Testing header with invalid token

	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Testing Multiple values
	headers = NewHeaders()
	headers.Set("Host", "localhost:3000")
	headers.Set("Host", "localhost:5000")
	headers.Set("Host", "localhost:8080")
	v, ok = headers.Get("host")
	assert.Equal(t, "localhost:3000, localhost:5000, localhost:8080", v)
	assert.True(t, ok)
}
