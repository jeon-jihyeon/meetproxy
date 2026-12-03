# meetproxy

meetproxy, not meatproxy. Stop being a meat proxy.

The name plays on the [meat proxy meme](https://gruhn.me/blog/2026-08-03/): forwarding AI output without reading or checking it.

A Go library for app observation, window control, and source-neutral event delivery. Your app chooses the task, target, and driver, owns approvals, and checks outcomes. For writes, Meetproxy records the intent before dispatch. `Result.Recorded` indicates whether Meetproxy saved the outcome.

```text
Your app → Control API → configured driver → observation or operation result
Your journal → write intent → one dispatch → recorded outcome
Your subscription → Listen collector → durable receipt → acknowledgment
```

## Compatibility

The `v0.2.1` distribution contains the Go packages `app/control` and `app/listen`. The prior CLI, plugin, and built-in Slack listener are historical. If you used them, move invocation and provider setup into your app.

The module retains its earlier version retractions in [`go.mod`](go.mod). Listen integrations use the generic event fields `source`, `id`, `kind`, and `payload`. The host owns provider-specific payloads, durable acceptance, and redelivery.

## Install

Use a security-patched Go release at or above the module minimum of Go 1.26.10. Run the install command from your Go module.

```sh
go get github.com/jeon-jihyeon/meetproxy@v0.2.1
```

From a source checkout, run `go build ./...` and `go test -race ./...`.

## Configure

- Follow the [Cua Driver quickstart](https://cua.ai/docs/cua-driver/quickstart) to install the driver and grant its OS permissions. To use the default adapter, run the trusted driver daemon separately.
- `control.Open` takes the driver's absolute executable path and passes only allowed entries from the environment you provide. Use `control.New` to supply your own `Driver` and `Journal`.
- Reads work without a journal. For writes, supply a `Journal` or set `Config.Data` to a dedicated Unix directory with mode `0700`. Supply one or the other. On Windows, provide a platform-appropriate `Journal` for writes.
- Your app chooses the targets it can operate and obtains any required approval. A `completed` result means the driver call completed. Inspect the target itself to confirm the effect.

## Window control

Start with `list_apps` to discover applications. Then use `list_windows` to identify a window. For `get_window_state`, use its discovered PID and window ID in the same driver session.

```json
{
  "session": "acme",
  "tool": "get_window_state",
  "arguments": {
    "pid": 123,
    "window_id": 456,
    "include_screenshot": false,
    "tree_format": "elements"
  }
}
```

Replace `123` and `456` with the actual identifiers. `result.Output` contains the driver response. In a test document you control, use its fresh text-field `element_token`, the same session, and an explicit window target. Give each intended write its own operation ID.

```json
{
  "id": "acme-edit-1",
  "session": "acme",
  "tool": "type_text",
  "arguments": {
    "target": {"kind": "window", "pid": 123, "window_id": 456},
    "element_token": "s00000001:1",
    "text": "acme"
  }
}
```

Decode the request as `control.Request` and pass it to `client.Execute`. On a completed and recorded call, observe the same window again to confirm the actual text.

An `unknown` result means the action may already have had an effect. Look up the receipt with `client.Lookup(ctx, operationID)` and inspect the target before deciding whether to try again. An identical write with the same journal and operation ID does not dispatch a second time.

## Event sources

Supply a `listen.Subscription` and a `listen.Sink` to a `listen.Collector`. The subscription returns a `Delivery` containing an `Event` and an opaque `Receipt`. `Next` leaves the event unacknowledged. The collector validates the event, calls the sink, and acknowledges the delivery only after the sink confirms durable acceptance.

Use `source` and `id` as the durable identity for redelivery. Keep the opaque receipt with its delivery. Return `nil` from `Sink.Accept` only after committing the event or confirming the same event was already committed. A rejected event or failed acceptance leaves the delivery unacknowledged by the collector.

## Verified scope

The `v0.2.1` source passed Go race tests with the public adapter fixtures, including journal recovery and duplicate detection. The event fixture checked receipt ordering and verified that a rejected event produced no acknowledgment. macOS arm64 and Windows amd64 cross-builds passed. These checks cover source and fixture behavior. Live driver and provider checks depend on the host.

## Go API

Resolve the Cua executable in your application and configure the default adapter explicitly. The following read lists applications in the configured desktop session.

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/jeon-jihyeon/meetproxy/app/control"
)

func main() {
	binary, err := exec.LookPath("cua-driver")
	if err != nil {
		log.Fatal(err)
	}
	binary, err = filepath.Abs(binary)
	if err != nil {
		log.Fatal(err)
	}
	client, err := control.Open(control.Config{
		Binary: binary,
		Environment: []string{
			"HOME=" + os.Getenv("HOME"),
			"PATH=" + os.Getenv("PATH"),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Execute(context.Background(), control.Request{
		Session:   "acme",
		Tool:      "list_apps",
		Arguments: json.RawMessage(`{}`),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.State)
}
```

The example prints `completed` when the driver call succeeds. The app list is available in `result.Output`.

For events, pass the subscription and durable sink that your app provides.

```go
package integration

import (
	"context"

	"github.com/jeon-jihyeon/meetproxy/app/listen"
)

func collectEvents(ctx context.Context, subscription listen.Subscription, sink listen.Sink) error {
	collector, err := listen.New(subscription, sink)
	if err != nil {
		return err
	}
	return collector.Run(ctx)
}
```

`Run` closes the subscription on exit and returns `nil` after a finite source ends normally and closes successfully.

[License](LICENSE) · [Notices](NOTICE)
