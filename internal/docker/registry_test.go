package docker_test

import (
	"testing"

	"github.com/astrobot7/go-swarm-image-updater.git/internal/docker"
)

func TestParseImageURL(t *testing.T) {
	testCases := []struct {
		name       string
		in         string
		out1, out2 string
	}{
		{
			"docker repo",
			"linuxserver/plex:latest",
			"https://index.docker.io/v2/linuxserver/plex/manifests/latest",
			"https://auth.docker.io/token?service=registry.docker.io&scope=repository:linuxserver/plex:pull",
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			out1, out2 := docker.ParseImageURL(test.in)
			if test.out1 != out1 && test.out2 != out2 {
				t.Errorf("Both output parameters are wrong, want %s, %s, got %s, %s", test.out1, test.out2, out1, out2)
			}
			if test.out1 != out1 {
				t.Errorf("Wrong manifest url returned, want %s, got %s", test.out1, out1)
			}
			t.Errorf("Wrong authentication url returned, want %s, got %s", test.out2, out2)
		})
	}
}
