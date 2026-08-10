# Scenario

**Feature**: `--container-name` overrides default `openclaw-gateway`.

```
my openclaw run-in-podman --container-name my-gateway -> podman --name my-gateway
```

## Preconditions

- Valid data dir with token.

## Steps

1. Set `req.ContainerName = "my-gateway"`.
2. Run command.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.RunDataDir = fixtureDataDir(t, d, "with-token")
	req.ContainerName = "my-gateway"
	req.PodmanImageExists = true
	return nil
}
```