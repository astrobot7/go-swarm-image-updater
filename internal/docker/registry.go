package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

const dockerConfig = "/etc/auth.conf"

type Auth map[string]string
type Auths map[string]Auth

type DockerConfig struct {
	*Auths     `json:"auths"`
	CredsStore string `json:"credsStore"`
}

func parseConfig(filepath string) (*DockerConfig, error) {
	b, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	out := new(DockerConfig)
	if err := json.Unmarshal(b, out); err != nil {
		return nil, err
	}
	return out, nil
}

func authenticateToRegistry() {
}

func FetchLatestDigest(ctx context.Context, c *http.Client, imageURL, arch string) {

}

func ParseImageURL(url string) (string, string) {
	parts := strings.Split(url, ":")
	tag := parts[len(parts)-1]
	url = strings.Join(parts[:len(parts)-1], "")
	createManifestURL := func(baseUrl, path, tag string) string {
		return fmt.Sprintf("%s/%s/manifests/%s", baseUrl, path, tag)
	}
	createTokenURL := func(baseUrl, repo, image string) string {
		return fmt.Sprintf("%s:%s/%s:pull", baseUrl, repo, image)
	}
	parts = strings.Split(url, "/")
	image := parts[len(parts)-1]
	repo := parts[len(parts)-2]
	if strings.Contains(url, "ghcr.io") {
		return createManifestURL("https://ghcr.io/v2", url, tag), createTokenURL(`https://ghcr.io/token?scope="repository`, repo, image)
	} else if strings.Contains(url, "lscr.io") {
		return createManifestURL("https://lscr.io/v2", url, tag), createTokenURL(`https://ghcr.io/token?scope="repository`, repo, image)
	}

	return createManifestURL("https://index.docker.io/v2", url, tag), createTokenURL("https://auth.docker.io/token?service=registry.docker.io&scope=repository", repo, image)
}
