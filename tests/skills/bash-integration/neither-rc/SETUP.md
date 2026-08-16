# Scenario

**Feature**: no bash rc file under HomeDir is a hard error

```
empty HomeDir -> error no bash rc; create nothing
```

## Steps

1. Leave HomeDir empty (no `.bash_profile`, no `.bashrc`).

```go
import (
	"fmt"
	"os"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.RcPath = ""
	ents, err := os.ReadDir(req.HomeDir)
	if err != nil {
		return err
	}
	if len(ents) != 0 {
		return fmt.Errorf("HomeDir must start empty, got %v", ents)
	}
	return nil
}
```
