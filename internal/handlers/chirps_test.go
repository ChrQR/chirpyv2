package handlers

import "testing"

func TestCensorChirp(t *testing.T) {
	cases := []struct {
		name     string
		chirp    string
		expected string
	}{
		{
			name:     "no profanities",
			chirp:    "Let's gooooo brother!",
			expected: "Let's gooooo brother!",
		},
		{
			name:     "lower case profanity",
			chirp:    "Let's sharbert gooooo brother!",
			expected: "Let's **** gooooo brother!",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			censorChirp(&c.chirp)
			if c.chirp != c.expected {
				t.Errorf("expected: %s - got: %s", c.expected, c.chirp)
			}
		})
	}
}
