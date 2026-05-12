# wenova-sms-otp

Go package for sending OTP/SMS messages through the Wenova API.

## Install

```bash
go get github.com/barluscuda/wenova-sms-otp
```

## Import

```go
import wenovasmsotp "github.com/barluscuda/wenova-sms-otp"
```

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	wenovasmsotp "github.com/barluscuda/wenova-sms-otp"
)

func main() {
	client, err := wenovasmsotp.NewClient("your-api-key")
	if err != nil {
		log.Fatal(err)
	}

	resp, err := client.SendOTP(context.Background(), wenovasmsotp.SendOTPRequest{
		Header:      "WNV-OTP",
		PhoneNumber: "2012345678",
		Message:     "Your OTP is 123456",
		UsePackage:  true,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(resp)
}
```

## Custom Options

Use `WithBaseURL` when you need a different API endpoint.

```go
client, err := wenovasmsotp.NewClient(
	"your-api-key",
	wenovasmsotp.WithBaseURL("https://apimicroservices.wenova.fun"),
)
```

Use `WithHTTPClient` when you want custom timeout, transport, or proxy settings.

```go
httpClient := &http.Client{
	Timeout: 10 * time.Second,
}

client, err := wenovasmsotp.NewClient(
	"your-api-key",
	wenovasmsotp.WithHTTPClient(httpClient),
)
```

## Request Fields

`SendOTPRequest`:

- `Header`: SMS header such as `WNV-OTP`
- `PhoneNumber`: 10 digits starting with `20`
- `Message`: SMS content
- `ScriptID`: optional script ID
- `UsePackage`: `true` to deduct from SMS package

## Errors

Validation errors are returned directly from `NewClient` or `SendOTP`.

API failures return `*wenovasmsotp.APIError`:

```go
resp, err := client.SendOTP(ctx, req)
if err != nil {
	var apiErr *wenovasmsotp.APIError
	if errors.As(err, &apiErr) {
		fmt.Println("status:", apiErr.StatusCode)
		fmt.Println("message:", apiErr.Message)
	}
}
```

## Notes

- Default base URL: `https://apimicroservices.wenova.fun`
- Default HTTP timeout: `30s`
- Package name for Go import usage is `wenovasmsotp`

## Test

```bash
go test ./...
```
