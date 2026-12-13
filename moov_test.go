package main

import "testing"

func TestMoov(t *testing.T) {
	cases := []struct {
		input    string
		expected string
		wantErr  bool
	}{
		{
			input:    "/home/reiran007/Documents/github.com/Solaire89/Tubely/samples/boots-video-horizontal.mp4",
			expected: "/home/reiran007/Documents/github.com/Solaire89/Tubely/samples/boots-video-horizontal.mp4.processing",
			wantErr:  false,
		},
	}
	for _, c := range cases {
		actual, err := processVideoForFastStart(c.input)
		if (err != nil) != c.wantErr {
			t.Errorf("test failed,\n error expected: %t,\n error got: %t\n", c.wantErr, err)
		} else if actual != c.expected {
			t.Errorf("test failed,\n expected: %s,\n actual: %s\n", c.expected, actual)
		}
	}
}
