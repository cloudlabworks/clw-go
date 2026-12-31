# CloudLab Works Go client

Which permissions does an NC2 console role need that a cluster node does not? This Go module looks up the published Nutanix Cloud Clusters role descriptions using the [CloudLab Works API](https://api.cloudlabworks.dev/). It preserves the source URL and separates optional permissions from required ones.

## Compare roles

With Go 1.23 or later, run the example straight from the public module.

```sh
go run github.com/cloudlabworks/clw-go/cmd/nc2-diff@v0.1.0
go run github.com/cloudlabworks/clw-go/cmd/nc2-diff@v0.1.0 -json
```

The default comparison is Google Cloud `console-sa` against `nodes-sa`. Each output row counts names on the left only, shared names and names on the right only. JSON adds the individual names and the documentation metadata.

## Use the library

```sh
go get github.com/cloudlabworks/clw-go@v0.1.0
```

```go
package main

import (
    "context"
    "fmt"
    "log"

    clw "github.com/cloudlabworks/clw-go"
)

func main() {
    c := clw.Client{}
    r, err := c.Lookup(context.Background(), "azure", "nc2-app")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(r.Count, r.Source.URL)
}
```

The zero-value client uses a 12-second timeout per request. Pass an HTTP client to customize transport. Only the requested cloud and role are sent in the URL. The tool needs no cloud credentials. It compares documented strings and does not evaluate policies or access a tenant.

## Development

```sh
go vet ./...
go test -race ./...
go run ./cmd/nc2-diff -left console-sa -right nodes-sa
```

Tests use synthetic responses. Only the last command contacts the public service.

[MIT license](LICENSE)
